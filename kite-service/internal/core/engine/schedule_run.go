package engine

import (
	"context"
	"errors"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
)

var (
	// ErrScheduleListenerNotFound means the listener doesn't exist, is
	// disabled, isn't a scheduled listener or hasn't been loaded yet.
	ErrScheduleListenerNotFound = errors.New("scheduled event listener not found")
	// ErrScheduleRunning means the flow is still running, from its schedule or
	// from running it now.
	ErrScheduleRunning = errors.New("scheduled event listener is already running")
)

// RunScheduleNow starts the flow of a scheduled listener in the background,
// outside of its schedule. It doesn't change when the schedule runs next or
// its last run, and like a scheduled run it doesn't start while the flow is
// still running.
func (r *WebhookRunner) RunScheduleNow(ctx context.Context, appID string, listenerID string) error {
	listener := r.engine.scheduledEventListener(appID, listenerID)
	if listener == nil || listener.schedule == nil {
		return ErrScheduleListenerNotFound
	}

	session, err := r.sessions.AppSession(ctx, appID)
	if err != nil || session == nil {
		return ErrWebhookAppOffline
	}

	running := listener.schedule.running
	if !running.CompareAndSwap(false, true) {
		return ErrScheduleRunning
	}

	go func() {
		defer running.Store(false)
		listener.HandleScheduledRun(session, time.Now().UTC())
	}()
	return nil
}

func (e *Engine) scheduledEventListener(appID string, listenerID string) *EventListener {
	e.RLock()
	app := e.apps[appID]
	e.RUnlock()

	if app == nil {
		return nil
	}
	return app.scheduledEventListener(listenerID)
}

func (a *App) scheduledEventListener(listenerID string) *EventListener {
	a.RLock()
	defer a.RUnlock()

	listener, ok := a.listeners[listenerID]
	if !ok || listener.listener.Source != model.EventSourceSchedule {
		return nil
	}
	return listener
}
