package billing

import (
	"net/http"
	"testing"

	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

// testCreditAddon is sold with Plus, monthly only.
var testCreditAddon = model.CreditAddon{
	Credits:         1_000_000,
	Price:           5,
	YearlyPrice:     50,
	PlanIDs:         []string{"plus"},
	MaxQuantity:     10,
	PaddleProductID: "pro_credits",
	PaddlePriceID:   "pri_credits",
}

func creditAddonSubscription(source model.SubscriptionSource, productID string) *model.Subscription {
	sub := &model.Subscription{
		ID:     "sub-1",
		UserID: "user-1",
		Source: source,
		Status: model.SubscriptionStatusActive,
	}
	if source == model.SubscriptionSourcePaddle {
		sub.PaddleSubscriptionID = null.StringFrom("sub_1")
		sub.PaddleProductID = null.StringFrom(productID)
	} else {
		sub.LemonsqueezySubscriptionID = null.StringFrom("ls_1")
		sub.LemonsqueezyProductID = null.StringFrom("1")
	}
	return sub
}

func TestCreditAddonGet(t *testing.T) {
	server := newTestBillingServer(t, BillingHandlerConfig{})

	code, resp := request[wire.BillingCreditAddon](t, server, http.MethodGet, "/v1/billing/credit-addon", "")
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, wire.BillingCreditAddon{
		Credits:     1_000_000,
		Price:       5,
		MaxQuantity: 10,
		PlanIDs:     []string{"plus"},
	}, resp.Data, "no yearly price without a Paddle price for it")
}

func TestCreditPackGet(t *testing.T) {
	server := newTestBillingServer(t, BillingHandlerConfig{
		CreditPack: model.CreditPack{
			Credits: 100_000, Price: 0.5, MaxQuantity: 100,
			PaddleProductID: "pro_credits", PaddlePriceID: "pri_credits",
		},
	})

	code, resp := request[wire.BillingCreditPack](t, server, http.MethodGet, "/v1/billing/credit-pack", "")
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, wire.BillingCreditPack{
		Enabled: true, Credits: 100_000, Price: 0.5, MaxQuantity: 100,
	}, resp.Data)
}

func TestCreditAddonUpdate(t *testing.T) {
	paddleResponse := `{
		"id": "sub_1",
		"status": "active",
		"customer_id": "ctm_1",
		"created_at": "2026-11-01T00:00:00Z",
		"updated_at": "2026-11-02T00:00:00Z",
		"next_billed_at": "2026-12-01T00:00:00Z",
		"items": [
			{"quantity": 1, "price": {"id": "pri_plus", "product_id": "pro_plus"}, "product": {"name": "Plus"}},
			{"quantity": 2, "price": {"id": "pri_credits", "product_id": "pro_credits"}, "product": {"name": "Extra credits"}}
		]
	}`

	t.Run("adds extra credits", func(t *testing.T) {
		server := newTestBillingServer(t, BillingHandlerConfig{})
		server.subStore.byApp = []*model.Subscription{creditAddonSubscription(model.SubscriptionSourcePaddle, "pro_plus")}
		server.response = paddleResponse

		code, resp := request[wire.Subscription](t, server, http.MethodPut, "/v1/subscriptions/sub-1/credit-addon", `{"quantity": 2}`)
		require.Equal(t, http.StatusOK, code, resp.Error)
		assert.Equal(t, 2, resp.Data.CreditAddonQuantity)

		require.Len(t, server.requests, 2)
		assert.Equal(t, `PATCH /subscriptions/sub_1 {"items":[{"price_id":"pri_plus","quantity":1},{"price_id":"pri_credits","quantity":2}],"proration_billing_mode":"prorated_immediately"}`, server.requests[1])
	})

	t.Run("previews the charge", func(t *testing.T) {
		server := newTestBillingServer(t, BillingHandlerConfig{})
		server.subStore.byApp = []*model.Subscription{creditAddonSubscription(model.SubscriptionSourcePaddle, "pro_plus")}
		server.response = paddleResponse[:len(paddleResponse)-1] +
			`, "update_summary": {"result": {"action": "credit", "amount": "167", "currency_code": "EUR"}}, "recurring_transaction_details": {"totals": {"grand_total": "1999", "currency_code": "EUR"}}}`

		code, resp := request[wire.SubscriptionCreditAddonPreviewResponse](t, server, http.MethodPost, "/v1/subscriptions/sub-1/credit-addon/preview", `{"quantity": 1}`)
		require.Equal(t, http.StatusOK, code, resp.Error)
		assert.Equal(t, wire.SubscriptionCreditAddonPreviewResponse{Action: "credit", Amount: "167", RecurringAmount: "1999", CurrencyCode: "EUR"}, resp.Data)
		assert.Contains(t, server.requests[1], "PATCH /subscriptions/sub_1/preview ")
	})

	rejected := []struct {
		name string
		sub  *model.Subscription
		body string
		code int
		err  string
	}{
		{"on Lemon Squeezy", creditAddonSubscription(model.SubscriptionSourceLemonSqueezy, ""), `{"quantity": 1}`, http.StatusBadRequest, "unmovable_credit_addon"},
		{"on a plan without them", creditAddonSubscription(model.SubscriptionSourcePaddle, "pro_premium"), `{"quantity": 1}`, http.StatusBadRequest, "credit_addon_unavailable"},
		{"over the maximum", creditAddonSubscription(model.SubscriptionSourcePaddle, "pro_plus"), `{"quantity": 11}`, http.StatusBadRequest, "credit_addon_limit"},
		{"below zero", creditAddonSubscription(model.SubscriptionSourcePaddle, "pro_plus"), `{"quantity": -1}`, http.StatusBadRequest, "validation_failed"},
		{"of another user", func() *model.Subscription {
			sub := creditAddonSubscription(model.SubscriptionSourcePaddle, "pro_plus")
			sub.UserID = "user-2"
			return sub
		}(), `{"quantity": 1}`, http.StatusForbidden, "missing_access"},
		{"of an inactive subscription", func() *model.Subscription {
			sub := creditAddonSubscription(model.SubscriptionSourcePaddle, "pro_plus")
			sub.Status = model.SubscriptionStatusExpired
			return sub
		}(), `{"quantity": 1}`, http.StatusBadRequest, "inactive_subscription"},
	}
	for _, tc := range rejected {
		t.Run("rejects extra credits "+tc.name, func(t *testing.T) {
			server := newTestBillingServer(t, BillingHandlerConfig{})
			server.subStore.byApp = []*model.Subscription{tc.sub}

			code, resp := request[wire.Subscription](t, server, http.MethodPut, "/v1/subscriptions/sub-1/credit-addon", tc.body)
			assert.Equal(t, tc.code, code)
			require.NotNil(t, resp.Error)
			assert.Equal(t, tc.err, resp.Error.Code)
			assert.Empty(t, server.requests)
		})
	}
}
