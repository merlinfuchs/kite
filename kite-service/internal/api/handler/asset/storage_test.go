package asset

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
)

type fakeAssetStore struct {
	// Methods the tests don't use panic.
	store.AssetStore

	used         int64
	created      bool
	deletedAppID string
	deletedID    string
	deleteErr    error
}

func (f *fakeAssetStore) AssetStorageByApp(ctx context.Context, appID string) (int64, error) {
	return f.used, nil
}

func (f *fakeAssetStore) CreateAsset(ctx context.Context, asset *model.Asset) (*model.Asset, error) {
	f.created = true
	return asset, nil
}

func (f *fakeAssetStore) DeleteAssetByApp(ctx context.Context, appID string, id string) error {
	f.deletedAppID = appID
	f.deletedID = id
	return f.deleteErr
}

// uploadWithFeatures sends a 100 byte file to the handler with the given plan
// features and returns the status and the error code.
func uploadWithFeatures(t *testing.T, h *AssetHandler, features model.Features) (int, string) {
	t.Helper()

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("file", "image.png")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(bytes.Repeat([]byte("a"), 100))
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	handler.APIHandler(func(c *handler.Context) error {
		c.App = &model.App{ID: "app"}
		c.Session = &model.Session{UserID: "user"}
		c.Features = features
		return handler.Typed(h.HandleAssetCreate)(c)
	}).ServeHTTP(rec, req)

	var res struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	return rec.Code, res.Error.Code
}

func upload(t *testing.T, h *AssetHandler) (int, string) {
	t.Helper()
	return uploadWithFeatures(t, h, model.Features{})
}

func TestAssetStorageLimit(t *testing.T) {
	config := AssetHandlerConfig{MaxAssetStoragePerApp: 1000}

	full := &fakeAssetStore{used: 950}
	if status, code := upload(t, NewAssetHandler(full, config)); status != http.StatusBadRequest || code != "resource_limit" {
		t.Errorf("over the limit: got %d %q, want 400 resource_limit", status, code)
	}
	if full.created {
		t.Error("an asset was created over the limit")
	}

	planOverride := &fakeAssetStore{used: 950}
	if status, _ := uploadWithFeatures(t, NewAssetHandler(planOverride, config), model.Features{MaxAssetStorage: 2000}); status != http.StatusOK || !planOverride.created {
		t.Errorf("plan override limit: got %d, created %v, want 200 and created", status, planOverride.created)
	}

	room := &fakeAssetStore{used: 900}
	if status, _ := upload(t, NewAssetHandler(room, config)); status != http.StatusOK || !room.created {
		t.Errorf("up to the limit: got %d, created %v, want 200 and created", status, room.created)
	}

	unlimited := &fakeAssetStore{used: 1 << 40}
	if status, _ := upload(t, NewAssetHandler(unlimited, AssetHandlerConfig{})); status != http.StatusOK || !unlimited.created {
		t.Errorf("no limit: got %d, created %v, want 200 and created", status, unlimited.created)
	}
}

func TestHandleAssetDelete(t *testing.T) {
	storeMock := &fakeAssetStore{}
	h := NewAssetHandler(storeMock, AssetHandlerConfig{})

	req := httptest.NewRequest(http.MethodDelete, "/asset-1", nil)
	req.SetPathValue("assetID", "asset-1")
	rec := httptest.NewRecorder()
	handler.APIHandler(func(c *handler.Context) error {
		c.App = &model.App{ID: "app-1"}
		return handler.Typed(h.HandleAssetDelete)(c)
	}).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("delete status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if storeMock.deletedAppID != "app-1" || storeMock.deletedID != "asset-1" {
		t.Errorf("DeleteAssetByApp called with (%q, %q), want (app-1, asset-1)", storeMock.deletedAppID, storeMock.deletedID)
	}

	missing := &fakeAssetStore{deleteErr: store.ErrNotFound}
	hm := NewAssetHandler(missing, AssetHandlerConfig{})
	req2 := httptest.NewRequest(http.MethodDelete, "/missing", nil)
	req2.SetPathValue("assetID", "missing")
	rec2 := httptest.NewRecorder()
	handler.APIHandler(func(c *handler.Context) error {
		c.App = &model.App{ID: "app-1"}
		return handler.Typed(hm.HandleAssetDelete)(c)
	}).ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusNotFound {
		t.Errorf("missing delete status = %d, want 404", rec2.Code)
	}
}
