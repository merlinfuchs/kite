package billing

import (
	"fmt"

	"github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
)

func (h *BillingHandler) HandleBillingCreditPackGet(c *handler.Context) (*wire.BillingCreditPackGetResponse, error) {
	pack := h.config.CreditPack
	return &wire.BillingCreditPackGetResponse{
		Enabled: pack.PaddleProductID != "" && pack.PaddlePriceID != "" &&
			pack.Credits > 0 && pack.Price > 0 && pack.MaxQuantity > 0,
		Credits:     pack.Credits,
		Price:       pack.Price,
		MaxQuantity: pack.MaxQuantity,
	}, nil
}

func (h *BillingHandler) HandleCreditPackCheckout(
	c *handler.Context,
	req wire.CreditPackCheckoutRequest,
) (*wire.BillingCheckoutResponse, error) {
	pack := h.config.CreditPack
	if pack.PaddleProductID == "" || pack.PaddlePriceID == "" ||
		pack.Credits <= 0 || pack.Price <= 0 || pack.MaxQuantity <= 0 || h.paddle == nil {
		return nil, handler.ErrBadRequest("credit_pack_unavailable", "Monthly credit subscriptions aren't available right now.")
	}
	if req.Quantity > pack.MaxQuantity {
		return nil, handler.ErrBadRequest(
			"credit_pack_limit",
			fmt.Sprintf("You can buy up to %d packs at a time.", pack.MaxQuantity),
		)
	}

	subscriptions, err := h.subscriptionStore.SubscriptionsByAppID(c.Context(), c.App.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app subscriptions: %w", err)
	}
	for _, subscription := range subscriptions {
		if subscription.PaddleProductID.String == pack.PaddleProductID && subscription.IsActive() {
			return nil, handler.ErrBadRequest(
				"credit_pack_active",
				"This app already has an active monthly credit subscription. Manage it under Subscription history.",
			)
		}
	}

	price, err := h.paddle.GetPrice(c.Context(), &paddle.GetPriceRequest{PriceID: pack.PaddlePriceID})
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly credit price from Paddle: %w", err)
	}
	if price == nil || price.ProductID != pack.PaddleProductID || price.BillingCycle == nil ||
		price.BillingCycle.Interval != paddle.IntervalMonth || price.BillingCycle.Frequency != 1 {
		return nil, handler.ErrBadRequest(
			"credit_pack_price_invalid",
			"Monthly credits require a monthly recurring Paddle price.",
		)
	}

	user, err := h.userStore.User(c.Context(), c.Session.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	paddleRequest := &paddle.CreateTransactionRequest{
		Items: []paddle.CreateTransactionItems{
			*paddle.NewCreateTransactionItemsTransactionItemFromCatalog(&paddle.TransactionItemFromCatalog{
				PriceID:  pack.PaddlePriceID,
				Quantity: req.Quantity,
			}),
		},
		CustomData: paddle.CustomData{
			"credit_pack_id":      "monthly",
			"credit_pack_credits": pack.Credits,
		},
	}
	return h.openPaddleTransaction(
		c,
		user,
		c.App.ID,
		paddleRequest,
		fmt.Sprintf("%s/apps/%s/premium?credits=monthly", h.config.AppPublicBaseURL, c.App.ID),
	)
}
