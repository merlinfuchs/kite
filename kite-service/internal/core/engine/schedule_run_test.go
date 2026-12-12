package engine

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
)

func TestRunScheduleNowRunsFlow(t *testing.T) {
	listeners := &fakeScheduleListenerStore{
		lastRuns:  make(map[string]time.Time),
		listeners: []*model.EventListener{scheduledListener("0 0 1 1 *")},
	}
	logs := &fakeLogStore{entries: make(chan model.LogEntry, 1)}

	e := newScheduleTestEngine(listeners, logs)
	e.populate(context.Background())

	r := e.WebhookRunner(fakeSessions{})
	if err := r.RunScheduleNow(context.Background(), "app", "listener"); err != nil {
		t.Fatal(err)
	}

	select {
	case entry := <-logs.entries:
		if !strings.HasPrefix(entry.Message, "ran at ") {
			t.Fatalf("log message = %q", entry.Message)
		}
		if entry.EventListenerID.String != "listener" {
			t.Fatalf("log not attributed to the listener: %+v", entry)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("scheduled flow didn't run")
	}

	// Running it now isn't a run of the schedule.
	listener := e.scheduledEventListener("app", "listener")
	listener.schedule.Lock()
	lastRun := listener.schedule.lastRun
	listener.schedule.Unlock()
	if !lastRun.IsZero() {
		t.Fatalf("last run = %s, want none", lastRun)
	}
}

func TestRunScheduleNowOnlyRunsScheduledListeners(t *testing.T) {
	listeners := &fakeScheduleListenerStore{
		lastRuns:  make(map[string]time.Time),
		listeners: []*model.EventListener{webhookListener()},
	}
	logs := &fakeLogStore{entries: make(chan model.LogEntry, 1)}

	e := newScheduleTestEngine(listeners, logs)
	e.populate(context.Background())

	r := e.WebhookRunner(fakeSessions{})

	err := r.RunScheduleNow(context.Background(), "app", "listener")
	if !errors.Is(err, ErrScheduleListenerNotFound) {
		t.Fatalf("err = %v, want ErrScheduleListenerNotFound", err)
	}
	err = r.RunScheduleNow(context.Background(), "other", "listener")
	if !errors.Is(err, ErrScheduleListenerNotFound) {
		t.Fatalf("err = %v, want ErrScheduleListenerNotFound", err)
	}
}

func TestRunScheduleNowNeedsSession(t *testing.T) {
	listeners := &fakeScheduleListenerStore{
		lastRuns:  make(map[string]time.Time),
		listeners: []*model.EventListener{scheduledListener("0 0 1 1 *")},
	}
	logs := &fakeLogStore{entries: make(chan model.LogEntry, 1)}

	e := newScheduleTestEngine(listeners, logs)
	e.populate(context.Background())

	r := e.WebhookRunner(&flakySessions{})

	err := r.RunScheduleNow(context.Background(), "app", "listener")
	if !errors.Is(err, ErrWebhookAppOffline) {
		t.Fatalf("err = %v, want ErrWebhookAppOffline", err)
	}
}

func TestRunScheduleNowWaitsForRunningFlow(t *testing.T) {
	listeners := &fakeScheduleListenerStore{
		lastRuns:  make(map[string]time.Time),
		listeners: []*model.EventListener{scheduledListener("0 0 1 1 *")},
	}
	logs := &fakeLogStore{entries: make(chan model.LogEntry, 1)}

	e := newScheduleTestEngine(listeners, logs)
	e.populate(context.Background())

	// A scheduled run is still going.
	e.scheduledEventListener("app", "listener").schedule.running.Store(true)

	r := e.WebhookRunner(fakeSessions{})
	err := r.RunScheduleNow(context.Background(), "app", "listener")
	if !errors.Is(err, ErrScheduleRunning) {
		t.Fatalf("err = %v, want ErrScheduleRunning", err)
	}
}
