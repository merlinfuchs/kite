package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"gopkg.in/guregu/null.v4"
)

func (c *Client) AppStorageUsageStats(ctx context.Context, appID string) (*model.AppStorageUsageStats, error) {
	stats := &model.AppStorageUsageStats{
		CommandLastRunAt:       make(map[string]time.Time),
		EventListenerLastRunAt: make(map[string]time.Time),
		MessageStats:           make(map[string]model.MessageStorageStat),
		VariableStats:          make(map[string]model.VariableStorageStat),
	}

	runRows, err := c.Q.GetEntityLastRunsByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get entity last runs: %w", err)
	}
	msgLastRunAt := make(map[string]time.Time)
	for _, row := range runRows {
		if !row.LastUsedAt.Valid {
			continue
		}
		usedAt := row.LastUsedAt.Time.UTC()
		setLatestTime(stats.CommandLastRunAt, row.CommandID, usedAt)
		setLatestTime(stats.EventListenerLastRunAt, row.EventListenerID, usedAt)
		setLatestTime(msgLastRunAt, row.MessageID, usedAt)
	}

	msgRows, err := c.Q.GetMessageStorageStatsByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get message storage stats: %w", err)
	}
	for _, row := range msgRows {
		lastUsed := null.Time{}
		if row.LastInstanceUsedAt.Valid {
			lastUsed = null.TimeFrom(row.LastInstanceUsedAt.Time.UTC())
		}
		if flowTime, ok := msgLastRunAt[row.ID]; ok {
			if !lastUsed.Valid || flowTime.After(lastUsed.Time) {
				lastUsed = null.TimeFrom(flowTime)
			}
		}

		stats.MessageStats[row.ID] = model.MessageStorageStat{
			InstanceCount:  row.InstanceCount,
			InstancesBytes: row.InstancesBytes,
			LastUsedAt:     lastUsed,
		}
	}

	varRows, err := c.Q.GetVariableStorageStatsByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get variable storage stats: %w", err)
	}
	for _, row := range varRows {
		lastUpdated := null.Time{}
		if row.LastUpdatedAt.Valid {
			lastUpdated = null.TimeFrom(row.LastUpdatedAt.Time.UTC())
		}

		stats.VariableStats[row.ID] = model.VariableStorageStat{
			ValueCount:    row.ValueCount,
			ValuesBytes:   row.ValuesBytes,
			LastUpdatedAt: lastUpdated,
		}
	}

	return stats, nil
}

func setLatestTime(dst map[string]time.Time, id string, ts time.Time) {
	if id == "" {
		return
	}
	if prev, ok := dst[id]; !ok || ts.After(prev) {
		dst[id] = ts
	}
}
