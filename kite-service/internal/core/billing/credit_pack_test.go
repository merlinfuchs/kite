package billing

import (
	"context"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

type creditPackEntitlementStore struct {
	store.EntitlementStore
	upserted *model.Entitlement
	updated  *model.Entitlement
}

func (s *creditPackEntitlementStore) UpsertSubscriptionEntitlement(
	_ context.Context,
	entitlement model.Entitlement,
) (*model.Entitlement, error) {
	s.upserted = &entitlement
	return &entitlement, nil
}

func (s *creditPackEntitlementStore) UpdateSubscriptionEntitlement(
	_ context.Context,
	entitlement model.Entitlement,
) error {
	s.updated = &entitlement
	return nil
}

type creditPackSubscriptionStore struct {
	store.SubscriptionStore
	subscription *model.Subscription
}

func (s *creditPackSubscriptionStore) UpsertPaddleSubscription(
	_ context.Context,
	sub model.Subscription,
) (*model.Subscription, error) {
	s.subscription = &sub
	return &sub, nil
}

func TestSyncCreditPackUsesSubscriptionBillingPeriod(t *testing.T) {
	entitlements := &creditPackEntitlementStore{}
	subscriptions := &creditPackSubscriptionStore{}
	manager := NewSubscriptionManager(subscriptions, entitlements, nil, nil, nil)
	renewsAt := time.Date(2027, 1, 6, 20, 30, 0, 0, time.UTC)

	sub, err := manager.SyncCreditPack(context.Background(), model.Subscription{
		UserID:               "user_123",
		Source:               model.SubscriptionSourcePaddle,
		PaddleSubscriptionID: null.StringFrom("sub_123"),
		RenewsAt:             null.TimeFrom(renewsAt),
	}, "app_123", 200_000)

	require.NoError(t, err)
	require.NotNil(t, sub)
	require.NotNil(t, entitlements.upserted)
	require.Equal(t, "app_123", entitlements.upserted.AppID)
	require.Equal(t, "", entitlements.upserted.PlanID)
	require.Equal(t, 200_000, entitlements.upserted.ExtraCredits)
	require.Equal(t, null.TimeFrom(renewsAt), entitlements.upserted.EndsAt)
	require.Equal(t, null.StringFrom(sub.ID), entitlements.upserted.SubscriptionID)
}

func TestSyncCreditPackRejectsInvalidSubscription(t *testing.T) {
	manager := NewSubscriptionManager(
		&creditPackSubscriptionStore{},
		&creditPackEntitlementStore{},
		nil,
		nil,
		nil,
	)

	_, err := manager.SyncCreditPack(context.Background(), model.Subscription{}, "app_123", 100_000)
	require.Error(t, err)
}
