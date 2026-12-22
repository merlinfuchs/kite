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
	"time"

	"github.com/NdoleStudio/lemonsqueezy-go"
	"github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/config"
	corebilling "github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/core/plan"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

type fakeUserStore struct {
	store.UserStore
}

func (fakeUserStore) User(ctx context.Context, id string) (*model.User, error) {
	return &model.User{ID: id, Email: "user@example.com"}, nil
}

var paddlePlans = []model.Plan{
	{ID: "basic"},
	{
		ID:                          "plus",
		LemonSqueezyProductID:       "1",
		LemonSqueezyVariantID:       "10",
		LemonSqueezyYearlyVariantID: "11",
		PaddleProductID:             "pro_plus",
		PaddlePriceID:               "pri_plus",
		PaddleYearlyPriceID:         "pri_plus_yearly",
	},
	// Only sold monthly through Paddle.
	{ID: "premium", PaddleProductID: "pro_premium", PaddlePriceID: "pri_premium", LemonSqueezyYearlyVariantID: "21"},
}

type testBillingServer struct {
	http.Handler
	subStore *fakeSubscriptionStore
	// requests are the method, path and body of each request to the Paddle API.
	requests []string
	// response is what the stubbed Paddle API answers.
	response string
	// responses, if set, are answered in turn instead of response.
	responses []string
}

func newTestBillingServer(t *testing.T, cfg BillingHandlerConfig) *testBillingServer {
	s := &testBillingServer{subStore: &fakeSubscriptionStore{}}

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.requests = append(s.requests, r.Method+" "+r.URL.Path+" "+string(bytes.TrimSpace(body)))
		response := s.response
		if len(s.responses) > 0 {
			response, s.responses = s.responses[0], s.responses[1:]
		}
		_, _ = w.Write([]byte(`{"data": ` + response + `}`))
	}))
	t.Cleanup(api.Close)

	entStore := &fakeEntitlementStore{}
	planManager := plan.NewPlanManager(entStore, s.subStore, nil, nil, paddlePlans, plan.PlanManagerConfig{CreditAddon: testCreditAddon})
	paddleClient, err := paddle.New("key", paddle.WithBaseURL(api.URL))
	require.NoError(t, err)
	// Both providers' APIs are stubbed by the same server.
	lsClient := lemonsqueezy.New(lemonsqueezy.WithBaseURL(api.URL), lemonsqueezy.WithAPIKey("key"))
	subManager := corebilling.NewSubscriptionManager(s.subStore, entStore, planManager, lsClient, paddleClient)

	cfg.AppPublicBaseURL = "https://kite.onl"
	cfg.LemonSqueezyStoreID = "1"
	h := NewBillingHandler(cfg, fakeUserStore{}, s.subStore, planManager, subManager, lsClient, paddleClient)

	// Stands in for the session and app middleware.
	withApp := func(next handler.HandlerFunc) handler.HandlerFunc {
		return func(c *handler.Context) error {
			c.Session = &model.Session{UserID: "user-1"}
			c.App = &model.App{ID: "app-1"}
			return next(c)
		}
	}
	mux := http.NewServeMux()
	group := handler.Group(mux, "/v1")
	group.Get("/billing/plans", handler.Typed(h.HandleBillingPlanList))
	group.Post("/checkout", withApp(handler.TypedWithBody(h.HandleAppCheckout)))
	group.Put("/subscriptions/{subscriptionID}/plan", withApp(handler.TypedWithBody(h.HandleSubscriptionPlanUpdate)))
	group.Post("/subscriptions/{subscriptionID}/move", withApp(handler.Typed(h.HandleSubscriptionMove)))
	group.Post("/subscriptions/{subscriptionID}/resume", withApp(handler.Typed(h.HandleSubscriptionResume)))
	group.Get("/subscriptions", withApp(handler.Typed(h.HandleAppSubscriptionList)))
	group.Post("/billing/move-link", handler.TypedWithBody(h.HandleSubscriptionMoveLink))
	group.Get("/billing/credit-addon", handler.Typed(h.HandleBillingCreditAddonGet))
	group.Put("/subscriptions/{subscriptionID}/credit-addon", withApp(handler.TypedWithBody(h.HandleSubscriptionCreditAddonUpdate)))
	group.Post("/subscriptions/{subscriptionID}/credit-addon/preview", withApp(handler.TypedWithBody(h.HandleSubscriptionCreditAddonPreview)))
	s.Handler = mux
	return s
}

func request[T any](t *testing.T, server http.Handler, method string, path string, body string) (int, wire.APIResponse[T]) {
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	var resp wire.APIResponse[T]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp), rec.Body.String())
	return rec.Code, resp
}

func TestPaddleCheckout(t *testing.T) {
	cfg := BillingHandlerConfig{
		CheckoutProvider: model.SubscriptionSourcePaddle,
		Paddle:           config.BillingPaddleConfig{ClientToken: "test_token", Sandbox: true},
	}

	t.Run("creates a transaction with the user and app", func(t *testing.T) {
		server := newTestBillingServer(t, cfg)
		server.response = `{"id": "txn_1"}`

		code, resp := request[wire.BillingCheckoutResponse](t, server, http.MethodPost, "/v1/checkout", `{"plan_id": "plus", "interval": "yearly"}`)
		require.Equal(t, http.StatusOK, code)
		assert.Equal(t, wire.BillingCheckoutResponse{
			Provider:            "paddle",
			PaddleTransactionID: "txn_1",
			PaddleClientToken:   "test_token",
			PaddleSandbox:       true,
			CustomerEmail:       "user@example.com",
			SuccessURL:          "https://kite.onl/apps/app-1/premium",
		}, resp.Data)

		require.Len(t, server.requests, 1)
		assert.Equal(t, `POST /transactions {"items":[{"quantity":1,"price_id":"pri_plus_yearly"}],"custom_data":{"app_id":"app-1","user_id":"user-1"}}`, server.requests[0])
	})

	t.Run("applies the sale to yearly plans", func(t *testing.T) {
		cfg := cfg
		cfg.Sale = config.BillingSaleConfig{
			Name: "Black Week", Code: "BW", Percent: 30, PaddleDiscountID: "dsc_1",
			StartsAt: time.Now().Add(-time.Hour), EndsAt: time.Now().Add(time.Hour),
		}
		server := newTestBillingServer(t, cfg)
		server.response = `{"id": "txn_1"}`

		request[wire.BillingCheckoutResponse](t, server, http.MethodPost, "/v1/checkout", `{"plan_id": "plus", "interval": "yearly"}`)
		request[wire.BillingCheckoutResponse](t, server, http.MethodPost, "/v1/checkout", `{"plan_id": "plus", "interval": "monthly"}`)
		require.Len(t, server.requests, 2)
		assert.Contains(t, server.requests[0], `"discount_id":"dsc_1"`)
		assert.NotContains(t, server.requests[1], `discount_id`)
	})

	t.Run("rejects apps that still have a paid plan", func(t *testing.T) {
		for name, tt := range map[string]struct {
			sub     model.Subscription
			message string
		}{
			"active": {
				model.Subscription{Status: model.SubscriptionStatusActive, DisplayName: "Kite Plus"},
				"This app already has Kite Plus. Switch plans instead of buying a second one.",
			},
			"past due": {
				model.Subscription{Status: model.SubscriptionStatusPastDue, DisplayName: "Kite Plus"},
				"This app already has Kite Plus. Switch plans instead of buying a second one.",
			},
			"cancelled with time left": {
				model.Subscription{
					Status:      model.SubscriptionStatusCancelled,
					DisplayName: "Kite Plus",
					EndsAt:      null.TimeFrom(time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)),
				},
				"This app has Kite Plus until January 1, 2099. You can buy a plan again once it ends.",
			},
			"cancelled on Paddle with time left": {
				model.Subscription{
					Source:      model.SubscriptionSourcePaddle,
					Status:      model.SubscriptionStatusCancelled,
					DisplayName: "Kite Plus",
					EndsAt:      null.TimeFrom(time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)),
				},
				"This app has Kite Plus until January 1, 2099. Click Resume plan to keep it and switch plans.",
			},
		} {
			t.Run(name, func(t *testing.T) {
				server := newTestBillingServer(t, cfg)
				server.subStore.byApp = []*model.Subscription{&tt.sub}

				code, resp := request[wire.BillingCheckoutResponse](t, server, http.MethodPost, "/v1/checkout", `{"plan_id": "plus", "interval": "monthly"}`)
				assert.Equal(t, http.StatusBadRequest, code)
				assert.Equal(t, tt.message, resp.Error.Message)
				assert.Empty(t, server.requests)
			})
		}
	})

	t.Run("allows apps whose plan ended", func(t *testing.T) {
		for _, sub := range []model.Subscription{
			{Status: model.SubscriptionStatusExpired, EndsAt: null.TimeFrom(time.Now().Add(-time.Hour))},
			{Status: model.SubscriptionStatusCancelled, EndsAt: null.TimeFrom(time.Now().Add(-time.Hour))},
		} {
			server := newTestBillingServer(t, cfg)
			server.subStore.byApp = []*model.Subscription{&sub}
			server.response = `{"id": "txn_1"}`

			code, _ := request[wire.BillingCheckoutResponse](t, server, http.MethodPost, "/v1/checkout", `{"plan_id": "plus", "interval": "monthly"}`)
			assert.Equal(t, http.StatusOK, code, sub.Status)
		}
	})

	t.Run("rejects plans Paddle doesn't sell", func(t *testing.T) {
		server := newTestBillingServer(t, cfg)

		for _, body := range []string{
			`{"plan_id": "basic", "interval": "monthly"}`,
			`{"plan_id": "premium", "interval": "yearly"}`,
			`{"plan_id": "unknown", "interval": "monthly"}`,
			`{"plan_id": "plus", "interval": "weekly"}`,
		} {
			code, resp := request[wire.BillingCheckoutResponse](t, server, http.MethodPost, "/v1/checkout", body)
			assert.Equal(t, http.StatusBadRequest, code, body)
			assert.False(t, resp.Success)
		}
		assert.Empty(t, server.requests)
	})
}

func TestLemonSqueezyCheckoutSale(t *testing.T) {
	start := time.Now().Add(-time.Hour)
	end := time.Now().Add(time.Hour)
	for name, tt := range map[string]struct {
		interval string
		start    time.Time
		discount bool
	}{
		"yearly during the sale":  {"yearly", start, true},
		"monthly during the sale": {"monthly", start, false},
		"yearly before the sale":  {"yearly", end, false},
	} {
		t.Run(name, func(t *testing.T) {
			server := newTestBillingServer(t, BillingHandlerConfig{
				CheckoutProvider: model.SubscriptionSourceLemonSqueezy,
				Sale:             config.BillingSaleConfig{Name: "Black Week", Code: "BW", Percent: 30, StartsAt: tt.start, EndsAt: end},
			})
			server.response = `{"id": "1", "attributes": {"url": "https://kite.lemonsqueezy.com/checkout/1"}}`

			code, resp := request[wire.BillingCheckoutResponse](t, server, http.MethodPost, "/v1/checkout", `{"plan_id": "plus", "interval": "`+tt.interval+`"}`)
			require.Equal(t, http.StatusOK, code, resp.Error)
			assert.Equal(t, "https://kite.lemonsqueezy.com/checkout/1", resp.Data.URL)
			require.Len(t, server.requests, 1)
			assert.Equal(t, tt.discount, strings.Contains(server.requests[0], `"discount_code":"BW"`), server.requests[0])
		})
	}
}

func TestBillingPlanListYearlyPrice(t *testing.T) {
	plans := []model.Plan{
		{ID: "plus", YearlyPrice: 29.99, LemonSqueezyYearlyVariantID: "11", PaddleYearlyPriceID: "pri_plus_yearly"},
		{ID: "premium", YearlyPrice: 59.99, LemonSqueezyYearlyVariantID: "21"},
	}

	for provider, want := range map[model.SubscriptionSource][]float32{
		model.SubscriptionSourceLemonSqueezy: {29.99, 59.99},
		model.SubscriptionSourcePaddle:       {29.99, 0},
	} {
		h := NewBillingHandler(BillingHandlerConfig{CheckoutProvider: provider}, nil, nil,
			plan.NewPlanManager(nil, nil, nil, nil, plans, plan.PlanManagerConfig{}), nil, nil, nil)
		res, err := h.HandleBillingPlanList(nil)
		require.NoError(t, err)
		assert.Equal(t, want, []float32{(*res)[0].YearlyPrice, (*res)[1].YearlyPrice}, provider)
	}
}

func TestPaddlePlanSwitch(t *testing.T) {
	// Checkout still goes to Lemon Squeezy, but the subscription is from Paddle.
	server := newTestBillingServer(t, BillingHandlerConfig{})
	server.subStore.byApp = []*model.Subscription{{
		ID:                   "sub-1",
		UserID:               "user-1",
		Source:               model.SubscriptionSourcePaddle,
		Status:               model.SubscriptionStatusActive,
		PaddleSubscriptionID: null.StringFrom("sub_1"),
		PaddleProductID:      null.StringFrom("pro_plus"),
		PaddlePriceID:        null.StringFrom("pri_plus"),
	}}
	server.response = `{
		"id": "sub_1",
		"status": "active",
		"customer_id": "ctm_1",
		"created_at": "2026-11-01T00:00:00Z",
		"updated_at": "2026-11-02T00:00:00Z",
		"next_billed_at": "2027-11-02T00:00:00Z",
		"items": [{"price": {"id": "pri_plus_yearly", "product_id": "pro_plus"}, "product": {"name": "Plus"}}],
		"custom_data": {"user_id": "user-1", "app_id": "app-1"}
	}`

	code, resp := request[wire.Subscription](t, server, http.MethodPut, "/v1/subscriptions/sub-1/plan", `{"plan_id": "plus", "interval": "yearly"}`)
	require.Equal(t, http.StatusOK, code, resp.Error)
	assert.Equal(t, "plus", resp.Data.PlanID)
	assert.Equal(t, wire.BillingIntervalYearly, resp.Data.Interval)

	require.Len(t, server.requests, 2)
	assert.Equal(t, `PATCH /subscriptions/sub_1 {"items":[{"price_id":"pri_plus_yearly","quantity":1}],"proration_billing_mode":"prorated_immediately"}`, server.requests[1])

	t.Run("rejects the plan it's on", func(t *testing.T) {
		server.requests = nil
		server.subStore.byApp[0].PaddlePriceID = null.StringFrom("pri_plus_yearly")

		code, resp := request[wire.Subscription](t, server, http.MethodPut, "/v1/subscriptions/sub-1/plan", `{"plan_id": "plus", "interval": "yearly"}`)
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Equal(t, "plan_unchanged", resp.Error.Code)
		assert.Empty(t, server.requests)
	})

	t.Run("rejects a subscription moved from Lemon Squeezy before its first payment", func(t *testing.T) {
		server.requests = nil
		server.subStore.byApp[0].PaddlePriceID = null.StringFrom("pri_plus")
		server.response = `{
			"id": "sub_1",
			"status": "active",
			"customer_id": "ctm_1",
			"started_at": "2026-11-01T00:00:00Z",
			"current_billing_period": {"starts_at": "2026-11-01T00:00:00Z", "ends_at": "2027-11-02T00:00:00Z"},
			"items": [{"price": {"id": "pri_plus", "product_id": "pro_plus"}, "product": {"name": "Plus"}}],
			"custom_data": {"user_id": "user-1", "app_id": "app-1", "moved_from_lemonsqueezy_id": "ls_1", "moved": true}
		}`

		code, resp := request[wire.Subscription](t, server, http.MethodPut, "/v1/subscriptions/sub-1/plan", `{"plan_id": "plus", "interval": "yearly"}`)
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Equal(t, "moved_subscription", resp.Error.Code)
		assert.Contains(t, resp.Error.Message, "November 2, 2027")
	})
}

func TestSubscriptionMove(t *testing.T) {
	cfg := BillingHandlerConfig{
		CheckoutProvider: model.SubscriptionSourcePaddle,
		Paddle:           config.BillingPaddleConfig{ClientToken: "test_token"},
	}
	renewsAt := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	lemonSqueezySub := func() *model.Subscription {
		return &model.Subscription{
			ID:                         "sub-1",
			UserID:                     "user-1",
			Source:                     model.SubscriptionSourceLemonSqueezy,
			Status:                     model.SubscriptionStatusActive,
			RenewsAt:                   null.TimeFrom(renewsAt),
			LemonsqueezySubscriptionID: null.StringFrom("ls_1"),
			LemonsqueezyProductID:      null.StringFrom("1"),
			LemonsqueezyVariantID:      null.StringFrom("11"),
		}
	}

	t.Run("opens a $0 checkout of the plan's price", func(t *testing.T) {
		server := newTestBillingServer(t, cfg)
		server.subStore.byApp = []*model.Subscription{lemonSqueezySub()}
		server.response = `{"id": "txn_1"}`

		_, list := request[wire.SubscriptionListResponse](t, server, http.MethodGet, "/v1/subscriptions", "")
		require.Len(t, list.Data, 1)
		assert.True(t, list.Data[0].Movable)

		code, resp := request[wire.SubscriptionMoveResponse](t, server, http.MethodPost, "/v1/subscriptions/sub-1/move", "")
		require.Equal(t, http.StatusOK, code, resp.Error)
		assert.Equal(t, "txn_1", resp.Data.PaddleTransactionID)

		require.Len(t, server.requests, 1)
		var txn struct {
			Items []struct {
				Price struct {
					Name         string         `json:"name"`
					ProductID    string         `json:"product_id"`
					BillingCycle map[string]any `json:"billing_cycle"`
					UnitPrice    map[string]any `json:"unit_price"`
				} `json:"price"`
			} `json:"items"`
			CustomData map[string]any `json:"custom_data"`
		}
		require.NoError(t, json.Unmarshal([]byte(strings.TrimPrefix(server.requests[0], "POST /transactions ")), &txn))
		price := txn.Items[0].Price
		assert.Equal(t, "pro_plus", price.ProductID)
		assert.Equal(t, map[string]any{"interval": "year", "frequency": float64(1)}, price.BillingCycle)
		assert.Equal(t, map[string]any{"amount": "0", "currency_code": "USD"}, price.UnitPrice)
		assert.Contains(t, price.Name, renewsAt.Format("January 2, 2006"))
		assert.Equal(t, map[string]any{
			"user_id":                    "user-1",
			"app_id":                     "app-1",
			"moved_from_lemonsqueezy_id": "ls_1",
		}, txn.CustomData)
	})

	for _, status := range []string{model.SubscriptionStatusPastDue, model.SubscriptionStatusUnpaid} {
		t.Run("charges the plan's price of a subscription that's "+status, func(t *testing.T) {
			server := newTestBillingServer(t, cfg)
			sub := lemonSqueezySub()
			sub.Status = status
			sub.RenewsAt = null.TimeFrom(time.Now().Add(-48 * time.Hour))
			server.subStore.byApp = []*model.Subscription{sub}
			server.response = `{"id": "txn_1"}`

			_, list := request[wire.SubscriptionListResponse](t, server, http.MethodGet, "/v1/subscriptions", "")
			require.Len(t, list.Data, 1)
			assert.True(t, list.Data[0].Movable)
			assert.True(t, list.Data[0].MoveOverdue)

			code, resp := request[wire.SubscriptionMoveResponse](t, server, http.MethodPost, "/v1/subscriptions/sub-1/move", "")
			require.Equal(t, http.StatusOK, code, resp.Error)

			require.Len(t, server.requests, 1)
			var txn struct {
				Items      []map[string]any `json:"items"`
				CustomData map[string]any   `json:"custom_data"`
			}
			require.NoError(t, json.Unmarshal([]byte(strings.TrimPrefix(server.requests[0], "POST /transactions ")), &txn))
			assert.Equal(t, []map[string]any{{"price_id": "pri_plus_yearly", "quantity": float64(1)}}, txn.Items)
			assert.Equal(t, map[string]any{
				"user_id":                    "user-1",
				"app_id":                     "app-1",
				"moved_from_lemonsqueezy_id": "ls_1",
				"move_charged":               true,
			}, txn.CustomData)
		})
	}

	t.Run("rejects an unpaid subscription of an app with a new plan", func(t *testing.T) {
		server := newTestBillingServer(t, cfg)
		sub := lemonSqueezySub()
		sub.Status = model.SubscriptionStatusUnpaid
		server.subStore.byApp = []*model.Subscription{sub, {
			ID:          "sub-2",
			UserID:      "user-1",
			DisplayName: "Kite Plus",
			Source:      model.SubscriptionSourcePaddle,
			Status:      model.SubscriptionStatusActive,
		}}

		code, resp := request[wire.SubscriptionMoveResponse](t, server, http.MethodPost, "/v1/subscriptions/sub-1/move", "")
		assert.Equal(t, http.StatusBadRequest, code)
		assert.Equal(t, "already_subscribed", resp.Error.Code)
		assert.Empty(t, server.requests)
	})

	for name, tt := range map[string]struct {
		cfg    BillingHandlerConfig
		change func(s *model.Subscription)
	}{
		"while checkout is on Lemon Squeezy": {BillingHandlerConfig{}, func(s *model.Subscription) {}},
		"of another user":                    {cfg, func(s *model.Subscription) { s.UserID = "user-2" }},
		"that's cancelled": {cfg, func(s *model.Subscription) {
			s.Status = model.SubscriptionStatusCancelled
			s.EndsAt = s.RenewsAt
		}},
		"that renews within the hour": {cfg, func(s *model.Subscription) {
			s.RenewsAt = null.TimeFrom(time.Now().Add(30 * time.Minute))
		}},
		"of a variant the plan no longer has": {cfg, func(s *model.Subscription) {
			s.LemonsqueezyVariantID = null.StringFrom("9")
		}},
		"on Paddle": {cfg, func(s *model.Subscription) {
			s.Source = model.SubscriptionSourcePaddle
			s.PaddleProductID = null.StringFrom("pro_plus")
			s.PaddlePriceID = null.StringFrom("pri_plus")
		}},
	} {
		t.Run("rejects a subscription "+name, func(t *testing.T) {
			server := newTestBillingServer(t, tt.cfg)
			sub := lemonSqueezySub()
			tt.change(sub)
			server.subStore.byApp = []*model.Subscription{sub}

			_, list := request[wire.SubscriptionListResponse](t, server, http.MethodGet, "/v1/subscriptions", "")
			require.Len(t, list.Data, 1)
			assert.False(t, list.Data[0].Movable)

			code, resp := request[wire.SubscriptionMoveResponse](t, server, http.MethodPost, "/v1/subscriptions/sub-1/move", "")
			assert.Equal(t, http.StatusBadRequest, code)
			assert.Equal(t, "unmovable_subscription", resp.Error.Code)
			assert.Empty(t, server.requests)
		})
	}
}

func TestSubscriptionMoveLink(t *testing.T) {
	signer := corebilling.NewMoveLinkSigner("secret")
	cfg := BillingHandlerConfig{
		CheckoutProvider: model.SubscriptionSourcePaddle,
		Paddle:           config.BillingPaddleConfig{ClientToken: "test_token"},
		MoveLinks:        signer,
	}
	sub := &model.Subscription{
		ID:                         "sub-1",
		UserID:                     "user-2",
		Source:                     model.SubscriptionSourceLemonSqueezy,
		Status:                     model.SubscriptionStatusActive,
		RenewsAt:                   null.TimeFrom(time.Now().Add(48 * time.Hour)),
		LemonsqueezySubscriptionID: null.StringFrom("ls_1"),
		LemonsqueezyProductID:      null.StringFrom("1"),
		LemonsqueezyVariantID:      null.StringFrom("10"),
	}
	link := corebilling.MoveLink{SubscriptionID: "sub-1", AppID: "app-2", ExpiresAt: time.Now().Add(time.Hour)}
	body := func(token string) string {
		b, _ := json.Marshal(wire.SubscriptionMoveLinkRequest{Token: token})
		return string(b)
	}

	t.Run("opens the checkout for the payer and the app of the link", func(t *testing.T) {
		server := newTestBillingServer(t, cfg)
		server.subStore.byApp = []*model.Subscription{sub}
		server.response = `{"id": "txn_1"}`

		code, resp := request[wire.SubscriptionMoveResponse](t, server, http.MethodPost, "/v1/billing/move-link", body(signer.Sign(link)))
		require.Equal(t, http.StatusOK, code, resp.Error)
		assert.Equal(t, "txn_1", resp.Data.PaddleTransactionID)
		assert.Equal(t, "https://kite.onl/billing/move?moved=true", resp.Data.SuccessURL)
		assert.Empty(t, resp.Data.CustomerEmail)

		require.Len(t, server.requests, 1)
		var txn struct {
			CustomData map[string]any `json:"custom_data"`
		}
		require.NoError(t, json.Unmarshal([]byte(strings.TrimPrefix(server.requests[0], "POST /transactions ")), &txn))
		assert.Equal(t, map[string]any{
			"user_id":                    "user-2",
			"app_id":                     "app-2",
			"moved_from_lemonsqueezy_id": "ls_1",
		}, txn.CustomData)
	})

	expired := link
	expired.ExpiresAt = time.Now().Add(-time.Minute)
	otherSub := link
	otherSub.SubscriptionID = "sub-2"
	for name, tt := range map[string]struct {
		token  string
		status int
		code   string
	}{
		"that expired":                           {signer.Sign(expired), http.StatusBadRequest, "invalid_link"},
		"signed with another key":                {corebilling.NewMoveLinkSigner("other").Sign(link), http.StatusBadRequest, "invalid_link"},
		"of a subscription the app doesn't have": {signer.Sign(otherSub), http.StatusNotFound, "unknown_subscription"},
	} {
		t.Run("rejects a link "+name, func(t *testing.T) {
			server := newTestBillingServer(t, cfg)
			server.subStore.byApp = []*model.Subscription{sub}

			code, resp := request[wire.SubscriptionMoveResponse](t, server, http.MethodPost, "/v1/billing/move-link", body(tt.token))
			assert.Equal(t, tt.status, code)
			assert.Equal(t, tt.code, resp.Error.Code)
			assert.Empty(t, server.requests)
		})
	}
}
