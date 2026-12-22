package billing

import (
	"fmt"

	"github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	corebilling "github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/model"
)

// HandleSubscriptionMove opens a Paddle checkout that moves a Lemon Squeezy
// subscription to Paddle, before Lemon Squeezy shuts down. The checkout is for
// $0 and only saves the payment details. The webhook of the new subscription
// then puts it on the plan's price, billed from when the Lemon Squeezy
// subscription would renew, and cancels that one. See
// corebilling.SubscriptionManager.completeMove. The checkout of an overdue
// subscription charges the plan's price instead.
func (h *BillingHandler) HandleSubscriptionMove(c *handler.Context) (*wire.SubscriptionMoveResponse, error) {
	subscription, err := h.appSubscription(c.Context(), c.App.ID, c.Param("subscriptionID"))
	if err != nil {
		return nil, err
	}
	if subscription.UserID != c.Session.UserID {
		return nil, errUnmovable
	}

	successURL := fmt.Sprintf("%s/apps/%s/premium", h.config.AppPublicBaseURL, c.App.ID)
	return h.startMove(c, c.App.ID, subscription, successURL)
}

// HandleSubscriptionMoveLink opens the same checkout from a link in a DM to
// whoever pays for the subscription, without logging in. See
// corebilling.MoveLink.
func (h *BillingHandler) HandleSubscriptionMoveLink(c *handler.Context, req wire.SubscriptionMoveLinkRequest) (*wire.SubscriptionMoveResponse, error) {
	link, err := h.config.MoveLinks.Verify(req.Token, h.now())
	if err != nil {
		return nil, handler.ErrBadRequest("invalid_link", "This link has expired")
	}
	if _, _, _, ok, _ := h.moveLinkLimit.Take(c.Context(), link.SubscriptionID); !ok {
		return nil, handler.ErrRateLimit("This link opened too many checkouts, please try again in an hour")
	}

	// The subscription can have moved to another app since the link was
	// sent, and the Paddle one goes on the app in the link.
	subscription, err := h.appSubscription(c.Context(), link.AppID, link.SubscriptionID)
	if err != nil {
		return nil, err
	}

	successURL := fmt.Sprintf("%s/billing/move?moved=true", h.config.AppPublicBaseURL)
	res, err := h.startMove(c, link.AppID, subscription, successURL)
	if res != nil {
		// Anyone with the link can open it, so it doesn't fill in the
		// payer's email. They type it at checkout.
		res.CustomerEmail = ""
	}
	return res, err
}

var errUnmovable = handler.ErrBadRequest("unmovable_subscription", "This subscription can't be moved")

// startMove opens the checkout that moves the subscription of the app, for
// whoever pays for it.
func (h *BillingHandler) startMove(
	c *handler.Context,
	appID string,
	subscription *model.Subscription,
	successURL string,
) (*wire.SubscriptionMoveResponse, error) {
	target := h.moveTarget(subscription)
	if target == nil {
		return nil, errUnmovable
	}

	user, err := h.userStore.User(c.Context(), subscription.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	req := &paddle.CreateTransactionRequest{
		CustomData: corebilling.MoveCustomData(subscription, target),
	}
	if target.Overdue {
		req.Items = []paddle.CreateTransactionItems{
			*paddle.NewCreateTransactionItemsTransactionItemFromCatalog(&paddle.TransactionItemFromCatalog{
				PriceID:  target.PriceID,
				Quantity: 1,
			}),
		}
		return h.openPaddleTransaction(c, user, appID, req, successURL)
	}

	req.Items = []paddle.CreateTransactionItems{
		*paddle.NewCreateTransactionItemsTransactionItemCreateWithPrice(&paddle.TransactionItemCreateWithPrice{
			Quantity: 1,
			Price: paddle.TransactionPriceCreateWithProductID{
				Description: "Moves a Lemon Squeezy subscription",
				// Shown in the checkout, which would otherwise only say
				// it costs $0.
				Name: ptr(fmt.Sprintf(
					"$0 today, then $%.2f a %s from %s",
					target.Amount(), target.Interval(), subscription.PaidUntil().Time.Format("January 2, 2006"),
				)),
				ProductID:    target.Plan.PaddleProductID,
				BillingCycle: &paddle.Duration{Interval: paddle.Interval(target.Interval()), Frequency: 1},
				UnitPrice:    paddle.Money{Amount: "0", CurrencyCode: paddle.CurrencyCodeUSD},
			},
		}),
	}

	return h.openPaddleTransaction(c, user, appID, req, successURL)
}

// moveTarget is what a Lemon Squeezy subscription moves to Paddle with, nil
// if it can't move, see corebilling.Movable.
func (h *BillingHandler) moveTarget(subscription *model.Subscription) *corebilling.MoveTarget {
	if h.config.CheckoutProvider != model.SubscriptionSourcePaddle || h.paddle == nil {
		return nil
	}
	return corebilling.Movable(h.planManager.PlanBySubscription(subscription), subscription, h.now())
}
