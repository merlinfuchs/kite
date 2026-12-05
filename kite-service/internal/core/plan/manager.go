package plan

import (
	"context"
	"fmt"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/config"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
)

type PlanManagerConfig struct {
	DiscordBotToken      string
	DiscordGuildID       string
	DiscordCreatorRoleID string

	CreditAddon model.CreditAddon
}

type PlanManager struct {
	entitlementStore  store.EntitlementStore
	subscriptionStore store.SubscriptionStore
	userStore         store.UserStore
	bundleStore       store.BundleStore
	plans             []model.Plan

	config PlanManagerConfig
}

func NewPlanManager(
	entitlementStore store.EntitlementStore,
	subscriptionStore store.SubscriptionStore,
	userStore store.UserStore,
	bundleStore store.BundleStore,
	plans []model.Plan,
	config PlanManagerConfig,
) *PlanManager {
	return &PlanManager{
		entitlementStore:  entitlementStore,
		subscriptionStore: subscriptionStore,
		userStore:         userStore,
		bundleStore:       bundleStore,
		plans:             plans,
		config:            config,
	}
}

func (m *PlanManager) Plans() []model.Plan {
	return m.plans
}

// CreditAddon is the extra credits sold on top of plans.
func (m *PlanManager) CreditAddon() model.CreditAddon {
	return m.config.CreditAddon
}

// CreditAddonPlans are the plans the credit add-on is sold with.
func (m *PlanManager) CreditAddonPlans() []model.Plan {
	var plans []model.Plan
	for _, plan := range m.plans {
		if m.config.CreditAddon.SoldWith(&plan) {
			plans = append(plans, plan)
		}
	}
	return plans
}

// CreditAddonFromConfig converts the configured credit add-on into a model,
// shared like PlansFromConfig.
func CreditAddonFromConfig(configured config.BillingCreditAddonConfig) model.CreditAddon {
	return model.CreditAddon(configured)
}

// PlansFromConfig converts the configured plans into models. It is shared so
// that every entry point builds the same plan set from the same config.
func PlansFromConfig(configured []config.BillingPlanConfig) []model.Plan {
	plans := make([]model.Plan, len(configured))
	for i, p := range configured {
		plans[i] = model.Plan(p)
		// Set here so the API reports the interval that's actually enforced.
		if plans[i].FeatureMinScheduleIntervalSeconds <= 0 {
			plans[i].FeatureMinScheduleIntervalSeconds = int(model.DefaultMinScheduleInterval.Seconds())
		}
	}

	return plans
}

func (m *PlanManager) PlanByID(id string) *model.Plan {
	return m.planBy(func(p model.Plan) string { return p.ID }, id)
}

func (m *PlanManager) PlanByLemonSqueezyProductID(productID string) *model.Plan {
	return m.planBy(func(p model.Plan) string { return p.LemonSqueezyProductID }, productID)
}

func (m *PlanManager) PlanByPaddleProductID(productID string) *model.Plan {
	return m.planBy(func(p model.Plan) string { return p.PaddleProductID }, productID)
}

// PlanByPaddlePriceID finds the plan sold by the Paddle price and whether
// that's its yearly price, nil if no plan is.
func (m *PlanManager) PlanByPaddlePriceID(priceID string) (*model.Plan, bool) {
	if plan := m.planBy(func(p model.Plan) string { return p.PaddlePriceID }, priceID); plan != nil {
		return plan, false
	}
	return m.planBy(func(p model.Plan) string { return p.PaddleYearlyPriceID }, priceID), true
}

// PlanBySubscription finds the plan of the subscription's product, nil if
// the product isn't a plan.
func (m *PlanManager) PlanBySubscription(sub *model.Subscription) *model.Plan {
	switch sub.Source {
	case model.SubscriptionSourcePaddle:
		return m.PlanByPaddleProductID(sub.PaddleProductID.String)
	case model.SubscriptionSourceLemonSqueezy:
		return m.PlanByLemonSqueezyProductID(sub.LemonsqueezyProductID.String)
	}
	return nil
}

func (m *PlanManager) planBy(field func(model.Plan) string, value string) *model.Plan {
	// The free plan and plans without a yearly variant have empty IDs.
	if value == "" {
		return nil
	}

	for i, plan := range m.plans {
		if field(plan) == value {
			return &m.plans[i]
		}
	}
	return nil
}

// AppFeatures fails if the entitlements can't be loaded, instead of falling
// back to the default plan, which would treat paid apps as free ones.
func (m *PlanManager) AppFeatures(ctx context.Context, appID string) (model.Features, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	entitlements, err := m.entitlementStore.ActiveEntitlements(ctx, appID, time.Now().UTC())
	if err != nil {
		return model.Features{}, fmt.Errorf("failed to get active entitlements: %w", err)
	}

	return m.featuresFromEntitlements(entitlements), nil
}

// DefaultFeatures returns the features every app gets without any
// entitlement. Because Features.Merge takes the maximum of each limit, no
// app's resolved limits can be below this, so callers looking for apps that
// exceed a limit can rule out anything under it without a lookup. The minimum
// schedule interval is the exception, Merge takes the smallest one.
func (m *PlanManager) DefaultFeatures() model.Features {
	return m.featuresFromEntitlements(nil)
}

// AppFeaturesForApps resolves features for many apps in one round trip.
//
// Apps with no active entitlements still get the default plan's features, so
// the result has an entry for every requested app.
func (m *PlanManager) AppFeaturesForApps(ctx context.Context, appIDs []string) (map[string]model.Features, error) {
	entitlements, err := m.entitlementStore.ActiveEntitlementsForApps(ctx, appIDs, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("failed to get active entitlements: %w", err)
	}

	features := make(map[string]model.Features, len(appIDs))
	for _, appID := range appIDs {
		features[appID] = m.featuresFromEntitlements(entitlements[appID])
	}

	return features, nil
}

// featuresFromEntitlements merges the default plan with every plan the given
// entitlements grant, plus the extra credits they add.
func (m *PlanManager) featuresFromEntitlements(entitlements []*model.Entitlement) model.Features {
	var features model.Features
	for _, plan := range m.plans {
		if plan.Default {
			features = features.Merge(plan.Features())
			continue
		}

		for _, entitlement := range entitlements {
			if entitlement.PlanID == plan.ID {
				features = features.Merge(plan.Features())
				break
			}
		}
	}

	// Added after merging, which takes the largest of each limit and would
	// drop them next to a plan with more credits.
	for _, entitlement := range entitlements {
		features.UsageCreditsPerMonth += entitlement.ExtraCredits
	}

	return features
}
