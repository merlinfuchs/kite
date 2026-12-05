package billing

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	corebilling "github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/util"
)

func (h *BillingHandler) HandleBillingCreditAddonGet(c *handler.Context) (*wire.BillingCreditAddonGetResponse, error) {
	addon := h.planManager.CreditAddon()

	planIDs := []string{}
	for _, plan := range h.planManager.Plans() {
		if addon.SoldWith(&plan) {
			planIDs = append(planIDs, plan.ID)
		}
	}

	res := wire.BillingCreditAddon{
		Credits:     addon.Credits,
		Price:       addon.Price,
		MaxQuantity: addon.MaxQuantity,
		PlanIDs:     planIDs,
	}
	// Only offered yearly with a yearly price, like plans.
	if addon.PaddleYearlyPriceID != "" {
		res.YearlyPrice = addon.YearlyPrice
	}
	return &res, nil
}

func (h *BillingHandler) HandleSubscriptionCreditAddonPreview(
	c *handler.Context,
	req wire.SubscriptionCreditAddonPreviewRequest,
) (*wire.SubscriptionCreditAddonPreviewResponse, error) {
	subscription, err := h.creditAddonSubscription(c, req.Quantity)
	if err != nil {
		return nil, err
	}

	charge, err := h.subscriptionManager.PreviewCreditAddon(c.Context(), subscription, req.Quantity)
	if err != nil {
		return nil, h.creditAddonError(subscription, err)
	}

	action := "charge"
	switch {
	case charge.Amount == "0":
		action = "none"
	case charge.Credit:
		action = "credit"
	}
	return &wire.SubscriptionCreditAddonPreviewResponse{
		Action:          action,
		Amount:          charge.Amount,
		RecurringAmount: charge.RecurringAmount,
		CurrencyCode:    charge.CurrencyCode,
	}, nil
}

func (h *BillingHandler) HandleSubscriptionCreditAddonUpdate(
	c *handler.Context,
	req wire.SubscriptionCreditAddonUpdateRequest,
) (*wire.SubscriptionCreditAddonUpdateResponse, error) {
	subscription, err := h.creditAddonSubscription(c, req.Quantity)
	if err != nil {
		return nil, err
	}

	if subscription.CreditAddonQuantity == req.Quantity {
		return nil, handler.ErrBadRequest("credit_addon_unchanged", "Your subscription already has that many extra credits.")
	}

	updated, err := h.subscriptionManager.SetCreditAddon(c.Context(), subscription, req.Quantity, c.App.ID)
	if err != nil {
		return nil, h.creditAddonError(subscription, err)
	}

	return h.subscriptionToWire(updated, c.Session.UserID), nil
}

// creditAddonSubscription is the subscription of the request if its owner can
// give it quantity units of extra credits.
func (h *BillingHandler) creditAddonSubscription(c *handler.Context, quantity int) (*model.Subscription, error) {
	subscription, err := h.appSubscription(c.Context(), c.App.ID, c.Param("subscriptionID"))
	if err != nil {
		return nil, err
	}

	if subscription.UserID != c.Session.UserID {
		return nil, handler.ErrForbidden("missing_access", "You do not have access to this subscription")
	}

	if subscription.Source != model.SubscriptionSourcePaddle {
		return nil, handler.ErrBadRequest(
			"unmovable_credit_addon",
			"Move your subscription to Paddle first. Then you can add extra credits.",
		)
	}

	if !subscription.IsActive() {
		return nil, handler.ErrBadRequest(
			"inactive_subscription",
			"Only an active subscription can have extra credits.",
		)
	}

	addon := h.planManager.CreditAddon()
	if !addon.SoldWith(h.planManager.PlanBySubscription(subscription)) {
		return nil, h.creditAddonUnavailable()
	}

	if quantity > addon.MaxQuantity {
		return nil, handler.ErrBadRequest(
			"credit_addon_limit",
			fmt.Sprintf("You can add up to %s extra credits a month.", util.FormatNumber(addon.MaxQuantity*addon.Credits)),
		)
	}

	return subscription, nil
}

func (h *BillingHandler) creditAddonError(subscription *model.Subscription, err error) error {
	if errors.Is(err, corebilling.ErrCreditAddonUnavailable) {
		return h.creditAddonUnavailable()
	}

	// Unexpected errors are returned to the client verbatim, so keep the
	// provider's name out of a message the user will read.
	slog.Error(
		"Failed to change the subscription's extra credits",
		slog.String("subscription_id", subscription.ID),
		slog.String("provider_subscription_id", subscription.ProviderID()),
		slog.String("error", err.Error()),
	)
	return handler.ErrInternal("Your extra credits couldn't be changed with our payment provider. Check your payment method and try again.")
}

// creditAddonUnavailable names the plans with extra credits, like "Extra
// credits are only available on Kite Ultimate."
func (h *BillingHandler) creditAddonUnavailable() error {
	addon := h.planManager.CreditAddon()
	var titles []string
	for _, plan := range h.planManager.Plans() {
		if addon.SoldWith(&plan) {
			titles = append(titles, "Kite "+plan.Title)
		}
	}

	message := "Extra credits aren't available."
	if len(titles) > 0 {
		message = fmt.Sprintf("Extra credits are only available on %s.", strings.Join(titles, " and "))
	}
	return handler.ErrBadRequest("credit_addon_unavailable", message)
}
