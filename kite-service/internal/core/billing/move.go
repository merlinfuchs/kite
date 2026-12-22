package billing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"time"

	"github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
)

// MoveLead is how long before it renews a Lemon Squeezy subscription can
// still move to Paddle. Paddle doesn't move a billing date to less than 30
// minutes away, and the customer needs time to check out.
const MoveLead = time.Hour

// The custom data of a checkout that moves a Lemon Squeezy subscription, next
// to the user_id and app_id of every checkout.
const (
	// moveFromKey is the ID of the Lemon Squeezy subscription.
	moveFromKey = "moved_from_lemonsqueezy_id"
	// movedKey is set once the move is complete.
	movedKey = "moved"
	// moveChargedKey is set on the move of an overdue subscription, whose
	// checkout charged the plan's price, see MoveTarget.Overdue.
	moveChargedKey = "move_charged"
)

// ErrInvalidMove is returned for a move from Lemon Squeezy that can't be
// completed, like one of another user's subscription.
var ErrInvalidMove = errors.New("invalid move from Lemon Squeezy")

// MoveTransaction is the checkout that moves subscription to target, without
// the user and app. It's for $0 and only saves the payment details, see
// completeMove. The one of an overdue subscription charges the plan's price.
func MoveTransaction(subscription *model.Subscription, target *MoveTarget) *paddle.CreateTransactionRequest {
	req := &paddle.CreateTransactionRequest{
		CustomData: paddle.CustomData{moveFromKey: subscription.LemonsqueezySubscriptionID.String},
	}
	if target.Overdue {
		req.CustomData[moveChargedKey] = true
		req.Items = []paddle.CreateTransactionItems{
			*paddle.NewCreateTransactionItemsTransactionItemFromCatalog(&paddle.TransactionItemFromCatalog{
				PriceID:  target.Plan.PriceID(model.SubscriptionSourcePaddle, target.Yearly),
				Quantity: 1,
			}),
		}
		return req
	}

	req.Items = []paddle.CreateTransactionItems{
		*paddle.NewCreateTransactionItemsTransactionItemCreateWithPrice(&paddle.TransactionItemCreateWithPrice{
			Quantity: 1,
			Price: paddle.TransactionPriceCreateWithProductID{
				Description: "Moves a Lemon Squeezy subscription",
				// Shown in the checkout, which would otherwise only say it
				// costs $0.
				Name: paddle.PtrTo(fmt.Sprintf(
					"$0 today, then $%.2f a %s from %s",
					target.Amount(), target.Interval(), subscription.PaidUntil().Time.Format("January 2, 2006"),
				)),
				ProductID:    target.Plan.PaddleProductID,
				BillingCycle: &paddle.Duration{Interval: paddle.Interval(target.Interval()), Frequency: 1},
				UnitPrice:    paddle.Money{Amount: "0", CurrencyCode: paddle.CurrencyCodeUSD},
			},
		}),
	}
	return req
}

// MovePrice is the Paddle price a Lemon Squeezy subscription to plan moves to,
// the one of its plan and interval. It's empty for a variant the plan no
// longer has, from before a price change, because the price on Paddle would
// be different.
func MovePrice(plan *model.Plan, subscription *model.Subscription) (priceID string, yearly bool) {
	if plan == nil {
		return "", false
	}
	yearly = plan.Yearly(subscription)
	if subscription.PriceID() != plan.PriceID(model.SubscriptionSourceLemonSqueezy, yearly) {
		return "", false
	}
	return plan.PriceID(model.SubscriptionSourcePaddle, yearly), yearly
}

// MoveTarget is the plan and interval a Lemon Squeezy subscription moves to
// Paddle with.
type MoveTarget struct {
	Plan   *model.Plan
	Yearly bool
	// Overdue is whether the last payment on Lemon Squeezy failed. Its
	// checkout charges the plan's price, and it renews from then on, instead
	// of costing $0 until the next payment.
	Overdue bool
}

// Amount is what the subscription costs on Paddle each interval.
func (t *MoveTarget) Amount() float32 {
	if t.Yearly {
		return t.Plan.YearlyPrice
	}
	return t.Plan.Price
}

// Interval is "month" or "year".
func (t *MoveTarget) Interval() string {
	if t.Yearly {
		return "year"
	}
	return "month"
}

// Movable is what a Lemon Squeezy subscription to plan moves to Paddle with,
// nil if it can't move now. An active one can't for a while before it renews,
// so it doesn't renew on Lemon Squeezy while the customer checks out. One whose
// renewal failed moves overdue. None moves without a price on Paddle, see
// MovePrice.
func Movable(plan *model.Plan, subscription *model.Subscription, now time.Time) *MoveTarget {
	if subscription.Source != model.SubscriptionSourceLemonSqueezy {
		return nil
	}

	var overdue bool
	switch subscription.Status {
	case model.SubscriptionStatusActive:
		paidUntil := subscription.PaidUntil()
		if !paidUntil.Valid || paidUntil.Time.Before(now.Add(MoveLead)) {
			return nil
		}
	case model.SubscriptionStatusPastDue, model.SubscriptionStatusUnpaid:
		overdue = true
	default:
		return nil
	}

	priceID, yearly := MovePrice(plan, subscription)
	if priceID == "" {
		return nil
	}
	return &MoveTarget{Plan: plan, Yearly: yearly, Overdue: overdue}
}

// MovedPeriodError is returned for a plan change of a subscription moved from
// Lemon Squeezy before its first payment on Paddle. Paddle billed $0 for the
// period Lemon Squeezy was paid for, so it would credit nothing for the old
// plan and charge the new one in full.
type MovedPeriodError struct {
	// Until is when the paid period ends.
	Until time.Time
}

func (e *MovedPeriodError) Error() string {
	return fmt.Sprintf("subscription moved from Lemon Squeezy can't change plan until %s", e.Until.Format(time.RFC3339))
}

// movedPeriodEnd is the end of the period Lemon Squeezy was paid for, if sub
// moved from Lemon Squeezy and is still in it. That's its first period on
// Paddle.
func movedPeriodEnd(sub *paddle.Subscription) (time.Time, bool) {
	from, _ := sub.CustomData[moveFromKey].(string)
	if from == "" || moveCharged(sub) || sub.StartedAt == nil || sub.CurrentBillingPeriod == nil {
		return time.Time{}, false
	}

	startedAt, err1 := parsePaddleTime(*sub.StartedAt)
	periodStart, err2 := parsePaddleTime(sub.CurrentBillingPeriod.StartsAt)
	periodEnd, err3 := parsePaddleTime(sub.CurrentBillingPeriod.EndsAt)
	if err := errors.Join(err1, err2, err3); err != nil || !periodStart.Equal(startedAt) {
		return time.Time{}, false
	}
	return periodEnd, true
}

// moveCharged is whether the checkout of the move charged the plan's price.
func moveCharged(sub *paddle.Subscription) bool {
	charged, _ := sub.CustomData[moveChargedKey].(bool)
	return charged
}

func movePending(sub *paddle.Subscription) bool {
	from, _ := sub.CustomData[moveFromKey].(string)
	moved, _ := sub.CustomData[movedKey].(bool)
	return from != "" && !moved
}

// completeMove finishes moving a Lemon Squeezy subscription to the Paddle
// subscription its checkout created. The checkout was for $0, so the customer
// hasn't paid anything yet. This cancels the Lemon Squeezy subscription, which
// stays active until the end of its paid period, switches to the plan's price
// without billing it, and moves the first payment on Paddle to that date.
// Nothing changes on Paddle until Lemon Squeezy won't renew anymore. The
// checkout of an overdue subscription charged the plan's price, so its billing
// date stays.
//
// Paddle sends several webhooks of a subscription, also at once, and can send
// each more than once. Moves run one at a time, and each step is skipped once
// done. A move that can't complete cancels its $0 subscription, which would
// renew for nothing otherwise.
func (m *SubscriptionManager) completeMove(
	ctx context.Context,
	paddleID string,
	userID string,
	appID string,
) (*paddle.Subscription, error) {
	m.moveMu.Lock()
	defer m.moveMu.Unlock()

	// Another webhook can have completed the move while this one waited.
	sub, err := m.getPaddleSubscription(ctx, paddleID)
	if err != nil {
		return nil, err
	}
	if !movePending(sub) {
		return sub, nil
	}
	if sub.Status == paddle.SubscriptionStatusCanceled {
		return nil, fmt.Errorf("%w: paddle subscription %s is canceled", ErrInvalidMove, sub.ID)
	}
	if m.client == nil {
		return nil, errors.New("can't move a Lemon Squeezy subscription without its API key")
	}

	lemonSqueezyID, _ := sub.CustomData[moveFromKey].(string)
	stored, err := m.subscriptionStore.SubscriptionByLemonSqueezyID(ctx, lemonSqueezyID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, m.cancelMove(ctx, sub, "lemon squeezy subscription %s isn't stored", lemonSqueezyID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get the Lemon Squeezy subscription to move: %w", err)
	}
	if stored.UserID != userID {
		return nil, m.cancelMove(ctx, sub, "lemon squeezy subscription %s belongs to another user", lemonSqueezyID)
	}

	duplicate, err := m.moveDuplicate(ctx, sub, lemonSqueezyID)
	if err != nil {
		return nil, err
	}
	if duplicate {
		return nil, m.cancelMove(ctx, sub, "lemon squeezy subscription %s moves to another Paddle subscription", lemonSqueezyID)
	}

	res, _, err := m.client.Subscriptions.Get(ctx, lemonSqueezyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription from LemonSqueezy: %w", err)
	}
	lemonSqueezySub := SubscriptionFromLemonSqueezy(res.Data.ID, res.Data.Attributes, userID)

	// The plan is the one of the Lemon Squeezy subscription now, which can
	// have switched since the checkout opened.
	priceID, _ := MovePrice(m.planManager.PlanBySubscription(&lemonSqueezySub), &lemonSqueezySub)
	if priceID == "" {
		return nil, m.cancelMove(ctx, sub, "lemon squeezy subscription %s has no price on Paddle", lemonSqueezyID)
	}

	// Lemon Squeezy retries a failed payment, and one can have gone through
	// since the checkout of an overdue move charged the plan.
	if moveCharged(sub) && lemonSqueezySub.Status == model.SubscriptionStatusActive {
		slog.Warn(
			"Lemon Squeezy renewed an overdue subscription that moved and paid on Paddle, refund one of the payments",
			slog.String("lemonsqueezy_id", lemonSqueezyID),
			slog.String("paddle_id", sub.ID),
		)
	}

	if status := lemonSqueezySub.Status; status != model.SubscriptionStatusCancelled && status != model.SubscriptionStatusExpired {
		res, _, err = m.client.Subscriptions.Cancel(ctx, lemonSqueezyID)
		if err != nil {
			return nil, fmt.Errorf("failed to cancel moved subscription in LemonSqueezy: %w", err)
		}
		lemonSqueezySub = SubscriptionFromLemonSqueezy(res.Data.ID, res.Data.Attributes, userID)
	}
	if _, err := m.Sync(ctx, lemonSqueezySub, appID); err != nil {
		return nil, fmt.Errorf("failed to sync moved Lemon Squeezy subscription: %w", err)
	}

	if len(sub.Items) == 0 || sub.Items[0].Price.ID != priceID {
		sub, err = m.setPaddleItems(ctx, sub.ID, paddleItems{planPriceID: priceID}, paddle.ProrationBillingModeDoNotBill)
		if err != nil {
			return nil, fmt.Errorf("failed to switch moved subscription to its price in Paddle: %w", err)
		}
	}

	customData := maps.Clone(sub.CustomData)
	customData[movedKey] = true
	req := &paddle.UpdateSubscriptionRequest{
		SubscriptionID:       sub.ID,
		CustomData:           paddle.NewPatchField(customData),
		ProrationBillingMode: paddle.NewPatchField(paddle.ProrationBillingModeDoNotBill),
	}

	// The checkout of an overdue move charged the plan, so it keeps Paddle's
	// billing date.
	if !moveCharged(sub) {
		// The paid period on Lemon Squeezy can have ended by now, if the
		// webhook took that long to arrive.
		firstBilledAt := time.Now().UTC().Add(MoveLead)
		if paidUntil := lemonSqueezySub.PaidUntil(); paidUntil.Valid && paidUntil.Time.After(firstBilledAt) {
			firstBilledAt = paidUntil.Time
		}
		req.NextBilledAt = paddle.NewPatchField(firstBilledAt.Format(time.RFC3339))
	}

	sub, err = m.paddle.UpdateSubscription(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to move the billing date of moved subscription in Paddle: %w", err)
	}
	return sub, nil
}

// moveDuplicate is whether another Paddle subscription of the customer moves
// the same Lemon Squeezy subscription, like when they completed the checkout
// twice. The one Paddle created first wins, so the webhooks of both agree.
func (m *SubscriptionManager) moveDuplicate(ctx context.Context, sub *paddle.Subscription, lemonSqueezyID string) (bool, error) {
	others, err := m.paddle.ListSubscriptions(ctx, &paddle.ListSubscriptionsRequest{
		CustomerID: []string{sub.CustomerID},
		Status: []paddle.SubscriptionStatus{
			paddle.SubscriptionStatusActive,
			paddle.SubscriptionStatusTrialing,
			paddle.SubscriptionStatusPastDue,
			paddle.SubscriptionStatusPaused,
		},
	})
	if err != nil {
		return false, fmt.Errorf("failed to list subscriptions of the customer in Paddle: %w", err)
	}

	var duplicate bool
	err = others.Iter(ctx, func(other *paddle.Subscription) (bool, error) {
		from, _ := other.CustomData[moveFromKey].(string)
		// Paddle's IDs sort by when they were created.
		duplicate = other.ID < sub.ID && from == lemonSqueezyID
		return !duplicate, nil
	})
	if err != nil {
		return false, fmt.Errorf("failed to list subscriptions of the customer in Paddle: %w", err)
	}
	return duplicate, nil
}

// cancelMove cancels the $0 subscription of a move that can't complete and
// returns ErrInvalidMove with the reason.
func (m *SubscriptionManager) cancelMove(ctx context.Context, sub *paddle.Subscription, reason string, args ...any) error {
	err := fmt.Errorf("%w: %s", ErrInvalidMove, fmt.Sprintf(reason, args...))
	slog.Warn("Cancelling invalid move from Lemon Squeezy", slog.String("paddle_id", sub.ID), slog.String("error", err.Error()))

	if _, cancelErr := m.paddle.CancelSubscription(ctx, &paddle.CancelSubscriptionRequest{
		SubscriptionID: sub.ID,
		EffectiveFrom:  paddle.PtrTo(paddle.EffectiveFromImmediately),
	}); cancelErr != nil {
		return fmt.Errorf("failed to cancel subscription of invalid move in Paddle: %w", cancelErr)
	}
	return err
}
