package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kitecloud/kite/kite-service/internal/db/postgres/pgmodel"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"gopkg.in/guregu/null.v4"
)

func (c *Client) Entitlements(ctx context.Context, appID string) ([]*model.Entitlement, error) {
	rows, err := c.Q.GetEntitlements(ctx, appID)
	if err != nil {
		return nil, err
	}

	entitlements := make([]*model.Entitlement, 0, len(rows))
	for _, row := range rows {
		entitlements = append(entitlements, rowToEntitlement(row))
	}

	return entitlements, nil
}

func (c *Client) SubscriptionAppIDs(ctx context.Context, subscriptionID string) ([]string, error) {
	return c.Q.GetSubscriptionAppIDs(ctx, pgtype.Text{String: subscriptionID, Valid: true})
}

func (c *Client) ActiveEntitlementsForApps(ctx context.Context, appIDs []string, now time.Time) (map[string][]*model.Entitlement, error) {
	rows, err := c.Q.GetActiveEntitlementsForApps(ctx, pgmodel.GetActiveEntitlementsForAppsParams{
		AppIds: appIDs,
		EndsAt: pgtype.Timestamp{Time: now, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	// Sized to rows, not appIDs: only apps that actually hold an
	// entitlement get an entry, which is a small fraction of those asked about.
	entitlements := make(map[string][]*model.Entitlement, len(rows))
	for _, row := range rows {
		entitlements[row.AppID] = append(entitlements[row.AppID], rowToEntitlement(row))
	}

	return entitlements, nil
}

func (c *Client) ActiveEntitlements(ctx context.Context, appID string, now time.Time) ([]*model.Entitlement, error) {
	rows, err := c.Q.GetActiveEntitlements(ctx, pgmodel.GetActiveEntitlementsParams{
		AppID:  appID,
		EndsAt: pgtype.Timestamp{Time: now, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	entitlements := make([]*model.Entitlement, 0, len(rows))
	for _, row := range rows {
		entitlements = append(entitlements, rowToEntitlement(row))
	}

	return entitlements, nil
}

func (c *Client) UpsertSubscriptionEntitlement(ctx context.Context, entitlement model.Entitlement) (*model.Entitlement, error) {
	row, err := c.Q.UpsertSubscriptionEntitlement(ctx, pgmodel.UpsertSubscriptionEntitlementParams{
		ID:             entitlement.ID,
		Type:           entitlement.Type,
		SubscriptionID: pgtype.Text{String: entitlement.SubscriptionID.String, Valid: entitlement.SubscriptionID.Valid},
		AppID:          entitlement.AppID,
		PlanID:         entitlement.PlanID,
		CreatedAt:      pgtype.Timestamp{Time: entitlement.CreatedAt, Valid: true},
		UpdatedAt:      pgtype.Timestamp{Time: entitlement.UpdatedAt, Valid: true},
		EndsAt:         pgtype.Timestamp{Time: entitlement.EndsAt.Time, Valid: entitlement.EndsAt.Valid},
		ExtraCredits:   int32(entitlement.ExtraCredits),
	})
	if err != nil {
		return nil, err
	}

	return rowToEntitlement(row), nil
}

func (c *Client) UpdateSubscriptionEntitlement(ctx context.Context, entitlement model.Entitlement) error {
	return c.Q.UpdateSubscriptionEntitlement(ctx, pgmodel.UpdateSubscriptionEntitlementParams{
		SubscriptionID: pgtype.Text{String: entitlement.SubscriptionID.String, Valid: entitlement.SubscriptionID.Valid},
		PlanID:         entitlement.PlanID,
		UpdatedAt:      pgtype.Timestamp{Time: entitlement.UpdatedAt, Valid: true},
		EndsAt:         pgtype.Timestamp{Time: entitlement.EndsAt.Time, Valid: entitlement.EndsAt.Valid},
		ExtraCredits:   int32(entitlement.ExtraCredits),
	})
}

func rowToEntitlement(row pgmodel.Entitlement) *model.Entitlement {
	return &model.Entitlement{
		ID:             row.ID,
		Type:           row.Type,
		SubscriptionID: null.NewString(row.SubscriptionID.String, row.SubscriptionID.Valid),
		AppID:          row.AppID,
		PlanID:         row.PlanID,
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,
		EndsAt:         null.NewTime(row.EndsAt.Time, row.EndsAt.Valid),
		ExtraCredits:   int(row.ExtraCredits),
	}
}
