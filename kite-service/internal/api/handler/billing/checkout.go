package billing

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/NdoleStudio/lemonsqueezy-go"
	"github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
)

func (h *BillingHandler) HandleAppCheckout(c *handler.Context, req wire.BillingCheckoutRequest) (*wire.BillingCheckoutResponse, error) {
	provider := h.config.CheckoutProvider
	yearly := req.Interval == wire.BillingIntervalYearly

	plan := h.planManager.PlanByID(req.PlanID)
	if plan == nil || plan.Hidden {
		return nil, handler.ErrBadRequest("unknown_plan", "There is no such plan")
	}
	priceID := plan.PriceID(provider, yearly)
	if priceID == "" {
		return nil, handler.ErrBadRequest("unknown_plan", fmt.Sprintf("The plan can't be bought %s", req.Interval))
	}

	if err := h.checkNotPaid(c.Context(), c.App.ID, ""); err != nil {
		return nil, err
	}

	user, err := h.userStore.User(c.Context(), c.Session.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	redirectURL := fmt.Sprintf("%s/apps/%s/premium", h.config.AppPublicBaseURL, c.App.ID)

	if provider == model.SubscriptionSourcePaddle {
		return h.paddleCheckout(c, user, priceID, yearly, redirectURL)
	}

	variantID, err := strconv.Atoi(priceID)
	if err != nil {
		return nil, fmt.Errorf("failed to convert variant ID to int: %w", err)
	}

	storeID, err := strconv.Atoi(h.config.LemonSqueezyStoreID)
	if err != nil {
		return nil, fmt.Errorf("failed to convert store ID to int: %w", err)
	}

	var discountCode string
	if yearly && h.config.Sale.Active(h.now()) {
		discountCode = h.config.Sale.Code
	}

	res, _, err := h.client.Checkouts.Create(
		c.Context(),
		storeID,
		variantID,
		&lemonsqueezy.CheckoutCreateAttributes{
			TestMode: ptr(h.config.TestMode),
			CheckoutOptions: lemonsqueezy.CheckoutCreateOptions{
				Embed: ptr(true),
			},
			CheckoutData: lemonsqueezy.CheckoutCreateData{
				Name:         user.DisplayName,
				Email:        user.Email,
				DiscountCode: discountCode,
				Custom: map[string]any{
					"user_id": c.Session.UserID,
					"app_id":  c.App.ID,
				},
			},
			ProductOptions: lemonsqueezy.CheckoutCreateProductOptions{
				RedirectURL: redirectURL,
			},
			ExpiresAt: ptr(time.Now().UTC().Add(time.Hour).Format(time.RFC3339)),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create checkout: %w", err)
	}

	return &wire.BillingCheckoutResponse{
		Provider: string(model.SubscriptionSourceLemonSqueezy),
		URL:      res.Data.Attributes.URL,
	}, nil
}

// checkNotPaid returns an error if the app has a subscription that's still
// paid for, or will be once a failed payment is recovered. Another checkout
// would charge for the same time twice, like when the checkout was opened
// twice, or a cancelled subscription has time left. Plans are switched on the
// subscription instead, see HandleSubscriptionPlanUpdate.
//
// The subscription with exceptID doesn't count, like the one a move replaces.
func (h *BillingHandler) checkNotPaid(ctx context.Context, appID string, exceptID string) error {
	subscriptions, err := h.subscriptionStore.SubscriptionsByAppID(ctx, appID)
	if err != nil {
		return fmt.Errorf("failed to get subscriptions: %w", err)
	}

	for _, s := range subscriptions {
		if exceptID != "" && s.ID == exceptID {
			continue
		}
		if s.IsActive() {
			return handler.ErrBadRequest("already_subscribed", fmt.Sprintf(
				"This app already has %s. Switch plans instead of buying a second one.", s.DisplayName,
			))
		}
		if h.resumable(s) {
			return handler.ErrBadRequest("already_subscribed", fmt.Sprintf(
				"This app has %s until %s. Click Resume plan to keep it and switch plans.", s.DisplayName, s.EndsAt.Time.Format("January 2, 2006"),
			))
		}
		if paidUntil := s.PaidUntil(); s.Status == model.SubscriptionStatusCancelled && paidUntil.Valid && paidUntil.Time.After(h.now()) {
			return handler.ErrBadRequest("already_subscribed", fmt.Sprintf(
				"This app has %s until %s. You can buy a plan again once it ends.", s.DisplayName, paidUntil.Time.Format("January 2, 2006"),
			))
		}
	}
	return nil
}

// paddleCheckout creates the transaction that Paddle.js opens the checkout of.
func (h *BillingHandler) paddleCheckout(
	c *handler.Context,
	user *model.User,
	priceID string,
	yearly bool,
	successURL string,
) (*wire.BillingCheckoutResponse, error) {
	req := &paddle.CreateTransactionRequest{
		Items: []paddle.CreateTransactionItems{
			*paddle.NewCreateTransactionItemsTransactionItemFromCatalog(&paddle.TransactionItemFromCatalog{
				PriceID:  priceID,
				Quantity: 1,
			}),
		},
	}
	if yearly && h.config.Sale.Active(h.now()) {
		req.DiscountID = ptr(h.config.Sale.PaddleDiscountID)
	}

	return h.openPaddleTransaction(c, user, c.App.ID, req, successURL)
}

// openPaddleTransaction creates the transaction of req for Paddle.js to open
// the checkout of. The user and app are set here rather than in the browser,
// so they can't be changed, and Paddle keeps them on the subscription.
func (h *BillingHandler) openPaddleTransaction(
	c *handler.Context,
	user *model.User,
	appID string,
	req *paddle.CreateTransactionRequest,
	successURL string,
) (*wire.BillingCheckoutResponse, error) {
	if h.paddle == nil {
		return nil, fmt.Errorf("checkout goes to Paddle, but Paddle is not configured")
	}

	if req.CustomData == nil {
		req.CustomData = paddle.CustomData{}
	}
	req.CustomData["user_id"] = user.ID
	req.CustomData["app_id"] = appID

	txn, err := h.paddle.CreateTransaction(c.Context(), req)
	if err != nil {
		items, _ := json.Marshal(req.Items)
		slog.Error(
			"Failed to create Paddle transaction",
			slog.String("items", string(items)),
			slog.Any("custom_data", req.CustomData),
			slog.String("error", err.Error()),
		)
		return nil, handler.ErrInternal("Failed to reach our payment provider, please try again")
	}

	return &wire.BillingCheckoutResponse{
		Provider:            string(model.SubscriptionSourcePaddle),
		PaddleTransactionID: txn.ID,
		PaddleClientToken:   h.config.Paddle.ClientToken,
		PaddleSandbox:       h.config.Paddle.Sandbox,
		CustomerEmail:       user.Email,
		SuccessURL:          successURL,
	}, nil
}

func ptr[T any](v T) *T {
	return &v
}
