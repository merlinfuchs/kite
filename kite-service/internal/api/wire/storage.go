package wire

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

// StorageReference is a command, event listener, or message template that uses
// a storage item.
type StorageReference struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	SubType string `json:"sub_type,omitempty"`
}

// StorageCategorySummary is the count, plan limit, and total bytes of one item
// type on the Storage page.
type StorageCategorySummary struct {
	Type       string `json:"type"`
	Count      int    `json:"count"`
	MaxCount   int    `json:"max_count"`
	TotalBytes int64  `json:"total_bytes"`
}

// StorageItem is one asset, command, event listener, message template, or
// stored variable in the app's storage inventory.
type StorageItem struct {
	ID          string             `json:"id"`
	Type        string             `json:"type"`
	Name        string             `json:"name"`
	Description null.String        `json:"description"`
	SizeBytes   int64              `json:"size_bytes"`
	ContentType null.String        `json:"content_type"`
	URL         null.String        `json:"url"`
	AssetKind   null.String        `json:"asset_kind"`
	SubType     null.String        `json:"sub_type"`
	ItemCount   int64              `json:"item_count"`
	Enabled     null.Bool          `json:"enabled"`
	SharedHash  bool               `json:"shared_hash"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	LastUsedAt  null.Time          `json:"last_used_at"`
	UsedBy      []StorageReference `json:"used_by"`
	// Status is one of "unused", "disabled", "inactive", or "active".
	Status string `json:"status"`
}

type StorageOverviewGetResponse struct {
	UsedBytes         int64                    `json:"used_bytes"`
	AssetBytes        int64                    `json:"asset_bytes"`
	DataBytes         int64                    `json:"data_bytes"`
	MaxStorageBytes   int64                    `json:"max_storage_bytes"`
	MaxAssetSizeBytes int64                    `json:"max_asset_size_bytes"`
	InactiveAfterDays int                      `json:"inactive_after_days"`
	UnusedCount       int                      `json:"unused_count"`
	InactiveCount     int                      `json:"inactive_count"`
	UnusedAssetCount  int                      `json:"unused_asset_count"`
	UnusedAssetBytes  int64                    `json:"unused_asset_bytes"`
	Categories        []StorageCategorySummary `json:"categories"`
	Items             []StorageItem            `json:"items"`
}

type StorageCleanupUnusedAssetsResponse struct {
	DeletedCount int   `json:"deleted_count"`
	FreedBytes   int64 `json:"freed_bytes"`
}
