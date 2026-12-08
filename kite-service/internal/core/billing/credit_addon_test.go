package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/kitecloud/kite/kite-service/internal/core/plan"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

type addonEntitlementStore struct {
	store.EntitlementStore
	last *model.Entitlement
}

func (s *addonEntitlementStore) UpsertSubscriptionEntitlement(ctx context.Context, e model.Entitlement) (*model.Entitlement, error) {
	s.last = &e
	return &e, nil
}

// addonAPI stubs the Paddle API for the subscription sub_1, whose items PATCH
// requests replace.
type addonAPI struct {
	patches []string
	items   []any
}

var addonPlans = []model.Plan{
	{ID: "premium", PaddleProductID: "pro_premium", PaddlePriceID: "pri_premium", PaddleYearlyPriceID: "pri_premium_yearly"},
	{ID: "ultimate", PaddleProductID: "pro_ultimate", PaddlePriceID: "pri_ultimate", PaddleYearlyPriceID: "pri_ultimate_yearly"},
}

var testCreditAddon = model.CreditAddon{
	Credits:             1_000_000,
	PlanIDs:             []string{"ultimate"},
	MaxQuantity:         10,
	PaddleProductID:     "pro_credits",
	PaddlePriceID:       "pri_credits",
	PaddleYearlyPriceID: "pri_credits_yearly",
}

func addonItem(priceID string, quantity int) map[string]any {
	product := "pro_credits"
	for _, p := range addonPlans {
		if strings.HasPrefix(priceID, p.PaddlePriceID) {
			product = p.PaddleProductID
		}
	}
	interval := "month"
	if strings.HasSuffix(priceID, "_yearly") {
		interval = "year"
	}
	return map[string]any{
		"status":   "active",
		"quantity": quantity,
		"price": map[string]any{
			"id":            priceID,
			"product_id":    product,
			"billing_cycle": map[string]any{"interval": interval, "frequency": 1},
		},
		"product": map[string]any{"id": product, "name": product},
	}
}

func newAddonManager(t *testing.T, items ...any) (*SubscriptionManager, *addonAPI, *addonEntitlementStore) {
	api := &addonAPI{items: items}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.Method + " " + r.URL.Path {
		case "GET /subscriptions/sub_1":
		case "PATCH /subscriptions/sub_1/preview":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
				"update_summary": map[string]any{
					"result": map[string]any{"action": "charge", "amount": "250", "currency_code": "USD"},
				},
				"recurring_transaction_details": map[string]any{
					"totals": map[string]any{"grand_total": "2499", "currency_code": "USD"},
				},
			}})
			return
		case "PATCH /subscriptions/sub_1":
			api.patches = append(api.patches, string(bytes.TrimSpace(body)))
			var patch struct {
				Items []struct {
					PriceID  string `json:"price_id"`
					Quantity int    `json:"quantity"`
				} `json:"items"`
			}
			require.NoError(t, json.Unmarshal(body, &patch))
			api.items = nil
			for _, item := range patch.Items {
				api.items = append(api.items, addonItem(item.PriceID, item.Quantity))
			}
		default:
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"id":             "sub_1",
			"status":         "active",
			"customer_id":    "ctm_1",
			"created_at":     "2026-11-28T10:00:00Z",
			"updated_at":     "2026-11-28T10:00:00Z",
			"next_billed_at": "2026-12-28T10:00:00Z",
			"items":          api.items,
		}})
	}))
	t.Cleanup(server.Close)

	paddleClient, err := paddle.New("key", paddle.WithBaseURL(server.URL))
	require.NoError(t, err)

	entStore := &addonEntitlementStore{}
	planManager := plan.NewPlanManager(nil, nil, nil, nil, addonPlans, plan.PlanManagerConfig{CreditAddon: testCreditAddon})
	m := NewSubscriptionManager(&moveSubscriptionStore{}, entStore, planManager, nil, paddleClient)
	return m, api, entStore
}

var addonSubscription = &model.Subscription{
	UserID:               "user-1",
	Source:               model.SubscriptionSourcePaddle,
	Status:               model.SubscriptionStatusActive,
	PaddleSubscriptionID: null.StringFrom("sub_1"),
}

func TestSetCreditAddon(t *testing.T) {
	ctx := context.Background()

	t.Run("adds extra credits next to the plan", func(t *testing.T) {
		m, api, entStore := newAddonManager(t, addonItem("pri_ultimate", 1))

		sub, err := m.SetCreditAddon(ctx, addonSubscription, 3, "app-1")
		require.NoError(t, err)

		assert.Equal(t, []string{
			`{"items":[{"price_id":"pri_ultimate","quantity":1},{"price_id":"pri_credits","quantity":3}],"proration_billing_mode":"prorated_immediately"}`,
		}, api.patches)
		assert.Equal(t, 3, sub.CreditAddonQuantity)
		assert.Equal(t, "pri_ultimate", sub.PaddlePriceID.String)
		assert.Equal(t, 3_000_000, entStore.last.ExtraCredits)
		assert.Equal(t, "ultimate", entStore.last.PlanID)
	})

	t.Run("bills them yearly on a yearly plan", func(t *testing.T) {
		m, api, _ := newAddonManager(t, addonItem("pri_ultimate_yearly", 1))

		_, err := m.SetCreditAddon(ctx, addonSubscription, 1, "app-1")
		require.NoError(t, err)
		assert.Contains(t, api.patches[0], `{"price_id":"pri_credits_yearly","quantity":1}`)
	})

	t.Run("removes them at zero", func(t *testing.T) {
		m, api, entStore := newAddonManager(t, addonItem("pri_ultimate", 1), addonItem("pri_credits", 2))

		sub, err := m.SetCreditAddon(ctx, addonSubscription, 0, "app-1")
		require.NoError(t, err)
		assert.Equal(t, []string{
			`{"items":[{"price_id":"pri_ultimate","quantity":1}],"proration_billing_mode":"prorated_immediately"}`,
		}, api.patches)
		assert.Equal(t, 0, sub.CreditAddonQuantity)
		assert.Equal(t, 0, entStore.last.ExtraCredits)
	})

	t.Run("works on a plan price no longer in the config", func(t *testing.T) {
		m, api, _ := newAddonManager(t, addonItem("pri_ultimate_old", 1))

		_, err := m.SetCreditAddon(ctx, addonSubscription, 1, "app-1")
		require.NoError(t, err)
		assert.Contains(t, api.patches[0], `{"price_id":"pri_ultimate_old","quantity":1},{"price_id":"pri_credits","quantity":1}`)
	})

	t.Run("isn't sold with every plan", func(t *testing.T) {
		m, api, _ := newAddonManager(t, addonItem("pri_premium", 1))

		_, err := m.SetCreditAddon(ctx, addonSubscription, 1, "app-1")
		assert.ErrorIs(t, err, ErrCreditAddonUnavailable)
		assert.Empty(t, api.patches)
	})

	t.Run("previews the charge", func(t *testing.T) {
		m, api, _ := newAddonManager(t, addonItem("pri_ultimate", 1))

		charge, err := m.PreviewCreditAddon(ctx, addonSubscription, 2)
		require.NoError(t, err)
		assert.Equal(t, &CreditAddonCharge{Action: "charge", Amount: "250", RecurringAmount: "2499", CurrencyCode: "USD"}, charge)
		assert.Empty(t, api.patches)
	})
}

func TestChangePlanKeepsCreditAddon(t *testing.T) {
	ctx := context.Background()

	t.Run("to yearly at the yearly price", func(t *testing.T) {
		m, api, entStore := newAddonManager(t, addonItem("pri_ultimate", 1), addonItem("pri_credits", 2))

		sub, err := m.ChangePlan(ctx, addonSubscription, "pri_ultimate_yearly", "app-1")
		require.NoError(t, err)
		assert.Equal(t, []string{
			`{"items":[{"price_id":"pri_ultimate_yearly","quantity":1},{"price_id":"pri_credits_yearly","quantity":2}],"proration_billing_mode":"prorated_immediately"}`,
		}, api.patches)
		assert.Equal(t, 2, sub.CreditAddonQuantity)
		assert.Equal(t, 2_000_000, entStore.last.ExtraCredits)
	})

	t.Run("but not to a plan without it", func(t *testing.T) {
		m, api, entStore := newAddonManager(t, addonItem("pri_ultimate", 1), addonItem("pri_credits", 2))

		sub, err := m.ChangePlan(ctx, addonSubscription, "pri_premium", "app-1")
		require.NoError(t, err)
		assert.Equal(t, []string{
			`{"items":[{"price_id":"pri_premium","quantity":1}],"proration_billing_mode":"prorated_immediately"}`,
		}, api.patches)
		assert.Equal(t, 0, sub.CreditAddonQuantity)
		assert.Equal(t, 0, entStore.last.ExtraCredits)
	})
}
