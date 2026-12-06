package model

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

type Subscription struct {
	ID              string
	DisplayName     string
	Source          SubscriptionSource
	Status          string
	StatusFormatted string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	// RenewsAt is unset for subscriptions that will not renew, such as paused
	// or expired ones.
	RenewsAt                   null.Time
	TrialEndsAt                null.Time
	EndsAt                     null.Time
	UserID                     string
	LemonsqueezySubscriptionID null.String
	LemonsqueezyCustomerID     null.String
	LemonsqueezyOrderID        null.String
	LemonsqueezyProductID      null.String
	LemonsqueezyVariantID      null.String
	PaddleSubscriptionID       null.String
	PaddleCustomerID           null.String
	PaddleProductID            null.String
	PaddlePriceID              null.String
	// CreditAddonQuantity is how many units of the credit add-on the
	// subscription pays for, next to its plan.
	CreditAddonQuantity int
	// CreditPackCredits is set from Paddle metadata while syncing a standalone
	// monthly credit subscription. It is not stored on regular subscriptions.
	CreditPackCredits int
}

// ProviderID is the ID of the subscription at its provider, empty if it isn't
// from one.
func (s *Subscription) ProviderID() string {
	switch s.Source {
	case SubscriptionSourceLemonSqueezy:
		return s.LemonsqueezySubscriptionID.String
	case SubscriptionSourcePaddle:
		return s.PaddleSubscriptionID.String
	}
	return ""
}

// PriceID is what the subscription pays for at its provider, a Lemon Squeezy
// variant or a Paddle price.
func (s *Subscription) PriceID() string {
	switch s.Source {
	case SubscriptionSourceLemonSqueezy:
		return s.LemonsqueezyVariantID.String
	case SubscriptionSourcePaddle:
		return s.PaddlePriceID.String
	}
	return ""
}

// The statuses a LemonSqueezy subscription can have. Paddle subscriptions are
// stored with these too, see billing.SubscriptionFromPaddle.
const (
	SubscriptionStatusOnTrial   = "on_trial"
	SubscriptionStatusActive    = "active"
	SubscriptionStatusPastDue   = "past_due"
	SubscriptionStatusUnpaid    = "unpaid"
	SubscriptionStatusCancelled = "cancelled"
	SubscriptionStatusExpired   = "expired"
	SubscriptionStatusPaused    = "paused"
)

// IsActive reports whether the subscription still grants access, or will once a
// failed payment is recovered. The remaining statuses leave the app without an
// entitlement, so the plan has to be purchasable again and cannot be switched.
func (s *Subscription) IsActive() bool {
	switch s.Status {
	case SubscriptionStatusOnTrial, SubscriptionStatusActive, SubscriptionStatusPastDue:
		return true
	default:
		return false
	}
}

// PaidUntil is the end of the period the subscription has been paid for. That's
// when it renews, or when it ends if that comes first, like for a cancelled
// subscription serving out its remaining period. It's unset when neither date
// is, like for a paused subscription.
func (s *Subscription) PaidUntil() null.Time {
	return PaidUntil(s.RenewsAt, s.EndsAt)
}

// PaidUntil is Subscription.PaidUntil for the dates on their own.
func PaidUntil(renewsAt null.Time, endsAt null.Time) null.Time {
	if endsAt.Valid && (!renewsAt.Valid || endsAt.Time.Before(renewsAt.Time)) {
		return endsAt
	}
	return renewsAt
}

type SubscriptionSource string

const (
	SubscriptionSourceLemonSqueezy SubscriptionSource = "lemonsqueezy"
	SubscriptionSourcePaddle       SubscriptionSource = "paddle"
)

func (s SubscriptionSource) String() string {
	return string(s)
}
