package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"gopkg.in/guregu/null.v4"
)

// SyncCreditPack syncs a standalone monthly credit subscription and its
// entitlement, without granting a paid plan.
func (m *SubscriptionManager) SyncCreditPack(
	ctx context.Context,
	sub model.Subscription,
	appID string,
	credits int,
) (*model.Subscription, error) {
	if sub.Source != model.SubscriptionSourcePaddle || !sub.PaddleSubscriptionID.Valid ||
		sub.UserID == "" || credits <= 0 || credits > int(^uint32(0)>>1) {
		return nil, fmt.Errorf("invalid monthly credit subscription")
	}

	sub.ID = util.UniqueID()
	stored, err := m.upsert(ctx, sub)
	if errors.Is(err, store.ErrOutdated) {
		stored, err = m.stored(ctx, sub)
		if err != nil {
			return nil, fmt.Errorf("failed to get newer credit subscription: %w", err)
		}
		return stored, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to upsert credit subscription: %w", err)
	}

	entitlement := model.Entitlement{
		ID:             util.UniqueID(),
		Type:           "subscription",
		SubscriptionID: null.StringFrom(stored.ID),
		AppID:          appID,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
		EndsAt:         entitlementEndsAt(stored.RenewsAt, stored.EndsAt),
		ExtraCredits:   credits,
	}
	if appID != "" {
		if _, err := m.entitlementStore.UpsertSubscriptionEntitlement(ctx, entitlement); err != nil {
			return nil, fmt.Errorf("failed to upsert credit subscription entitlement: %w", err)
		}
	} else if err := m.entitlementStore.UpdateSubscriptionEntitlement(ctx, entitlement); err != nil {
		return nil, fmt.Errorf("failed to update credit subscription entitlement: %w", err)
	}

	return stored, nil
}
