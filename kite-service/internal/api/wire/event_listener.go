package wire

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"gopkg.in/guregu/null.v4"
)

type EventListener struct {
	ID              string               `json:"id"`
	Source          string               `json:"source"`
	Type            string               `json:"type"`
	Description     string               `json:"description"`
	Enabled         bool                 `json:"enabled"`
	AppID           string               `json:"app_id"`
	BundleInstallID null.String          `json:"bundle_install_id"`
	Folder          null.String          `json:"folder"`
	CreatorUserID   string               `json:"creator_user_id"`
	Filter          *EventListenerFilter `json:"filter"`
	FlowSource      flow.FlowData        `json:"flow_source"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
	// Version identifies the content, see BaseVersion of the update request.
	Version       string      `json:"version"`
	LastRunAt     null.Time   `json:"last_run_at"`
	WebhookSecret null.String `json:"webhook_secret"`
}

type EventListenerFilter struct{}

type EventListenerGetResponse = EventListener

type EventListenerListResponse = []*EventListener

type EventListenerCreateRequest struct {
	Source     string        `json:"source"`
	FlowSource flow.FlowData `json:"flow_source"`
	Enabled    bool          `json:"enabled"`
}

func (req EventListenerCreateRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Source, validation.Required, validation.In(string(model.EventSourceDiscord), string(model.EventSourceSchedule), string(model.EventSourceWebhook))),
		validation.Field(&req.FlowSource, validation.Required),
	)
}

type EventListenerCreateResponse = EventListener

type EventListenersImportRequest struct {
	EventListeners []EventListenerCreateRequest `json:"event_listeners"`
}

func (req EventListenersImportRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.EventListeners, validation.Required),
	)
}

type EventListenersImportResponse = []*EventListener

type EventListenerUpdateRequest struct {
	FlowSource flow.FlowData `json:"flow_source"`
	// EditorSession and BaseVersion work like in CommandUpdateRequest.
	EditorSession string `json:"editor_session,omitempty"`
	BaseVersion   string `json:"base_version,omitempty"`
}

func (req EventListenerUpdateRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.FlowSource, validation.Required),
		validation.Field(&req.EditorSession, editorSessionLength),
	)
}

type EventListenerUpdateResponse = EventListener

type EventListenerUpdateEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

func (req EventListenerUpdateEnabledRequest) Validate() error {
	return nil
}

type EventListenerUpdateEnabledResponse = EventListener

type EventListenersUpdateFolderResponse = []*EventListener

type EventListenerDeleteResponse = Empty

type EventListenerWebhookSecretRegenerateResponse = EventListener

type EventListenerWebhookResponse = Empty

type EventListenerRunResponse = Empty

func EventListenerToWire(eventListener *model.EventListener) *EventListener {
	if eventListener == nil {
		return nil
	}

	return &EventListener{
		ID:              eventListener.ID,
		Source:          string(eventListener.Source),
		Type:            string(eventListener.Type),
		Description:     eventListener.Description,
		Enabled:         eventListener.Enabled,
		AppID:           eventListener.AppID,
		BundleInstallID: eventListener.BundleInstallID,
		Folder:          eventListener.Folder,
		CreatorUserID:   eventListener.CreatorUserID,
		Filter:          (*EventListenerFilter)(eventListener.Filter),
		FlowSource:      eventListener.FlowSource,
		CreatedAt:       eventListener.CreatedAt,
		UpdatedAt:       eventListener.UpdatedAt,
		Version:         eventListener.ContentVersion,
		LastRunAt:       eventListener.LastRunAt,
		WebhookSecret:   eventListener.WebhookSecret,
	}
}
