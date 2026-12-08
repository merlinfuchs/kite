package engine

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"gopkg.in/guregu/null.v4"
)

type fakeWaitStore struct {
	fakeTimerStore

	lookups int
}

func (f *fakeWaitStore) WaitChannels(ctx context.Context, now time.Time) ([]store.WaitChannel, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	var res []store.WaitChannel
	for _, rp := range f.timers {
		if rp.WaitChannelID.Valid && rp.WaitUntil.Time.After(now) {
			res = append(res, store.WaitChannel{AppID: rp.AppID, ChannelID: rp.WaitChannelID.String, Until: rp.WaitUntil.Time})
		}
	}
	return res, nil
}

// WaitingResumePoints filters like the query, without the message and order
// checks, which the database test covers.
func (f *fakeWaitStore) WaitingResumePoints(ctx context.Context, appID string, reply store.WaitReply, now time.Time, limit int) ([]*model.ResumePoint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	var res []*model.ResumePoint
	for _, rp := range f.timers {
		if rp.WaitChannelID.String != reply.ChannelID || rp.WaitType.String != reply.Type || !rp.WaitUntil.Time.After(now) {
			continue
		}
		if rp.WaitUserID.Valid && rp.WaitUserID.String != reply.UserID || !rp.WaitUserID.Valid && reply.IsBot {
			continue
		}
		waiting := *rp
		res = append(res, &waiting)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].CreatedAt.Before(res[j].CreatedAt) })
	return res, nil
}

// waitListener is a scheduled listener that waits in channel 10 for a message
// of anyone and logs it, or logs that it timed out.
func waitListener() *model.EventListener {
	listener := scheduledListener("* * * * *")
	listener.FlowSource = flow.FlowData{
		Nodes: []flow.FlowNode{
			{ID: "entry", Type: flow.FlowNodeTypeEntryEvent, Data: flow.FlowNodeData{
				EventType:         flow.EventTypeScheduleCron,
				EventScheduleCron: "* * * * *",
				Description:       "test",
			}},
			{ID: "wait", Type: flow.FlowNodeTypeSuspendWaitMessage, Data: flow.FlowNodeData{
				WaitFrom:           flow.WaitFromAnyone,
				ChannelTarget:      "10",
				WaitTimeoutSeconds: "3600",
			}},
			{ID: "replied", Type: flow.FlowNodeTypeActionLog, Data: flow.FlowNodeData{
				LogLevel:   provider.LogLevelInfo,
				LogMessage: "got {{result('wait').content}}",
			}},
			{ID: "timeout", Type: flow.FlowNodeTypeActionLog, Data: flow.FlowNodeData{
				LogLevel:   provider.LogLevelInfo,
				LogMessage: "timed out",
			}},
		},
		Edges: []flow.FlowEdge{
			{Source: "entry", Target: "wait"},
			{Source: "wait", Target: "replied"},
			{Source: "wait", Target: "timeout", SourceHandle: null.StringFrom("timeout")},
		},
	}
	return listener
}

// startWaitingFlow runs the wait listener until it waits.
func startWaitingFlow(t *testing.T) (*Engine, *scheduler, *fakeWaitStore, *fakeLogStore) {
	t.Helper()

	listeners := &fakeScheduleListenerStore{
		lastRuns:  make(map[string]time.Time),
		listeners: []*model.EventListener{waitListener()},
	}
	logs := &fakeLogStore{entries: make(chan model.LogEntry, 4)}
	waits := &fakeWaitStore{}

	e := newScheduleTestEngine(listeners, logs)
	e.env.ResumePointStore = waits
	e.env.Waits = NewWaitTracker(waits)
	e.populate(context.Background())

	s := newTestScheduler(e, fakeSessions{})
	ctx := context.Background()
	s.tick(ctx, at(12, 0, 30))
	s.tick(ctx, at(12, 1, 0))

	deadline := time.Now().Add(5 * time.Second)
	for waits.pending() != 1 {
		if time.Now().After(deadline) {
			t.Fatal("flow didn't start waiting")
		}
		time.Sleep(10 * time.Millisecond)
	}

	rp := waits.timers[0]
	if rp.Type != model.ResumePointTypeWait || rp.WaitChannelID.String != "10" || rp.WaitUserID.Valid || rp.WaitType.String != string(flow.WaitTypeMessage) {
		t.Fatalf("unexpected wait: %+v", rp)
	}
	return e, s, waits, logs
}

func messageEvent(channelID discord.ChannelID, author discord.User, content string) *gateway.MessageCreateEvent {
	return &gateway.MessageCreateEvent{Message: discord.Message{
		ID:        1,
		ChannelID: channelID,
		Author:    author,
		Content:   content,
	}}
}

func TestWaitingFlowContinuesWithMessage(t *testing.T) {
	e, _, waits, logs := startWaitingFlow(t)
	app := e.appForID("app")
	session, _ := fakeSessions{}.AppSession(context.Background(), "app")

	// Other channels, bots and the bot itself don't count.
	app.HandleEvent("app", session, messageEvent(11, discord.User{ID: 5}, "wrong channel"))
	app.HandleEvent("app", session, messageEvent(10, discord.User{ID: 6, Bot: true}, "a bot"))
	time.Sleep(100 * time.Millisecond)
	if waits.pending() != 1 {
		t.Fatal("flow continued with a message it doesn't wait for")
	}

	app.HandleEvent("app", session, messageEvent(10, discord.User{ID: 5}, "hello"))

	select {
	case entry := <-logs.entries:
		if entry.Message != "got hello" {
			t.Fatalf("log message = %q", entry.Message)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("flow didn't continue with the message")
	}

	deadline := time.Now().Add(5 * time.Second)
	for waits.pending() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("wait wasn't deleted")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestWaitingFlowTimesOut(t *testing.T) {
	_, s, waits, logs := startWaitingFlow(t)

	s.resumeTimers(context.Background(), time.Now().UTC().Add(time.Hour+time.Minute))

	select {
	case entry := <-logs.entries:
		if entry.Message != "timed out" {
			t.Fatalf("log message = %q", entry.Message)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("flow didn't time out")
	}

	if waits.pending() != 0 {
		t.Fatal("wait wasn't deleted after timing out")
	}
}

func TestWaitTracker(t *testing.T) {
	waits := &fakeWaitStore{}
	tracker := NewWaitTracker(waits)
	now := time.Now().UTC()

	if tracker.Waiting("app", 10, now) {
		t.Fatal("channel without waits is waiting")
	}
	tracker.Add("app", 10, now.Add(time.Minute))
	if !tracker.Waiting("app", 10, now) {
		t.Fatal("channel with a new wait isn't waiting")
	}
	if tracker.Waiting("app", 11, now) || tracker.Waiting("other", 10, now) {
		t.Fatal("another channel is waiting")
	}
	if tracker.Waiting("app", 10, now.Add(2*time.Minute)) {
		t.Fatal("channel is waiting after its wait is over")
	}

	// The wait was answered, so its row is gone, and another process stored
	// one in channel 12.
	waits.timers = []*model.ResumePoint{{
		ID:            "other",
		AppID:         "app",
		WaitChannelID: null.StringFrom("12"),
		WaitUntil:     null.TimeFrom(now.Add(time.Hour)),
	}}
	tracker.refresh(context.Background(), now)
	if tracker.Waiting("app", 10, now) {
		t.Fatal("channel is still waiting after its wait was answered")
	}
	if !tracker.Waiting("app", 12, now) {
		t.Fatal("wait of another process wasn't loaded")
	}
}

// racingWaitStore stores a wait while a refresh runs, after the refresh
// already missed it.
type racingWaitStore struct {
	fakeWaitStore
	during func()
}

func (f *racingWaitStore) WaitChannels(ctx context.Context, now time.Time) ([]store.WaitChannel, error) {
	res, err := f.fakeWaitStore.WaitChannels(ctx, now)
	if f.during != nil {
		f.during()
		f.during = nil
	}
	return res, err
}

func TestWaitTrackerKeepsWaitsAddedDuringRefresh(t *testing.T) {
	waits := &racingWaitStore{}
	tracker := NewWaitTracker(waits)
	now := time.Now().UTC()

	waits.during = func() { tracker.Add("app", 10, now.Add(time.Minute)) }
	tracker.refresh(context.Background(), now)
	if !tracker.Waiting("app", 10, now) {
		t.Fatal("wait added during the refresh was lost")
	}
}

// Messages in channels without waits aren't queued at all.
func TestQueueWaitReplySkipsChannelsWithoutWaits(t *testing.T) {
	waits := &fakeWaitStore{}
	tracker := NewWaitTracker(waits)
	now := time.Now().UTC()
	app := &App{id: "app", env: Env{Waits: tracker, ResumePointStore: waits}}

	tracker.Add("app", 10, now.Add(time.Minute))
	app.queueWaitReply(nil, messageEvent(11, discord.User{ID: 5}, "hi"), 1, now)
	app.waitReplies.mu.Lock()
	queued := len(app.waitReplies.pending) > 0 || app.waitReplies.running
	app.waitReplies.mu.Unlock()
	if queued {
		t.Fatal("message in a channel without waits was queued")
	}
}

func TestWaitReplyOf(t *testing.T) {
	reaction := &gateway.MessageReactionAddEvent{UserID: 5, ChannelID: 10, MessageID: 20, Emoji: discord.Emoji{Name: "✅"}}
	received := time.Now().UTC()
	reply, ok := waitReplyOf(reaction, 1, received)
	if !ok {
		t.Fatal("reaction isn't a reply")
	}
	if got := reply.result().Object()["emoji"].String(); got != "✅" {
		t.Fatalf("emoji = %q", got)
	}

	if _, ok := waitReplyOf(&gateway.MessageReactionAddEvent{UserID: 1, ChannelID: 10}, 1, received); ok {
		t.Error("the bot's own reaction is a reply")
	}
}

// waitForPending waits until the store has n waiting flows.
func waitForPending(t *testing.T, waits *fakeWaitStore, n int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for waits.pending() != n {
		if time.Now().After(deadline) {
			t.Fatalf("%d flows wait, want %d", waits.pending(), n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func nextLog(t *testing.T, logs *fakeLogStore) string {
	t.Helper()
	select {
	case entry := <-logs.entries:
		return entry.Message
	case <-time.After(5 * time.Second):
		t.Fatal("flow didn't log")
		return ""
	}
}

// The first of two quick messages is the answer, also when both come in
// before either is matched.
func TestWaitingFlowContinuesWithFirstMessage(t *testing.T) {
	e, _, waits, logs := startWaitingFlow(t)
	app := e.appForID("app")
	session, _ := fakeSessions{}.AppSession(context.Background(), "app")

	first := messageEvent(10, discord.User{ID: 5}, "first")
	second := messageEvent(10, discord.User{ID: 5}, "second")
	second.ID = 2
	app.HandleEvent("app", session, first)
	app.HandleEvent("app", session, second)

	if msg := nextLog(t, logs); msg != "got first" {
		t.Fatalf("log message = %q", msg)
	}
	waitForPending(t, waits, 0)
	select {
	case entry := <-logs.entries:
		t.Fatalf("flow continued twice, also with %q", entry.Message)
	case <-time.After(200 * time.Millisecond):
	}
}

// A listener that waits twice at once continues once per message, the run
// that waited longest first.
func TestWaitingFlowContinuesOncePerMessage(t *testing.T) {
	e, s, waits, logs := startWaitingFlow(t)
	s.tick(context.Background(), at(12, 2, 0))
	waitForPending(t, waits, 2)

	app := e.appForID("app")
	session, _ := fakeSessions{}.AppSession(context.Background(), "app")
	app.HandleEvent("app", session, messageEvent(10, discord.User{ID: 5}, "hello"))

	if msg := nextLog(t, logs); msg != "got hello" {
		t.Fatalf("log message = %q", msg)
	}
	waitForPending(t, waits, 1)
	time.Sleep(100 * time.Millisecond)
	if waits.pending() != 1 {
		t.Fatal("one message continued both runs")
	}

	again := messageEvent(10, discord.User{ID: 5}, "again")
	again.ID = 2
	app.HandleEvent("app", session, again)
	if msg := nextLog(t, logs); msg != "got again" {
		t.Fatalf("log message = %q", msg)
	}
	waitForPending(t, waits, 0)
}
