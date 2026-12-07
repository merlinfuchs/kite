package model

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

type Entitlement struct {
	ID             string
	Type           string
	SubscriptionID null.String
	AppID          string
	PlanID         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	EndsAt         null.Time
	// ExtraCredits are added to the credits of the plan each month, from the
	// credit add-on of the subscription.
	ExtraCredits int
}

type EntitlementWithSubscription struct {
	Entitlement
	Subscription *Subscription
}
