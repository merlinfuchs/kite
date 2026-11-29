package asset

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/core/sound"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
)

type AssetHandlerConfig struct {
	APIPublicBaseURL string
	MaxAssetSize     int64
	// MaxAssetStoragePerApp is how many bytes the files of an app can take up
	// together, 0 for no limit.
	MaxAssetStoragePerApp int64
}

type AssetHandler struct {
	config     AssetHandlerConfig
	assetStore store.AssetStore
}

func NewAssetHandler(assetStore store.AssetStore, config AssetHandlerConfig) *AssetHandler {
	return &AssetHandler{
		config:     config,
		assetStore: assetStore,
	}
}

// maxUploadOverhead is the slack allowed on top of MaxAssetSize for multipart
// framing (boundaries, part headers, other fields).
const maxUploadOverhead = 1 * 1024 * 1024

// unconfiguredMaxUploadSize bounds an upload when MaxAssetSize is unset (which
// used to mean "no limit"). The body has to be bounded either way: FormFile
// parses the whole request before any size check runs, spilling past its
// in-memory budget to disk, so an unset limit would otherwise mean an unbounded
// write to the host's filesystem.
const unconfiguredMaxUploadSize = 64 * 1024 * 1024

func (h *AssetHandler) HandleAssetCreate(c *handler.Context) (*wire.AssetCreateResponse, error) {
	file, header, err := h.readUpload(c)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("could not read file: %w", err)
	}

	return h.createAsset(c, header.Filename, header.Header.Get("Content-Type"), content)
}

// HandleSoundCreate converts an uploaded audio file to a sound that Play audio
// blocks can play, and stores it as an asset.
func (h *AssetHandler) HandleSoundCreate(c *handler.Context) (*wire.AssetCreateResponse, error) {
	if !c.Features.VoiceAudio {
		return nil, handler.ErrForbidden("feature_unavailable", "Your plan doesn't include playing audio.")
	}

	file, header, err := h.readUpload(c)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	converted, err := sound.Convert(c.Context(), file)
	if err != nil {
		if errors.Is(err, sound.ErrInvalid) {
			return nil, handler.ErrBadRequest("invalid_sound", sound.ErrInvalid.Error())
		}
		if errors.Is(err, sound.ErrTooLong) {
			return nil, handler.ErrBadRequest("resource_limit", err.Error())
		}
		return nil, fmt.Errorf("failed to convert sound: %w", err)
	}

	name := strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename)) + ".ogg"
	return h.createAsset(c, name, sound.ContentType, converted)
}

func (h *AssetHandler) readUpload(c *handler.Context) (multipart.File, *multipart.FileHeader, error) {
	maxSize := int64(unconfiguredMaxUploadSize)
	if h.config.MaxAssetSize != 0 {
		maxSize = h.config.MaxAssetSize
	}
	c.LimitBody(maxSize + maxUploadOverhead)

	file, header, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, nil, handler.ErrBodyTooLarge(maxSize)
		}
		return nil, nil, handler.ErrBadRequest("invalid_form", "failed to get file from form")
	}

	if header.Size > maxSize {
		return nil, nil, handler.ErrBadRequest(
			"resource_limit",
			fmt.Sprintf("file size exceeds maximum allowed size (%d)", maxSize),
		)
	}

	return file, header, nil
}

func (h *AssetHandler) createAsset(c *handler.Context, name string, contentType string, content []byte) (*wire.AssetCreateResponse, error) {
	maxStorage := h.config.MaxAssetStoragePerApp
	if c.Features.MaxAssetStorage > 0 {
		maxStorage = c.Features.MaxAssetStorage
	}
	if maxStorage != 0 {
		used, err := h.assetStore.AssetStorageByApp(c.Context(), c.App.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get asset storage: %w", err)
		}
		if used+int64(len(content)) > maxStorage {
			return nil, handler.ErrBadRequest(
				"resource_limit",
				fmt.Sprintf("the app's files would take up more than the maximum storage of %d MB", maxStorage/1_000_000),
			)
		}
	}

	asset, err := h.assetStore.CreateAsset(c.Context(), &model.Asset{
		ID:            util.UniqueID(),
		AppID:         c.App.ID,
		CreatorUserID: c.Session.UserID,
		Name:          name,
		ContentType:   contentType,
		ContentSize:   len(content),
		ContentHash:   util.HashBytes(content),
		Content:       content,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	return wire.AssetToWire(asset, h.config.APIPublicBaseURL), nil
}

func (h *AssetHandler) HandleAssetGet(c *handler.Context) (*wire.AssetGetResponse, error) {
	asset, err := h.assetStore.Asset(c.Context(), c.Param("assetID"))
	if err != nil {
		if err == store.ErrNotFound {
			return nil, handler.ErrNotFound("asset_not_found", "asset not found")
		}
		return nil, fmt.Errorf("failed to get asset: %w", err)
	}

	if asset.AppID != c.App.ID {
		return nil, handler.ErrForbidden("missing_access", "asset does not belong to this app")
	}

	return wire.AssetToWire(asset, h.config.APIPublicBaseURL), nil
}

func (h *AssetHandler) HandleAssetDelete(c *handler.Context) (*wire.AssetDeleteResponse, error) {
	if err := h.assetStore.DeleteAssetByApp(c.Context(), c.App.ID, c.Param("assetID")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, handler.ErrNotFound("asset_not_found", "asset not found")
		}
		return nil, fmt.Errorf("failed to delete asset: %w", err)
	}

	return &wire.AssetDeleteResponse{}, nil
}

func (h *AssetHandler) HandleAssetDownload(c *handler.Context) error {
	if c.Session == nil && c.Header("Referer") != "" {
		// We don't want people to use Kite as a CDN for their assets.
		// When the asset is used on an external site, the Referer header will be set and the session will be nil.
		// We have to allow unauthenticated access outside of websites to make assets work inside Discord.
		return handler.ErrUnauthorized("unauthorized", "session required")
	}

	asset, err := h.assetStore.AssetWithContent(c.Context(), c.Param("assetID"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handler.ErrNotFound("asset_not_found", "asset not found")
		}
		return fmt.Errorf("failed to get asset: %w", err)
	}

	contentType := sanitizeContentType(asset.ContentType)

	c.SetHeader("Content-Type", contentType)
	c.SetHeader("Content-Disposition", "inline")

	c.SetUntrustedContentHeaders()

	return c.Send(http.StatusOK, asset.Content)
}
