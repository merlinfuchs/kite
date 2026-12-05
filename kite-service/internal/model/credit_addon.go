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

// SoldWith is whether subscriptions to the plan can have the add-on.
func (a CreditAddon) SoldWith(plan *Plan) bool {
	return plan != nil && a.PaddlePriceID != "" && a.Credits > 0 && slices.Contains(a.PlanIDs, plan.ID)
}

// PriceID is the Paddle price of the add-on for a subscription paid monthly
// or yearly, empty if it isn't sold that way.
func (a CreditAddon) PriceID(yearly bool) string {
	if yearly {
		return a.PaddleYearlyPriceID
	}
	return a.PaddlePriceID
}
