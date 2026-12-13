package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kitecloud/kite/kite-service/internal/db/postgres/pgmodel"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"gopkg.in/guregu/null.v4"
)

func (c *Client) Subscriptions(ctx context.Context, userID string) ([]*model.Subscription, error) {
	rows, err := c.Q.GetSubscriptions(ctx, userID)
	if err != nil {
		return nil, err
	}

	subs := make([]*model.Subscription, 0, len(rows))
	for _, row := range rows {
		subs = append(subs, rowToSubscription(row))
	}

	return subs, nil
}

func (c *Client) SubscriptionsByAppID(ctx context.Context, appID string) ([]*model.Subscription, error) {
	rows, err := c.Q.GetSubscriptionsByAppID(ctx, appID)
	if err != nil {
		return nil, err
	}

	subs := make([]*model.Subscription, 0, len(rows))
	for _, row := range rows {
		subs = append(subs, rowToSubscription(row))
	}

	return subs, nil
}

func (c *Client) SubscriptionsByUserIDs(ctx context.Context, userIDs []string) ([]*model.Subscription, error) {
	rows, err := c.Q.GetSubscriptionsByUserIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	subs := make([]*model.Subscription, len(rows))
	for i, row := range rows {
		subs[i] = rowToSubscription(row)
	}
	return subs, nil
}

func (c *Client) AllSubscriptions(ctx context.Context) ([]*model.Subscription, error) {
	rows, err := c.Q.GetAllSubscriptions(ctx)
	if err != nil {
		return nil, err
	}

	subs := make([]*model.Subscription, 0, len(rows))
	for _, row := range rows {
		subs = append(subs, rowToSubscription(row))
	}

	return subs, nil
}

func (c *Client) Subscription(ctx context.Context, subscriptionID string) (*model.Subscription, error) {
	row, err := c.Q.GetSubscription(ctx, subscriptionID)
	if err != nil {
		return nil, err
	}

	return rowToSubscription(row), nil
}

func (c *Client) SubscriptionByLemonSqueezyID(ctx context.Context, lemonSqueezyID string) (*model.Subscription, error) {
	row, err := c.Q.GetSubscriptionByLemonSqueezyID(ctx, pgtype.Text{String: lemonSqueezyID, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}

	return rowToSubscription(row), nil
}

func (c *Client) UpsertLemonSqueezySubscription(ctx context.Context, sub model.Subscription) (*model.Subscription, error) {
	row, err := c.Q.UpsertLemonSqueezySubscription(ctx, pgmodel.UpsertLemonSqueezySubscriptionParams{
		ID:                         sub.ID,
		DisplayName:                sub.DisplayName,
		Source:                     string(sub.Source),
		Status:                     sub.Status,
		StatusFormatted:            sub.StatusFormatted,
		RenewsAt:                   pgtype.Timestamp{Time: sub.RenewsAt.Time, Valid: sub.RenewsAt.Valid},
		TrialEndsAt:                pgtype.Timestamp{Time: sub.TrialEndsAt.Time, Valid: sub.TrialEndsAt.Valid},
		EndsAt:                     pgtype.Timestamp{Time: sub.EndsAt.Time, Valid: sub.EndsAt.Valid},
		CreatedAt:                  pgtype.Timestamp{Time: sub.CreatedAt, Valid: true},
		UpdatedAt:                  pgtype.Timestamp{Time: sub.UpdatedAt, Valid: true},
		UserID:                     sub.UserID,
		LemonsqueezySubscriptionID: pgtype.Text{String: sub.LemonsqueezySubscriptionID.String, Valid: sub.LemonsqueezySubscriptionID.Valid},
		LemonsqueezyCustomerID:     pgtype.Text{String: sub.LemonsqueezyCustomerID.String, Valid: sub.LemonsqueezyCustomerID.Valid},
		LemonsqueezyOrderID:        pgtype.Text{String: sub.LemonsqueezyOrderID.String, Valid: sub.LemonsqueezyOrderID.Valid},
		LemonsqueezyProductID:      pgtype.Text{String: sub.LemonsqueezyProductID.String, Valid: sub.LemonsqueezyProductID.Valid},
		LemonsqueezyVariantID:      pgtype.Text{String: sub.LemonsqueezyVariantID.String, Valid: sub.LemonsqueezyVariantID.Valid},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrOutdated
		}
		return nil, err
	}

	return rowToSubscription(row), nil
}

func (c *Client) SubscriptionByPaddleID(ctx context.Context, paddleID string) (*model.Subscription, error) {
	row, err := c.Q.GetSubscriptionByPaddleID(ctx, pgtype.Text{String: paddleID, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}

	return rowToSubscription(row), nil
}

func (c *Client) UpsertPaddleSubscription(ctx context.Context, sub model.Subscription) (*model.Subscription, error) {
	row, err := c.Q.UpsertPaddleSubscription(ctx, pgmodel.UpsertPaddleSubscriptionParams{
		ID:                   sub.ID,
		DisplayName:          sub.DisplayName,
		Source:               string(sub.Source),
		Status:               sub.Status,
		StatusFormatted:      sub.StatusFormatted,
		RenewsAt:             pgtype.Timestamp{Time: sub.RenewsAt.Time, Valid: sub.RenewsAt.Valid},
		TrialEndsAt:          pgtype.Timestamp{Time: sub.TrialEndsAt.Time, Valid: sub.TrialEndsAt.Valid},
		EndsAt:               pgtype.Timestamp{Time: sub.EndsAt.Time, Valid: sub.EndsAt.Valid},
		CreatedAt:            pgtype.Timestamp{Time: sub.CreatedAt, Valid: true},
		UpdatedAt:            pgtype.Timestamp{Time: sub.UpdatedAt, Valid: true},
		UserID:               sub.UserID,
		PaddleSubscriptionID: pgtype.Text{String: sub.PaddleSubscriptionID.String, Valid: sub.PaddleSubscriptionID.Valid},
		PaddleCustomerID:     pgtype.Text{String: sub.PaddleCustomerID.String, Valid: sub.PaddleCustomerID.Valid},
		PaddleProductID:      pgtype.Text{String: sub.PaddleProductID.String, Valid: sub.PaddleProductID.Valid},
		PaddlePriceID:        pgtype.Text{String: sub.PaddlePriceID.String, Valid: sub.PaddlePriceID.Valid},
		CreditAddonQuantity:  int32(sub.CreditAddonQuantity),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrOutdated
		}
		return nil, err
	}

	return rowToSubscription(row), nil
}

func rowToSubscription(row pgmodel.Subscription) *model.Subscription {
	if row.ID == "" {
		return nil
	}

	return &model.Subscription{
		ID:                         row.ID,
		DisplayName:                row.DisplayName,
		Source:                     model.SubscriptionSource(row.Source),
		Status:                     row.Status,
		StatusFormatted:            row.StatusFormatted,
		RenewsAt:                   null.NewTime(row.RenewsAt.Time, row.RenewsAt.Valid),
		TrialEndsAt:                null.NewTime(row.TrialEndsAt.Time, row.TrialEndsAt.Valid),
		EndsAt:                     null.NewTime(row.EndsAt.Time, row.EndsAt.Valid),
		CreatedAt:                  row.CreatedAt.Time,
		UpdatedAt:                  row.UpdatedAt.Time,
		UserID:                     row.UserID,
		LemonsqueezySubscriptionID: null.NewString(row.LemonsqueezySubscriptionID.String, row.LemonsqueezySubscriptionID.Valid),
		LemonsqueezyCustomerID:     null.NewString(row.LemonsqueezyCustomerID.String, row.LemonsqueezyCustomerID.Valid),
		LemonsqueezyOrderID:        null.NewString(row.LemonsqueezyOrderID.String, row.LemonsqueezyOrderID.Valid),
		LemonsqueezyProductID:      null.NewString(row.LemonsqueezyProductID.String, row.LemonsqueezyProductID.Valid),
		LemonsqueezyVariantID:      null.NewString(row.LemonsqueezyVariantID.String, row.LemonsqueezyVariantID.Valid),
		PaddleSubscriptionID:       null.NewString(row.PaddleSubscriptionID.String, row.PaddleSubscriptionID.Valid),
		PaddleCustomerID:           null.NewString(row.PaddleCustomerID.String, row.PaddleCustomerID.Valid),
		PaddleProductID:            null.NewString(row.PaddleProductID.String, row.PaddleProductID.Valid),
		PaddlePriceID:              null.NewString(row.PaddlePriceID.String, row.PaddlePriceID.Valid),
		CreditAddonQuantity:        int(row.CreditAddonQuantity),
	}
}
