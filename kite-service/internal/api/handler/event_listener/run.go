package eventlistener

import (
	"errors"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/core/engine"
	"github.com/kitecloud/kite/kite-service/internal/model"
)

// HandleEventListenerRun runs a scheduled task now, outside of its schedule.
// It costs credits like a scheduled run.
func (h *EventListenerHandler) HandleEventListenerRun(c *handler.Context) (*wire.EventListenerRunResponse, error) {
	if c.EventListener.Source != model.EventSourceSchedule {
		return nil, handler.ErrBadRequest("invalid_source", "Only scheduled tasks can be run now")
	}
	if !c.EventListener.Enabled {
		return nil, handler.ErrBadRequest("event_listener_disabled", "Enable the scheduled task to run it")
	}

	err := h.webhookRunner.RunScheduleNow(c.Context(), c.App.ID, c.EventListener.ID)
	if err != nil {
		switch {
		case errors.Is(err, engine.ErrScheduleListenerNotFound):
			// Saved changes take a moment to reach the engine.
			return nil, handler.ErrConflict("event_listener_not_loaded", "The scheduled task isn't loaded yet. If you just saved or enabled it, try again in a minute")
		case errors.Is(err, engine.ErrWebhookAppOffline):
			return nil, handler.ErrServiceUnavailable("app_offline", "The app is offline, start it to run the scheduled task")
		case errors.Is(err, engine.ErrScheduleRunning):
			return nil, handler.ErrConflict("event_listener_running", "The scheduled task is still running, try again once it's done")
		}
		return nil, handler.ErrInternal("failed to run scheduled task")
	}

	return &wire.EventListenerRunResponse{}, nil
}
