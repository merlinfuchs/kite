package storage

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/message"
	"gopkg.in/guregu/null.v4"
)

type fakeAssetStore struct {
	store.AssetStore
	assets []*model.Asset
}

func (f *fakeAssetStore) AssetsByApp(ctx context.Context, appID string) ([]*model.Asset, error) {
	out := make([]*model.Asset, len(f.assets))
	copy(out, f.assets)
	return out, nil
}

func (f *fakeAssetStore) AssetStorageByApp(ctx context.Context, appID string) (int64, error) {
	seen := make(map[string]bool)
	var total int64
	for _, a := range f.assets {
		if seen[a.ContentHash] {
			continue
		}
		seen[a.ContentHash] = true
		total += int64(a.ContentSize)
	}
	return total, nil
}

func (f *fakeAssetStore) DeleteAssetByApp(ctx context.Context, appID string, id string) error {
	for i, a := range f.assets {
		if a.ID == id && a.AppID == appID {
			f.assets = append(f.assets[:i], f.assets[i+1:]...)
			return nil
		}
	}
	return store.ErrNotFound
}

type fakeCommandStore struct {
	store.CommandStore
	commands []*model.Command
}

func (f *fakeCommandStore) CommandsByApp(ctx context.Context, appID string) ([]*model.Command, error) {
	return f.commands, nil
}

type fakeEventListenerStore struct {
	store.EventListenerStore
	listeners []*model.EventListener
}

func (f *fakeEventListenerStore) EventListenersByApp(ctx context.Context, appID string) ([]*model.EventListener, error) {
	return f.listeners, nil
}

type fakeMessageStore struct {
	store.MessageStore
	messages []*model.Message
}

func (f *fakeMessageStore) MessagesByApp(ctx context.Context, appID string) ([]*model.Message, error) {
	return f.messages, nil
}

type fakeVariableStore struct {
	store.VariableStore
	variables []*model.Variable
}

func (f *fakeVariableStore) VariablesByAppWithoutTotals(ctx context.Context, appID string) ([]*model.Variable, error) {
	return f.variables, nil
}

type fakeStorageStatsStore struct {
	stats *model.AppStorageUsageStats
}

func (f *fakeStorageStatsStore) AppStorageUsageStats(ctx context.Context, appID string) (*model.AppStorageUsageStats, error) {
	return f.stats, nil
}

func newTestFixture(t *testing.T, now time.Time) (*StorageHandler, *fakeAssetStore) {
	t.Helper()

	d2 := now.Add(-2 * 24 * time.Hour)
	d5 := now.Add(-5 * 24 * time.Hour)
	d40 := now.Add(-40 * 24 * time.Hour)
	d45 := now.Add(-45 * 24 * time.Hour)
	d60 := now.Add(-60 * 24 * time.Hour)

	assets := &fakeAssetStore{
		assets: []*model.Asset{
			{ID: "asset_att", AppID: "app1", Name: "banner.png", ContentType: "image/png", ContentHash: "h1", ContentSize: 100, CreatedAt: d45, UpdatedAt: d45},
			{ID: "asset_embed", AppID: "app1", Name: "embed.webp", ContentType: "image/webp", ContentHash: "h2", ContentSize: 200, CreatedAt: d60, UpdatedAt: d60},
			{ID: "asset_sound", AppID: "app1", Name: "ping.ogg", ContentType: "audio/ogg", ContentHash: "h3", ContentSize: 300, CreatedAt: d5, UpdatedAt: d5},
			{ID: "asset_orphan_shared", AppID: "app1", Name: "dup-banner.png", ContentType: "image/png", ContentHash: "h1", ContentSize: 100, CreatedAt: d5, UpdatedAt: d5},
			{ID: "asset_orphan_unique", AppID: "app1", Name: "old-unused.png", ContentType: "image/png", ContentHash: "h4", ContentSize: 500, CreatedAt: d45, UpdatedAt: d45},
		},
	}

	commands := &fakeCommandStore{
		commands: []*model.Command{
			{
				ID: "cmd_new", AppID: "app1", Name: "welcome", Enabled: true, CreatedAt: d2, UpdatedAt: d2,
				FlowSource: flow.FlowData{
					Nodes: []flow.FlowNode{
						{ID: "1", Type: flow.FlowNodeTypeActionVoiceAudioPlay, Data: flow.FlowNodeData{AudioAssetID: "asset_sound"}},
						{ID: "2", Type: flow.FlowNodeTypeActionMessageCreate, Data: flow.FlowNodeData{MessageTemplateID: "msg_active"}},
						{ID: "3", Type: flow.FlowNodeTypeActionVariableSet, Data: flow.FlowNodeData{VariableID: "var_used"}},
					},
				},
			},
			{
				ID: "cmd_stale", AppID: "app1", Name: "oldcmd", Enabled: true, CreatedAt: d60, UpdatedAt: d60,
				FlowSource: flow.FlowData{
					Nodes: []flow.FlowNode{
						{
							ID:   "1",
							Type: flow.FlowNodeTypeActionMessageCreate,
							Data: flow.FlowNodeData{
								MessageData: &message.MessageData{
									Embeds: []message.EmbedData{
										{Image: &message.EmbedImageData{URL: "http://localhost:8080/v1/assets/asset_embed"}},
									},
								},
							},
						},
					},
				},
			},
			{
				ID: "cmd_disabled", AppID: "app1", Name: "Report user", Enabled: false, CreatedAt: d2, UpdatedAt: d2,
				FlowSource: flow.FlowData{
					Nodes: []flow.FlowNode{
						{ID: "entry", Type: flow.FlowNodeTypeEntryCommand, Data: flow.FlowNodeData{CommandType: flow.CommandTypeUser}},
					},
				},
			},
		},
	}

	listeners := &fakeEventListenerStore{
		listeners: []*model.EventListener{
			{ID: "el_stale", AppID: "app1", Source: model.EventSourceDiscord, Type: model.EventListenerTypeDiscordMessageCreate, Description: "Old listener", Enabled: true, CreatedAt: d60, UpdatedAt: d45},
		},
	}

	messages := &fakeMessageStore{
		messages: []*model.Message{
			{
				ID: "msg_active", AppID: "app1", Name: "Welcome panel", CreatedAt: d45, UpdatedAt: d5,
				Data: message.MessageData{Attachments: []message.MessageAttachment{{AssetID: "asset_att"}}},
			},
			{
				ID: "msg_unused", AppID: "app1", Name: "Draft panel", CreatedAt: d2, UpdatedAt: d2,
				Data: message.MessageData{Content: "Draft"},
			},
		},
	}

	variables := &fakeVariableStore{
		variables: []*model.Variable{
			{ID: "var_used", AppID: "app1", Name: "points", Scoped: true, CreatedAt: d45, UpdatedAt: d2},
			{ID: "var_unused", AppID: "app1", Name: "temp_flag", Scoped: false, CreatedAt: d2, UpdatedAt: d2},
		},
	}

	stats := &fakeStorageStatsStore{
		stats: &model.AppStorageUsageStats{
			CommandLastRunAt: map[string]time.Time{
				"cmd_stale": d40,
			},
			EventListenerLastRunAt: map[string]time.Time{},
			MessageStats: map[string]model.MessageStorageStat{
				"msg_active": {InstanceCount: 2, InstancesBytes: 420, LastUsedAt: null.TimeFrom(d5)},
			},
			VariableStats: map[string]model.VariableStorageStat{
				"var_used": {ValueCount: 3, ValuesBytes: 250, LastUpdatedAt: null.TimeFrom(now.Add(-24 * time.Hour))},
			},
		},
	}

	h := NewStorageHandler(Config{
		APIPublicBaseURL:      "http://localhost:8080",
		MaxAssetSize:          8_000_000,
		MaxAssetStoragePerApp: 500_000_000,
		Now:                   func() time.Time { return now },
	}, assets, commands, listeners, messages, variables, stats)

	return h, assets
}

func TestHandleStorageGet(t *testing.T) {
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	h, _ := newTestFixture(t, now)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.APIHandler(func(c *handler.Context) error {
		c.App = &model.App{ID: "app1"}
		c.Features = model.Features{MaxCommands: 25, MaxMessages: 25, MaxVariables: 25, MaxEventListeners: 10, MaxScheduledEventListeners: 5, MaxWebhookEventListeners: 5}
		return handler.Typed(h.HandleStorageGet)(c)
	}).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Success bool                            `json:"success"`
		Data    wire.StorageOverviewGetResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	got := envelope.Data

	if got.AssetBytes != 1100 {
		t.Errorf("asset_bytes = %d, want 1100 (deduplicated)", got.AssetBytes)
	}
	if got.UnusedAssetCount != 2 {
		t.Errorf("unused_asset_count = %d, want 2", got.UnusedAssetCount)
	}
	if got.UnusedAssetBytes != 500 {
		t.Errorf("unused_asset_bytes = %d, want 500 (excluding shared hash)", got.UnusedAssetBytes)
	}
	if got.MaxStorageBytes != 500_000_000 {
		t.Errorf("max_storage_bytes = %d, want 500000000", got.MaxStorageBytes)
	}

	byID := make(map[string]wire.StorageItem, len(got.Items))
	for _, item := range got.Items {
		byID[item.Type+":"+item.ID] = item
	}

	if byID["asset:asset_att"].Status != "active" || len(byID["asset:asset_att"].UsedBy) != 1 {
		t.Errorf("asset_att = %+v, want active with 1 ref", byID["asset:asset_att"])
	}
	if byID["asset:asset_embed"].Status != "inactive" {
		t.Errorf("asset_embed status = %q, want inactive (referenced only by 40d-stale cmd)", byID["asset:asset_embed"].Status)
	}
	if byID["asset:asset_sound"].Status != "active" || byID["asset:asset_sound"].AssetKind.String != "audio" {
		t.Errorf("asset_sound = %+v, want active audio", byID["asset:asset_sound"])
	}
	if !byID["asset:asset_orphan_shared"].SharedHash || byID["asset:asset_orphan_shared"].Status != "unused" {
		t.Errorf("asset_orphan_shared = %+v, want unused with shared_hash=true", byID["asset:asset_orphan_shared"])
	}
	if byID["asset:asset_orphan_unique"].Status != "unused" {
		t.Errorf("asset_orphan_unique = %+v, want status=unused", byID["asset:asset_orphan_unique"])
	}
	if byID["command:cmd_new"].Status != "active" || byID["command:cmd_new"].SubType.String != "chat_input" {
		t.Errorf("cmd_new = %+v, want active chat_input (created 2d ago)", byID["command:cmd_new"])
	}
	if byID["command:cmd_stale"].Status != "inactive" {
		t.Errorf("cmd_stale status = %q, want inactive", byID["command:cmd_stale"].Status)
	}
	if byID["command:cmd_disabled"].Status != "disabled" || byID["command:cmd_disabled"].SubType.String != "user" {
		t.Errorf("command:cmd_disabled = %+v, want status=disabled sub_type=user", byID["command:cmd_disabled"])
	}
	if got.UnusedCount != 4 || got.InactiveCount != 3 {
		t.Errorf("counts = (unused=%d, inactive=%d), want (4, 3) with no overlap", got.UnusedCount, got.InactiveCount)
	}
	if byID["event_listener:el_stale"].Status != "inactive" || byID["event_listener:el_stale"].Name != "message_create" || byID["event_listener:el_stale"].Description.String != "Old listener" {
		t.Errorf("el_stale = %+v, want inactive with name=message_create description=Old listener", byID["event_listener:el_stale"])
	}
	if byID["message:msg_unused"].Status != "unused" {
		t.Errorf("msg_unused status = %q, want unused", byID["message:msg_unused"].Status)
	}
	if byID["variable:var_used"].Status != "active" || byID["variable:var_used"].SizeBytes != 250 {
		t.Errorf("var_used = %+v, want active 250B", byID["variable:var_used"])
	}
	if byID["variable:var_unused"].Status != "unused" {
		t.Errorf("var_unused status = %q, want unused", byID["variable:var_unused"].Status)
	}

	reqOverride := httptest.NewRequest(http.MethodGet, "/", nil)
	recOverride := httptest.NewRecorder()
	handler.APIHandler(func(c *handler.Context) error {
		c.App = &model.App{ID: "app1"}
		c.Features = model.Features{MaxAssetStorage: 2_000_000_000}
		return handler.Typed(h.HandleStorageGet)(c)
	}).ServeHTTP(recOverride, reqOverride)
	if recOverride.Code != http.StatusOK {
		t.Fatalf("override status = %d, body = %s", recOverride.Code, recOverride.Body.String())
	}
	var overrideEnv struct {
		Data wire.StorageOverviewGetResponse `json:"data"`
	}
	if err := json.Unmarshal(recOverride.Body.Bytes(), &overrideEnv); err != nil {
		t.Fatalf("unmarshal override: %v", err)
	}
	if overrideEnv.Data.MaxStorageBytes != 2_000_000_000 {
		t.Errorf("override max_storage_bytes = %d, want 2000000000", overrideEnv.Data.MaxStorageBytes)
	}
}

func TestHandleStorageCleanupUnusedAssets(t *testing.T) {
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	h, assets := newTestFixture(t, now)

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()
	handler.APIHandler(func(c *handler.Context) error {
		c.App = &model.App{ID: "app1"}
		return handler.Typed(h.HandleStorageCleanupUnusedAssets)(c)
	}).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Data wire.StorageCleanupUnusedAssetsResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if envelope.Data.DeletedCount != 2 {
		t.Errorf("deleted_count = %d, want 2", envelope.Data.DeletedCount)
	}
	if envelope.Data.FreedBytes != 500 {
		t.Errorf("freed_bytes = %d, want 500", envelope.Data.FreedBytes)
	}
	if len(assets.assets) != 3 {
		t.Errorf("remaining assets = %d, want 3", len(assets.assets))
	}
}
