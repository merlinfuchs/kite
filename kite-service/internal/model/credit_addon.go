package model

import "slices"

// CreditAddon is extra credits sold on top of a plan, as a second item of its
// Paddle subscription. Each unit adds Credits every month.
type CreditAddon struct {
	Credits     int
	Price       float32
	YearlyPrice float32
	PlanIDs     []string
	MaxQuantity int

	PaddleProductID     string
	PaddlePriceID       string
	PaddleYearlyPriceID string
}

// CreditPack is a monthly subscription for extra credits.
type CreditPack struct {
	Credits         int
	Price           float32
	MaxQuantity     int
	PaddleProductID string
	PaddlePriceID   string
}

// SoldWith is whether subscriptions to the plan can have the add-on.
func (a CreditAddon) SoldWith(plan *Plan) bool {
	return plan != nil && a.PaddlePriceID != "" && slices.Contains(a.PlanIDs, plan.ID)
}

// PriceID is the Paddle price of the add-on for a subscription to the plan,
// paid monthly or yearly, empty if it isn't sold that way.
func (a CreditAddon) PriceID(plan *Plan, yearly bool) string {
	if !a.SoldWith(plan) {
		return ""
	}
	if yearly {
		return a.PaddleYearlyPriceID
	}
	return a.PaddlePriceID
}
