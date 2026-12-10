package store

import (
	"context"

	"github.com/kitecloud/kite/kite-service/internal/model"
)

type StorageStatsStore interface {
	AppStorageUsageStats(ctx context.Context, appID string) (*model.AppStorageUsageStats, error)
}
