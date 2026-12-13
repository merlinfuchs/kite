package bundle

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

type memoryBundleStore struct {
	store.BundleStore
	bundles map[string]*model.Bundle
	reports []*model.BundleReport
	stars   map[string]bool
}

func (s *memoryBundleStore) StarBundle(ctx context.Context, bundleID string, userID string, at time.Time) (int, error) {
	if s.stars == nil {
		s.stars = map[string]bool{}
	}
	s.stars[bundleID+"/"+userID] = true
	return s.starCount(bundleID), nil
}

func (s *memoryBundleStore) UnstarBundle(ctx context.Context, bundleID string, userID string) (int, error) {
	delete(s.stars, bundleID+"/"+userID)
	return s.starCount(bundleID), nil
}

func (s *memoryBundleStore) starCount(bundleID string) int {
	count := 0
	for key := range s.stars {
		if strings.HasPrefix(key, bundleID+"/") {
			count++
		}
	}
	return count
}

func (s *memoryBundleStore) SubmitBundleReport(ctx context.Context, report *model.BundleReport) error {
	s.reports = append(s.reports, report)
	return nil
}

func (s *memoryBundleStore) Bundle(ctx context.Context, id string) (*model.Bundle, error) {
	b, ok := s.bundles[id]
	if !ok {
		return nil, store.ErrNotFound
	}
	copied := *b
	return &copied, nil
}

type memoryUserStore struct{ store.UserStore }

func (s *memoryUserStore) User(ctx context.Context, id string) (*model.User, error) {
	return &model.User{ID: id, DisplayName: "Merlin", Email: "secret@example.com", DiscordID: "123", DiscordUsername: "merlin", DiscordAvatar: null.StringFrom("abc")}, nil
}

func get(t *testing.T, h *BundleHandler, bundleID, userID string) (int, map[string]any) {
	t.Helper()
	srv := handler.APIHandler(func(c *handler.Context) error {
		if userID != "" {
			c.Session = &model.Session{UserID: userID}
		}
		return handler.Typed(h.HandleBundleGet)(c)
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.SetPathValue("bundleID", bundleID)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, r)

	var res map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	return rec.Code, res
}

func TestBundleGet(t *testing.T) {
	bundles := &memoryBundleStore{bundles: map[string]*model.Bundle{
		"moderation": {ID: "moderation", Listing: &model.BundleListing{}},
		"kit": {
			ID:           "kit",
			OwnerUserID:  null.StringFrom("owner"),
			VersionNotes: []model.BundleVersionNotes{{Version: 2, Notes: "Added /kick."}},
		},
	}}
	h := NewBundleHandler(bundles, &memoryUserStore{}, noBadges{})

	code, res := get(t, h, "moderation", "")
	require.Equal(t, http.StatusOK, code, res)
	assert.Equal(t, true, res["data"].(map[string]any)["official"])

	// Anyone with its link sees a user's bundle, with the owner as they're on
	// Discord, but not their email.
	code, res = get(t, h, "kit", "")
	require.Equal(t, http.StatusOK, code, res)
	assert.Equal(t, false, res["data"].(map[string]any)["yours"])
	assert.Equal(t, map[string]any{
		"display_name":     "Merlin",
		"discord_id":       "123",
		"discord_username": "merlin",
		"discord_avatar":   "abc",
	}, res["data"].(map[string]any)["owner"])
	notes := res["data"].(map[string]any)["version_notes"].([]any)
	require.Len(t, notes, 1)
	assert.Equal(t, "Added /kick.", notes[0].(map[string]any)["notes"])
}

type listedBundleStore struct {
	store.BundleStore
}

const listedContent = `{
	"commands": [{"id": "ping", "flow_source": {"nodes": [{"id": "1", "type": "entry_command"}, {"id": "2", "type": "action_response_create"}], "edges": [{"source": "1", "target": "2"}]}}],
	"event_listeners": [],
	"messages": [{"id": "panel", "name": "Panel", "data": {"content": "Hi"}, "flow_sources": {"button": {"nodes": [], "edges": []}}}],
	"usage": {"label": "pings"}
}`

func (s *listedBundleStore) OfficialBundles(ctx context.Context) ([]*model.Bundle, error) {
	return []*model.Bundle{{ID: "moderation", Listing: &model.BundleListing{}, Content: json.RawMessage(`{}`)}}, nil
}

func (s *listedBundleStore) ListedUserBundles(ctx context.Context) ([]*model.Bundle, error) {
	return []*model.Bundle{{
		ID:          "kit",
		OwnerUserID: null.StringFrom("owner"),
		Listing:     &model.BundleListing{},
		Listed:      true,
		Content:     json.RawMessage(listedContent),
		Owner:       &model.User{ID: "owner", DisplayName: "Jack", Email: "secret@example.com", DiscordUsername: "jack"},
	}}, nil
}

func list(t *testing.T, h *BundleHandler, userID string) []map[string]any {
	t.Helper()
	srv := handler.APIHandler(func(c *handler.Context) error {
		if userID != "" {
			c.Session = &model.Session{UserID: userID}
		}
		return handler.Typed(h.HandleBundleList)(c)
	})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var res struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	return res.Data
}

func TestBundleList(t *testing.T) {
	bundles := &listedBundleStore{}
	stats := []*model.CreatorStats{{UserID: "owner", InstallerCount: 12, StarCount: 3}}
	h := NewBundleHandler(bundles, &memoryUserStore{}, noBadges{stats: stats})
	data := list(t, h, "")
	require.Len(t, data, 2)
	// Official ones first, then users' listed ones with who made them.
	assert.Equal(t, true, data[0]["official"])
	assert.Nil(t, data[0]["owner"])
	assert.Equal(t, false, data[1]["official"])
	owner := data[1]["owner"].(map[string]any)
	assert.Equal(t, "jack", owner["discord_username"])
	assert.NotContains(t, owner, "email")
	// How many other users added their templates, which the badges count.
	assert.EqualValues(t, 12, owner["installer_count"])
	assert.Equal(t, false, data[1]["yours"])

	// Only what the cards show: the entry of flows and no message content.
	content, err := json.Marshal(data[1]["content"])
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"commands": [{"id": "ping", "flow_source": {"nodes": [{"id": "1", "type": "entry_command"}], "edges": []}}],
		"event_listeners": [],
		"messages": [{"id": "panel", "name": "Panel", "data": {}, "flow_sources": {}}],
		"usage": {"label": "pings"}
	}`, string(content))

	// It marks the user's own ones.
	data = list(t, h, "owner")
	assert.Equal(t, true, data[1]["yours"])
}

// A bundle whose content can't be read is left out of the list.
func TestBundleListSkipsBrokenContent(t *testing.T) {
	bundles := &brokenBundleStore{}
	h := NewBundleHandler(bundles, &memoryUserStore{}, noBadges{})
	data := list(t, h, "")
	require.Len(t, data, 1)
	assert.Equal(t, "moderation", data[0]["id"])
}

type brokenBundleStore struct{ listedBundleStore }

func (s *brokenBundleStore) ListedUserBundles(ctx context.Context) ([]*model.Bundle, error) {
	return []*model.Bundle{{ID: "broken", OwnerUserID: null.StringFrom("owner"), Content: json.RawMessage(`{"commands": [{"id": "x"}]}`)}}, nil
}

func TestBundleGetRemoved(t *testing.T) {
	bundles := &memoryBundleStore{bundles: map[string]*model.Bundle{
		"kit": {
			ID:            "kit",
			OwnerUserID:   null.StringFrom("owner"),
			RemovedAt:     null.TimeFrom(time.Now()),
			RemovedReason: "Steals tokens.",
		},
	}}
	h := NewBundleHandler(bundles, &memoryUserStore{}, noBadges{})

	// Apps that added it learn why it's gone, its owner still sees it.
	code, res := get(t, h, "kit", "someone")
	assert.Equal(t, http.StatusNotFound, code)
	assert.Equal(t, "bundle_removed", res["error"].(map[string]any)["code"])
	code, res = get(t, h, "kit", "owner")
	assert.Equal(t, http.StatusOK, code, res)
}

func TestBundleReportCreate(t *testing.T) {
	bundles := &memoryBundleStore{bundles: map[string]*model.Bundle{
		"shared":     {ID: "shared", OwnerUserID: null.StringFrom("owner")},
		"removed":    {ID: "removed", OwnerUserID: null.StringFrom("owner"), RemovedAt: null.TimeFrom(time.Now())},
		"moderation": {ID: "moderation"},
	}}
	h := NewBundleHandler(bundles, &memoryUserStore{}, noBadges{})
	report := func(userID, bundleID string, req wire.BundleReportCreateRequest) int {
		srv := handler.APIHandler(func(c *handler.Context) error {
			c.Session = &model.Session{UserID: userID}
			return handler.TypedWithBody(h.HandleBundleReportCreate)(c)
		})
		body, err := json.Marshal(req)
		require.NoError(t, err)
		r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.SetPathValue("bundleID", bundleID)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, r)
		return rec.Code
	}
	req := wire.BundleReportCreateRequest{Category: "scam", Details: "Asks for tokens."}

	assert.Equal(t, http.StatusNotFound, report("someone", "removed", req))
	// Only bundles of other users can be reported.
	assert.Equal(t, http.StatusBadRequest, report("owner", "shared", req))
	assert.Equal(t, http.StatusBadRequest, report("someone", "moderation", req))
	assert.Equal(t, http.StatusBadRequest, report("someone", "shared", wire.BundleReportCreateRequest{Category: "nope", Details: "x"}))

	assert.Equal(t, http.StatusOK, report("someone", "shared", req))
	require.Len(t, bundles.reports, 1)
	assert.Equal(t, "someone", bundles.reports[0].ReporterUserID)
	assert.Equal(t, model.BundleReportCategoryScam, bundles.reports[0].Category)
}

func TestBundleStar(t *testing.T) {
	bundles := &memoryBundleStore{bundles: map[string]*model.Bundle{
		"moderation": {ID: "moderation", Listed: true},
		"listed":     {ID: "listed", OwnerUserID: null.StringFrom("owner"), Listed: true},
		"shared":     {ID: "shared", OwnerUserID: null.StringFrom("owner")},
		"removed":    {ID: "removed", OwnerUserID: null.StringFrom("owner"), RemovedAt: null.TimeFrom(time.Now())},
	}}
	h := NewBundleHandler(bundles, &memoryUserStore{}, noBadges{})
	call := func(f func(c *handler.Context) error, userID, bundleID string) (int, map[string]any) {
		srv := handler.APIHandler(func(c *handler.Context) error {
			c.Session = &model.Session{UserID: userID}
			return f(c)
		})
		r := httptest.NewRequest(http.MethodPut, "/", nil)
		r.SetPathValue("bundleID", bundleID)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, r)
		var res map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
		return rec.Code, res
	}
	star := handler.Typed(h.HandleBundleStar)
	unstar := handler.Typed(h.HandleBundleUnstar)

	code, _ := call(star, "someone", "moderation")
	assert.Equal(t, http.StatusOK, code)
	code, _ = call(star, "other", "listed")
	assert.Equal(t, http.StatusOK, code)
	// It returns how many users starred it now.
	code, res := call(star, "someone", "listed")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, float64(2), res["data"].(map[string]any)["star_count"])

	// Only templates in the marketplace, and not the user's own ones.
	code, _ = call(star, "someone", "shared")
	assert.Equal(t, http.StatusBadRequest, code)
	code, _ = call(star, "owner", "listed")
	assert.Equal(t, http.StatusBadRequest, code)
	code, _ = call(star, "someone", "unknown")
	assert.Equal(t, http.StatusNotFound, code)
	code, _ = call(unstar, "someone", "removed")
	assert.Equal(t, http.StatusNotFound, code)

	code, res = call(unstar, "someone", "listed")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, float64(1), res["data"].(map[string]any)["star_count"])
	assert.Equal(t, map[string]bool{"moderation/someone": true, "listed/other": true}, bundles.stars)
}

type starredBundleStore struct{ store.BundleStore }

func (s *starredBundleStore) StarredBundleIDs(ctx context.Context, userID string) ([]string, error) {
	return nil, nil
}

// Users who didn't star any get an empty list, not null.
func TestStarredBundleListEmpty(t *testing.T) {
	h := NewBundleHandler(&starredBundleStore{}, &memoryUserStore{}, noBadges{})
	srv := handler.APIHandler(func(c *handler.Context) error {
		c.Session = &model.Session{UserID: "someone"}
		return handler.Typed(h.HandleStarredBundleList)(c)
	})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.JSONEq(t, `{"success": true, "data": []}`, rec.Body.String())
}

// noBadges gives no user a badge, and returns stats as the creator stats.
type noBadges struct{ stats []*model.CreatorStats }

func (b noBadges) UserBadgesWithStats(context.Context, []string) (map[string][]model.UserBadge, []*model.CreatorStats, error) {
	return nil, b.stats, nil
}
