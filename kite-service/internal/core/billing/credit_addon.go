package billing

import (
	"context"
	"errors"
	"fmt"

	"github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/kitecloud/kite/kite-service/internal/model"
)

// ErrCreditAddonUnavailable is returned for extra credits on a subscription
// that can't have them, like one to a plan they aren't sold with.
var ErrCreditAddonUnavailable = errors.New("the subscription can't have extra credits")

// extraCredits are the credits the add-on of the subscription to plan adds
// each month.
func (m *SubscriptionManager) extraCredits(sub *model.Subscription, plan *model.Plan) int {
	addon := m.planManager.CreditAddon()
	if !addon.SoldWith(plan) {
		return 0
	}
	return sub.CreditAddonQuantity * addon.Credits
}

// CreditAddonCharge is what a change of extra credits costs right away: a
// charge, or a credit toward future payments for fewer. RecurringAmount is
// what the subscription costs each period after. Amounts are in the smallest
// unit of the customer's currency, like cents, which can differ from the
// prices in the config.
type CreditAddonCharge struct {
	Credit          bool
	Amount          string
	RecurringAmount string
	CurrencyCode    string
}

// PreviewCreditAddon is what SetCreditAddon would charge.
func (m *SubscriptionManager) PreviewCreditAddon(
	ctx context.Context,
	subscription *model.Subscription,
	quantity int,
) (*CreditAddonCharge, error) {
	items, err := m.creditAddonItems(ctx, subscription, quantity)
	if err != nil {
		return nil, err
	}

	var preview []paddle.PreviewSubscriptionUpdateItems
	for _, item := range items.catalog() {
		preview = append(preview, paddle.PreviewSubscriptionUpdateItems{SubscriptionUpdateItemFromCatalog: item})
	}

	res, err := m.paddle.PreviewSubscriptionUpdate(ctx, &paddle.PreviewSubscriptionUpdateRequest{
		SubscriptionID:       subscription.PaddleSubscriptionID.String,
		Items:                paddle.NewPatchField(preview),
		ProrationBillingMode: paddle.NewPatchField(paddle.ProrationBillingModeProratedImmediately),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to preview subscription update in Paddle: %w", err)
	}
	recurring := res.RecurringTransactionDetails.Totals
	charge := &CreditAddonCharge{
		Amount:          "0",
		RecurringAmount: recurring.GrandTotal,
		CurrencyCode:    string(recurring.CurrencyCode),
	}
	if summary := res.UpdateSummary; summary != nil {
		charge.Credit = summary.Result.Action == paddle.UpdateSummaryResultActionCredit
		charge.Amount = summary.Result.Amount
	}
	return charge, nil
}

// SetCreditAddon changes how many units of extra credits the subscription
// pays for, prorated and charged right away like a plan change, so they apply
// from now on. Fewer units are credited toward future payments.
//
// Unlike a plan change, this works on a subscription moved from Lemon Squeezy
// before its first payment on Paddle, see MovedPeriodError. The plan stays
// the same item, so Paddle only prorates the extra credits.
func (m *SubscriptionManager) SetCreditAddon(
	ctx context.Context,
	subscription *model.Subscription,
	quantity int,
	appID string,
) (*model.Subscription, error) {
	items, err := m.creditAddonItems(ctx, subscription, quantity)
	if err != nil {
		return nil, err
	}

	res, err := m.setPaddleItems(ctx, subscription.PaddleSubscriptionID.String, items, paddle.ProrationBillingModeProratedImmediately)
	if err != nil {
		return nil, fmt.Errorf("failed to update subscription in Paddle: %w", err)
	}

	sub, err := m.subscriptionFromPaddle(res, subscription.UserID)
	if err != nil {
		return nil, err
	}
	return m.Sync(ctx, sub, appID)
}

// creditAddonItems are the items of the subscription with quantity units of
// extra credits, at the interval of its plan.
func (m *SubscriptionManager) creditAddonItems(
	ctx context.Context,
	subscription *model.Subscription,
	quantity int,
) (paddleItems, error) {
	if subscription.Source != model.SubscriptionSourcePaddle {
		return paddleItems{}, fmt.Errorf("%w: it isn't billed by Paddle", ErrCreditAddonUnavailable)
	}

	addon := m.planManager.CreditAddon()
	if quantity < 0 || quantity > addon.MaxQuantity {
		return paddleItems{}, fmt.Errorf("%w: %d units is more than the %d allowed", ErrCreditAddonUnavailable, quantity, addon.MaxQuantity)
	}

	current, err := m.getPaddleSubscription(ctx, subscription.PaddleSubscriptionID.String)
	if err != nil {
		return paddleItems{}, err
	}

	// The plan as Paddle has it now, which the stored one can lag behind.
	item := paddlePlanItem(current, addon.PaddleProductID)
	if item == nil {
		return paddleItems{}, fmt.Errorf("paddle subscription %s has no plan item", current.ID)
	}
	plan, yearly := m.planByPaddlePrice(item.Price.ID)
	if !addon.SoldWith(plan) || addon.PriceID(yearly) == "" {
		return paddleItems{}, fmt.Errorf("%w: its plan doesn't have them", ErrCreditAddonUnavailable)
	}

	return paddleItems{
		planPriceID:   item.Price.ID,
		addonPriceID:  addon.PriceID(yearly),
		addonQuantity: quantity,
	}, nil
}
