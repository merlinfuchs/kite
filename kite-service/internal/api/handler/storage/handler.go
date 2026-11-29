package storage

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/message"
	"gopkg.in/guregu/null.v4"
)

const InactiveAfterDays = 30

// assetURLPattern matches asset URLs embedded in message embeds, profile blocks,
// and other flow settings.
var assetURLPattern = regexp.MustCompile(`/v1/assets/([A-Za-z0-9_-]+)`)

type Config struct {
	APIPublicBaseURL      string
	MaxAssetSize          int64
	MaxAssetStoragePerApp int64
	Now                   func() time.Time
}

type StorageHandler struct {
	config             Config
	assetStore         store.AssetStore
	commandStore       store.CommandStore
	eventListenerStore store.EventListenerStore
	messageStore       store.MessageStore
	variableStore      store.VariableStore
	storageStatsStore  store.StorageStatsStore
}

func NewStorageHandler(
	config Config,
	assetStore store.AssetStore,
	commandStore store.CommandStore,
	eventListenerStore store.EventListenerStore,
	messageStore store.MessageStore,
	variableStore store.VariableStore,
	storageStatsStore store.StorageStatsStore,
) *StorageHandler {
	return &StorageHandler{
		config:             config,
		assetStore:         assetStore,
		commandStore:       commandStore,
		eventListenerStore: eventListenerStore,
		messageStore:       messageStore,
		variableStore:      variableStore,
		storageStatsStore:  storageStatsStore,
	}
}

func (h *StorageHandler) now() time.Time {
	if h.config.Now != nil {
		return h.config.Now().UTC()
	}
	return time.Now().UTC()
}

type scannedReferences struct {
	refs       *refCollector
	cmdBytes   map[string]int64
	eventBytes map[string]int64
	msgBytes   map[string]int64
}

// scanAppReferences measures the serialized size of each command, event
// listener, and message template and collects which assets, message templates,
// and stored variables each one references.
func scanAppReferences(
	commands []*model.Command,
	eventListeners []*model.EventListener,
	messages []*model.Message,
	msgStats map[string]model.MessageStorageStat,
) (*scannedReferences, error) {
	out := &scannedReferences{
		refs:       newRefCollector(),
		cmdBytes:   make(map[string]int64, len(commands)),
		eventBytes: make(map[string]int64, len(eventListeners)),
		msgBytes:   make(map[string]int64, len(messages)),
	}

	for _, cmd := range commands {
		owner := wire.StorageReference{
			Type:    "command",
			ID:      cmd.ID,
			Name:    cmd.Name,
			SubType: commandSubType(cmd.FlowSource),
		}
		raw, err := json.Marshal(cmd.FlowSource)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal command flow: %w", err)
		}
		out.cmdBytes[cmd.ID] = int64(len(raw))
		scanFlow(cmd.FlowSource, raw, owner, out.refs)
	}

	for _, el := range eventListeners {
		owner := wire.StorageReference{
			Type:    "event_listener",
			ID:      el.ID,
			Name:    eventListenerRefName(el),
			SubType: string(el.Source),
		}
		rawFlow, err := json.Marshal(el.FlowSource)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal event listener flow: %w", err)
		}
		var filterBytes int64
		if el.Filter != nil {
			rawFilter, err := json.Marshal(el.Filter)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal event listener filter: %w", err)
			}
			filterBytes = int64(len(rawFilter))
		}
		out.eventBytes[el.ID] = int64(len(rawFlow)) + filterBytes
		scanFlow(el.FlowSource, rawFlow, owner, out.refs)
	}

	for _, msg := range messages {
		owner := wire.StorageReference{Type: "message", ID: msg.ID, Name: msg.Name}
		rawData, err := json.Marshal(msg.Data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal message data: %w", err)
		}
		rawFlows, err := json.Marshal(msg.FlowSources)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal message flows: %w", err)
		}
		out.msgBytes[msg.ID] = int64(len(rawData)) + int64(len(rawFlows)) + msgStats[msg.ID].InstancesBytes

		scanMessageData(msg.Data, rawData, owner, out.refs)
		for _, flowSource := range msg.FlowSources {
			// rawFlows already covers URL extraction across every button/select flow.
			scanFlow(flowSource, nil, owner, out.refs)
		}
		scanAssetURLs(rawFlows, owner, out.refs)
	}

	return out, nil
}

func (h *StorageHandler) HandleStorageGet(c *handler.Context) (*wire.StorageOverviewGetResponse, error) {
	ctx := c.Context()
	appID := c.App.ID

	var assets []*model.Asset
	var assetBytes int64
	if h.assetStore != nil {
		var err error
		assets, err = h.assetStore.AssetsByApp(ctx, appID)
		if err != nil {
			return nil, fmt.Errorf("failed to get app assets: %w", err)
		}
		assetBytes, err = h.assetStore.AssetStorageByApp(ctx, appID)
		if err != nil {
			return nil, fmt.Errorf("failed to get app asset storage: %w", err)
		}
	}

	commands, err := h.commandStore.CommandsByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app commands: %w", err)
	}
	eventListeners, err := h.eventListenerStore.EventListenersByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app event listeners: %w", err)
	}
	messages, err := h.messageStore.MessagesByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app messages: %w", err)
	}
	variables, err := h.variableStore.VariablesByAppWithoutTotals(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app variables: %w", err)
	}
	stats, err := h.storageStatsStore.AppStorageUsageStats(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app storage usage stats: %w", err)
	}
	if stats == nil {
		stats = &model.AppStorageUsageStats{}
	}

	scanned, err := scanAppReferences(commands, eventListeners, messages, stats.MessageStats)
	if err != nil {
		return nil, err
	}
	refs := scanned.refs

	now := h.now()
	cutoff := now.Add(-time.Duration(InactiveAfterDays) * 24 * time.Hour)

	referrerLastUsed := make(map[string]null.Time, len(commands)+len(eventListeners)+len(messages))
	referrerInactive := make(map[string]bool, len(commands)+len(eventListeners)+len(messages))

	for _, cmd := range commands {
		lastUsed := null.Time{}
		if t, ok := stats.CommandLastRunAt[cmd.ID]; ok {
			lastUsed = null.TimeFrom(t)
		}
		key := refKey("command", cmd.ID)
		referrerLastUsed[key] = lastUsed
		referrerInactive[key] = isInactive(lastUsed, cmd.CreatedAt, cmd.UpdatedAt, cutoff)
	}

	for _, el := range eventListeners {
		lastUsed := latestNullTime(el.LastRunAt, mapTime(stats.EventListenerLastRunAt, el.ID))
		key := refKey("event_listener", el.ID)
		referrerLastUsed[key] = lastUsed
		referrerInactive[key] = isInactive(lastUsed, el.CreatedAt, el.UpdatedAt, cutoff)
	}

	for _, msg := range messages {
		stat := stats.MessageStats[msg.ID]
		key := refKey("message", msg.ID)
		referrerLastUsed[key] = stat.LastUsedAt
		referrerInactive[key] = isInactive(stat.LastUsedAt, msg.CreatedAt, msg.UpdatedAt, cutoff)
	}

	summaryMap := map[string]*wire.StorageCategorySummary{
		"asset":          {Type: "asset", Count: len(assets)},
		"message":        {Type: "message", Count: len(messages), MaxCount: c.Features.MaxMessages},
		"command":        {Type: "command", Count: len(commands), MaxCount: c.Features.MaxCommands},
		"event_listener": {Type: "event_listener", Count: len(eventListeners), MaxCount: eventListenerMaxCount(c.Features)},
		"variable":       {Type: "variable", Count: len(variables), MaxCount: c.Features.MaxVariables},
	}

	// Assets are content-addressed in S3, so AssetBytes counts each content
	// hash once. An unused asset's bytes are only reclaimable when no referenced
	// asset in the app shares its content hash.
	hashCounts := make(map[string]int, len(assets))
	referencedHashes := make(map[string]bool, len(assets))
	for _, asset := range assets {
		hashCounts[asset.ContentHash]++
		if len(refs.assets[asset.ID]) > 0 {
			referencedHashes[asset.ContentHash] = true
		}
	}

	var unusedAssetCount int
	items := make([]wire.StorageItem, 0, len(assets)+len(commands)+len(eventListeners)+len(messages)+len(variables))

	for _, asset := range assets {
		usedBy := refs.assets[asset.ID]
		if usedBy == nil {
			usedBy = []wire.StorageReference{}
		}

		lastUsed := null.Time{}
		hasActiveReferrer := false
		for _, ref := range usedBy {
			key := refKey(ref.Type, ref.ID)
			if t, ok := referrerLastUsed[key]; ok {
				lastUsed = latestNullTime(lastUsed, t)
			}
			if !referrerInactive[key] {
				hasActiveReferrer = true
			}
		}

		status := "active"
		if len(usedBy) == 0 {
			status = "unused"
			unusedAssetCount++
		} else {
			inactive := false
			if lastUsed.Valid {
				inactive = lastUsed.Time.Before(cutoff)
			} else if !hasActiveReferrer {
				inactive = isInactive(null.Time{}, asset.CreatedAt, asset.UpdatedAt, cutoff)
			}
			if inactive {
				status = "inactive"
			}
		}

		items = append(items, wire.StorageItem{
			ID:          asset.ID,
			Type:        "asset",
			Name:        asset.Name,
			SizeBytes:   int64(asset.ContentSize),
			ContentType: null.StringFrom(asset.ContentType),
			URL:         null.StringFrom(fmt.Sprintf("%s/v1/assets/%s", h.config.APIPublicBaseURL, asset.ID)),
			AssetKind:   null.StringFrom(classifyAssetKind(asset.ContentType)),
			SharedHash:  hashCounts[asset.ContentHash] > 1,
			CreatedAt:   asset.CreatedAt,
			UpdatedAt:   asset.UpdatedAt,
			LastUsedAt:  lastUsed,
			UsedBy:      usedBy,
			Status:      status,
		})
	}

	var unusedAssetBytes int64
	seenUnusedHashes := make(map[string]bool)
	for _, asset := range assets {
		if len(refs.assets[asset.ID]) == 0 && !referencedHashes[asset.ContentHash] && !seenUnusedHashes[asset.ContentHash] {
			seenUnusedHashes[asset.ContentHash] = true
			unusedAssetBytes += int64(asset.ContentSize)
		}
	}

	summaryMap["asset"].TotalBytes = assetBytes

	var dataBytes int64

	for _, cmd := range commands {
		size := scanned.cmdBytes[cmd.ID]
		dataBytes += size
		summaryMap["command"].TotalBytes += size

		status := "active"
		if !cmd.Enabled {
			status = "disabled"
		} else if referrerInactive[refKey("command", cmd.ID)] {
			status = "inactive"
		}

		items = append(items, wire.StorageItem{
			ID:          cmd.ID,
			Type:        "command",
			Name:        cmd.Name,
			Description: null.NewString(cmd.Description, cmd.Description != ""),
			SizeBytes:   size,
			SubType:     null.StringFrom(commandSubType(cmd.FlowSource)),
			Enabled:     null.BoolFrom(cmd.Enabled),
			CreatedAt:   cmd.CreatedAt,
			UpdatedAt:   cmd.UpdatedAt,
			LastUsedAt:  referrerLastUsed[refKey("command", cmd.ID)],
			UsedBy:      []wire.StorageReference{},
			Status:      status,
		})
	}

	for _, el := range eventListeners {
		size := scanned.eventBytes[el.ID]
		dataBytes += size
		summaryMap["event_listener"].TotalBytes += size

		status := "active"
		if !el.Enabled {
			status = "disabled"
		} else if referrerInactive[refKey("event_listener", el.ID)] {
			status = "inactive"
		}

		items = append(items, wire.StorageItem{
			ID:          el.ID,
			Type:        "event_listener",
			Name:        string(el.Type),
			Description: null.NewString(el.Description, el.Description != ""),
			SizeBytes:   size,
			SubType:     null.StringFrom(string(el.Source)),
			Enabled:     null.BoolFrom(el.Enabled),
			CreatedAt:   el.CreatedAt,
			UpdatedAt:   el.UpdatedAt,
			LastUsedAt:  referrerLastUsed[refKey("event_listener", el.ID)],
			UsedBy:      []wire.StorageReference{},
			Status:      status,
		})
	}

	for _, msg := range messages {
		size := scanned.msgBytes[msg.ID]
		dataBytes += size
		summaryMap["message"].TotalBytes += size

		stat := stats.MessageStats[msg.ID]
		usedBy := refs.messages[msg.ID]
		if usedBy == nil {
			usedBy = []wire.StorageReference{}
		}

		status := "active"
		if len(usedBy) == 0 && stat.InstanceCount == 0 {
			status = "unused"
		} else if referrerInactive[refKey("message", msg.ID)] {
			status = "inactive"
		}

		items = append(items, wire.StorageItem{
			ID:          msg.ID,
			Type:        "message",
			Name:        msg.Name,
			Description: msg.Description,
			SizeBytes:   size,
			ItemCount:   stat.InstanceCount,
			CreatedAt:   msg.CreatedAt,
			UpdatedAt:   msg.UpdatedAt,
			LastUsedAt:  stat.LastUsedAt,
			UsedBy:      usedBy,
			Status:      status,
		})
	}

	for _, v := range variables {
		stat := stats.VariableStats[v.ID]
		size := stat.ValuesBytes
		dataBytes += size
		summaryMap["variable"].TotalBytes += size

		usedBy := refs.variables[v.ID]
		if usedBy == nil {
			usedBy = []wire.StorageReference{}
		}

		status := "active"
		if len(usedBy) == 0 {
			status = "unused"
		} else if isInactive(stat.LastUpdatedAt, v.CreatedAt, v.UpdatedAt, cutoff) {
			status = "inactive"
		}

		subType := "global"
		if v.Scoped {
			subType = "scoped"
		}

		items = append(items, wire.StorageItem{
			ID:         v.ID,
			Type:       "variable",
			Name:       v.Name,
			SizeBytes:  size,
			SubType:    null.StringFrom(subType),
			ItemCount:  stat.ValueCount,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
			LastUsedAt: stat.LastUpdatedAt,
			UsedBy:     usedBy,
			Status:     status,
		})
	}

	var totalUnusedCount, totalInactiveCount int
	for _, item := range items {
		switch item.Status {
		case "unused":
			totalUnusedCount++
		case "inactive":
			totalInactiveCount++
		}
	}

	slices.SortFunc(items, func(a, b wire.StorageItem) int {
		if c := cmp.Compare(b.SizeBytes, a.SizeBytes); c != 0 {
			return c
		}
		return b.CreatedAt.Compare(a.CreatedAt)
	})

	categoryOrder := []string{"asset", "message", "command", "event_listener", "variable"}
	categories := make([]wire.StorageCategorySummary, 0, len(categoryOrder))
	for _, catType := range categoryOrder {
		categories = append(categories, *summaryMap[catType])
	}

	maxStorage := h.config.MaxAssetStoragePerApp
	if c.Features.MaxAssetStorage > 0 {
		maxStorage = c.Features.MaxAssetStorage
	}

	return &wire.StorageOverviewGetResponse{
		UsedBytes:         assetBytes + dataBytes,
		AssetBytes:        assetBytes,
		DataBytes:         dataBytes,
		MaxStorageBytes:   maxStorage,
		MaxAssetSizeBytes: h.config.MaxAssetSize,
		InactiveAfterDays: InactiveAfterDays,
		UnusedCount:       totalUnusedCount,
		InactiveCount:     totalInactiveCount,
		UnusedAssetCount:  unusedAssetCount,
		UnusedAssetBytes:  unusedAssetBytes,
		Categories:        categories,
		Items:             items,
	}, nil
}

// HandleStorageCleanupUnusedAssets deletes every asset of the app that isn't
// referenced by any command, event listener, or message template.
func (h *StorageHandler) HandleStorageCleanupUnusedAssets(c *handler.Context) (*wire.StorageCleanupUnusedAssetsResponse, error) {
	if h.assetStore == nil {
		return &wire.StorageCleanupUnusedAssetsResponse{}, nil
	}

	ctx := c.Context()
	appID := c.App.ID

	assets, err := h.assetStore.AssetsByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app assets: %w", err)
	}
	if len(assets) == 0 {
		return &wire.StorageCleanupUnusedAssetsResponse{}, nil
	}

	commands, err := h.commandStore.CommandsByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app commands: %w", err)
	}
	eventListeners, err := h.eventListenerStore.EventListenersByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app event listeners: %w", err)
	}
	messages, err := h.messageStore.MessagesByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app messages: %w", err)
	}

	scanned, err := scanAppReferences(commands, eventListeners, messages, nil)
	if err != nil {
		return nil, err
	}

	beforeBytes, err := h.assetStore.AssetStorageByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset storage before cleanup: %w", err)
	}

	var deletedCount int
	for _, asset := range assets {
		if len(scanned.refs.assets[asset.ID]) > 0 {
			continue
		}
		if err := h.assetStore.DeleteAssetByApp(ctx, appID, asset.ID); err != nil {
			return nil, fmt.Errorf("failed to delete unused asset %s: %w", asset.ID, err)
		}
		deletedCount++
	}

	afterBytes, err := h.assetStore.AssetStorageByApp(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset storage after cleanup: %w", err)
	}

	return &wire.StorageCleanupUnusedAssetsResponse{
		DeletedCount: deletedCount,
		FreedBytes:   max(0, beforeBytes-afterBytes),
	}, nil
}

type refCollector struct {
	assets    map[string][]wire.StorageReference
	assetSeen map[string]struct{}
	messages  map[string][]wire.StorageReference
	msgSeen   map[string]struct{}
	variables map[string][]wire.StorageReference
	varSeen   map[string]struct{}
}

func newRefCollector() *refCollector {
	return &refCollector{
		assets:    make(map[string][]wire.StorageReference),
		assetSeen: make(map[string]struct{}),
		messages:  make(map[string][]wire.StorageReference),
		msgSeen:   make(map[string]struct{}),
		variables: make(map[string][]wire.StorageReference),
		varSeen:   make(map[string]struct{}),
	}
}

func (c *refCollector) addAsset(assetID string, ref wire.StorageReference) {
	if assetID == "" {
		return
	}
	key := assetID + "\x00" + ref.Type + "\x00" + ref.ID
	if _, ok := c.assetSeen[key]; ok {
		return
	}
	c.assetSeen[key] = struct{}{}
	c.assets[assetID] = append(c.assets[assetID], ref)
}

func (c *refCollector) addMessage(messageID string, ref wire.StorageReference) {
	if messageID == "" {
		return
	}
	key := messageID + "\x00" + ref.Type + "\x00" + ref.ID
	if _, ok := c.msgSeen[key]; ok {
		return
	}
	c.msgSeen[key] = struct{}{}
	c.messages[messageID] = append(c.messages[messageID], ref)
}

func (c *refCollector) addVariable(variableID string, ref wire.StorageReference) {
	if variableID == "" {
		return
	}
	key := variableID + "\x00" + ref.Type + "\x00" + ref.ID
	if _, ok := c.varSeen[key]; ok {
		return
	}
	c.varSeen[key] = struct{}{}
	c.variables[variableID] = append(c.variables[variableID], ref)
}

// scanFlow records references from typed block fields and scans the marshaled
// JSON for any /v1/assets/<id> URLs embedded in text or embed fields.
func scanFlow(flowData flow.FlowData, raw []byte, owner wire.StorageReference, refs *refCollector) {
	for _, node := range flowData.Nodes {
		if node.Data.AudioAssetID != "" {
			refs.addAsset(node.Data.AudioAssetID, owner)
		}
		if node.Data.MessageTemplateID != "" && (owner.Type != "message" || owner.ID != node.Data.MessageTemplateID) {
			refs.addMessage(node.Data.MessageTemplateID, owner)
		}
		if node.Data.VariableID != "" {
			refs.addVariable(node.Data.VariableID, owner)
		}
		if node.Data.MessageData != nil {
			for _, att := range node.Data.MessageData.Attachments {
				refs.addAsset(att.AssetID, owner)
			}
		}
	}
	if len(raw) > 0 {
		scanAssetURLs(raw, owner, refs)
	}
}

func scanMessageData(data message.MessageData, raw []byte, owner wire.StorageReference, refs *refCollector) {
	for _, att := range data.Attachments {
		refs.addAsset(att.AssetID, owner)
	}
	if len(raw) > 0 {
		scanAssetURLs(raw, owner, refs)
	}
}

func scanAssetURLs(raw []byte, owner wire.StorageReference, refs *refCollector) {
	for _, match := range assetURLPattern.FindAllSubmatch(raw, -1) {
		if len(match) > 1 {
			refs.addAsset(string(match[1]), owner)
		}
	}
}

// commandSubType returns the command's entry type ("chat_input", "user", or
// "message") so User and Message context-menu commands aren't prefixed with /.
func commandSubType(d flow.FlowData) string {
	for _, node := range d.Nodes {
		if node.Type == flow.FlowNodeTypeEntryCommand {
			if node.Data.CommandType == flow.CommandTypeUser || node.Data.CommandType == flow.CommandTypeMessage {
				return string(node.Data.CommandType)
			}
		}
	}
	return string(flow.CommandTypeChatInput)
}

// eventListenerRefName names an event listener in a UsedBy badge: Discord
// events keep their event type so the web app can look up their label, while
// schedules and webhooks use their description when set.
func eventListenerRefName(el *model.EventListener) string {
	if el.Source != model.EventSourceDiscord && el.Description != "" {
		return el.Description
	}
	return string(el.Type)
}

func refKey(refType string, id string) string {
	return refType + "\x00" + id
}

func mapTime(m map[string]time.Time, key string) null.Time {
	if t, ok := m[key]; ok {
		return null.TimeFrom(t)
	}
	return null.Time{}
}

func latestNullTime(a, b null.Time) null.Time {
	switch {
	case !a.Valid:
		return b
	case !b.Valid:
		return a
	case b.Time.After(a.Time):
		return b
	default:
		return a
	}
}

func isInactive(lastUsed null.Time, createdAt time.Time, updatedAt time.Time, cutoff time.Time) bool {
	if lastUsed.Valid {
		return lastUsed.Time.Before(cutoff)
	}
	return createdAt.Before(cutoff) && updatedAt.Before(cutoff)
}

func classifyAssetKind(contentType string) string {
	lower := strings.ToLower(contentType)
	switch {
	case strings.HasPrefix(lower, "image/"):
		return "image"
	case strings.HasPrefix(lower, "audio/"):
		return "audio"
	default:
		return "file"
	}
}

func eventListenerMaxCount(features model.Features) int {
	if features.MaxEventListeners <= 0 || features.MaxScheduledEventListeners <= 0 || features.MaxWebhookEventListeners <= 0 {
		return 0
	}
	return features.MaxEventListeners + features.MaxScheduledEventListeners + features.MaxWebhookEventListeners
}
