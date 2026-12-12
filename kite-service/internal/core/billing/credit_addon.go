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

// extraCredits are the credits the add-on of the subscription adds each
// month. They count as long as it pays for them, also once the plan stops
// selling them, since a plan change drops the item.
func (m *SubscriptionManager) extraCredits(sub *model.Subscription) int {
	return sub.CreditAddonQuantity * m.planManager.CreditAddon().Credits
}

// CreditAddonCharge is what a change of extra credits costs right away.
// Action is "charge", "credit" toward future payments for fewer, or "none".
// RecurringAmount is what the subscription costs each period after. Amounts
// are in the smallest unit of the customer's currency, like cents, which can
// differ from the prices in the config.
type CreditAddonCharge struct {
	Action          string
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
		Action:          "none",
		Amount:          "0",
		RecurringAmount: recurring.GrandTotal,
		CurrencyCode:    string(recurring.CurrencyCode),
	}
	if summary := res.UpdateSummary; summary != nil && summary.Result.Amount != "0" {
		charge.Action = string(summary.Result.Action)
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

// creditAddonItems are the items of the Paddle subscription with quantity
// units of extra credits, at the interval of its plan. The caller checks the
// quantity is in the range sold.
func (m *SubscriptionManager) creditAddonItems(
	ctx context.Context,
	subscription *model.Subscription,
	quantity int,
) (paddleItems, error) {
	current, err := m.getPaddleSubscription(ctx, subscription.PaddleSubscriptionID.String)
	if err != nil {
		return paddleItems{}, err
	}

	// The plan as Paddle has it now, which the stored one can lag behind. By
	// product and billing cycle, so a price no longer in the config works too.
	item := paddlePlanItem(current, m.planManager.CreditAddon().PaddleProductID)
	if item == nil {
		return paddleItems{}, fmt.Errorf("paddle subscription %s has no plan item", current.ID)
	}
	plan := m.planManager.PlanByPaddleProductID(item.Price.ProductID)
	yearly := item.Price.BillingCycle != nil && item.Price.BillingCycle.Interval == paddle.IntervalYear
	addonPriceID := m.planManager.CreditAddon().PriceID(plan, yearly)
	if addonPriceID == "" {
		return paddleItems{}, ErrCreditAddonUnavailable
	}
	return paddleItems{planPriceID: item.Price.ID, addonPriceID: addonPriceID, addonQuantity: quantity}, nil
}
