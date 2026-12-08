package engine

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"sync"
	"sync/atomic"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/thing"
)

const (
	// waitRefreshInterval is how often the tracker loads the channels flows
	// wait in, which forgets waits that were answered and finds the ones
	// another process stored.
	waitRefreshInterval = 15 * time.Second
	// maxWaitsPerEvent bounds how many waiting flows one message or reaction
	// is matched against.
	maxWaitsPerEvent = 25
	// maxQueuedReplies bounds the messages and reactions of an app that wait
	// to be matched against its waiting flows.
	maxQueuedReplies = 1000
)

// WaitTracker knows the channels flows wait in for a message or reaction, so
// messages and reactions in other channels aren't looked up in the database.
// It's read for every message and reaction, so reads don't lock.
type WaitTracker struct {
	store store.ResumePointStore

	// channels maps each channel to when its last wait ends. It's replaced,
	// never changed.
	channels atomic.Pointer[map[waitChannel]time.Time]

	mu sync.Mutex
	// added collects the waits stored while a refresh runs, which its result
	// may miss. It's nil when no refresh runs.
	added map[waitChannel]time.Time
}

type waitChannel struct {
	appID     string
	channelID discord.ChannelID
}

func NewWaitTracker(store store.ResumePointStore) *WaitTracker {
	t := &WaitTracker{store: store}
	t.channels.Store(&map[waitChannel]time.Time{})
	return t
}

// Add records a flow of the app that waits in the channel until until.
func (t *WaitTracker) Add(appID string, channelID discord.ChannelID, until time.Time) {
	if t == nil {
		return
	}

	key := waitChannel{appID: appID, channelID: channelID}
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.added != nil && until.After(t.added[key]) {
		t.added[key] = until
	}
	channels := *t.channels.Load()
	if until.After(channels[key]) {
		next := maps.Clone(channels)
		next[key] = until
		t.channels.Store(&next)
	}
}

// Waiting reports whether a flow of the app may wait in the channel at now.
func (t *WaitTracker) Waiting(appID string, channelID discord.ChannelID, now time.Time) bool {
	if t == nil {
		return false
	}
	until, ok := (*t.channels.Load())[waitChannel{appID: appID, channelID: channelID}]
	return ok && now.Before(until)
}

// Run refreshes the channels until ctx is done.
func (t *WaitTracker) Run(ctx context.Context) {
	ticker := time.NewTicker(waitRefreshInterval)
	defer ticker.Stop()

	for {
		t.refresh(ctx, time.Now().UTC())
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// refresh replaces the channels with the ones flows wait in at now.
func (t *WaitTracker) refresh(ctx context.Context, now time.Time) {
	t.mu.Lock()
	t.added = make(map[waitChannel]time.Time)
	t.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	waits, err := t.store.WaitChannels(ctx, now)

	t.mu.Lock()
	defer t.mu.Unlock()
	added := t.added
	t.added = nil
	if err != nil {
		// The waits added meanwhile are in the channels already.
		slog.Error("Failed to load the channels flows wait in", slog.String("error", err.Error()))
		return
	}

	channels := make(map[waitChannel]time.Time, len(waits)+len(added))
	for _, wait := range waits {
		id, err := discord.ParseSnowflake(wait.ChannelID)
		if err != nil {
			continue
		}
		channels[waitChannel{appID: wait.AppID, channelID: discord.ChannelID(id)}] = wait.Until
	}
	for key, until := range added {
		if until.After(channels[key]) {
			channels[key] = until
		}
	}
	t.channels.Store(&channels)
}

// waitReply is a message or reaction that waiting flows may continue with.
type waitReply struct {
	waitType  flow.WaitType
	channelID discord.ChannelID
	userID    discord.UserID
	messageID discord.MessageID
	// isBot is set for bots and webhooks, which only continue flows that
	// wait for them by ID.
	isBot bool
	// event is turned into the result only for a flow it continues, as most
	// messages don't continue any.
	event gateway.Event
	// receivedAt is when the event came in. Reactions only count for waits
	// that started before it, otherwise a quick answer to the previous
	// question would also answer the next one, which the flow asks right
	// after it. Messages use the wait's WaitAfterID instead, as one can come
	// in before the wait is stored and still be sent after the question.
	receivedAt time.Time
}

// waitReplyOf returns the message or reaction of an event that came in at
// receivedAt, false if it can't continue a waiting flow. botID is the app's
// own user, whose messages and reactions never count.
func waitReplyOf(event gateway.Event, botID discord.UserID, receivedAt time.Time) (waitReply, bool) {
	switch e := event.(type) {
	case *gateway.MessageCreateEvent:
		// System messages, like a member joining, aren't replies.
		if e.Type != discord.DefaultMessage && e.Type != discord.InlinedReplyMessage {
			return waitReply{}, false
		}
		if e.Author.ID == botID {
			return waitReply{}, false
		}
		return waitReply{
			waitType:   flow.WaitTypeMessage,
			channelID:  e.ChannelID,
			userID:     e.Author.ID,
			messageID:  e.ID,
			isBot:      e.Author.Bot || e.WebhookID.IsValid(),
			event:      e,
			receivedAt: receivedAt,
		}, true
	case *gateway.MessageReactionAddEvent:
		if e.UserID == botID {
			return waitReply{}, false
		}
		return waitReply{
			waitType:   flow.WaitTypeReaction,
			channelID:  e.ChannelID,
			userID:     e.UserID,
			messageID:  e.MessageID,
			isBot:      e.Member != nil && e.Member.User.Bot,
			event:      e,
			receivedAt: receivedAt,
		}, true
	}
	return waitReply{}, false
}

// result is what the flow that continues with the reply gets.
func (r waitReply) result() thing.Thing {
	switch e := r.event.(type) {
	case *gateway.MessageCreateEvent:
		return thing.NewDiscordMessage(e.Message)
	case *gateway.MessageReactionAddEvent:
		return flow.NewReactionResult(e.UserID, e.ChannelID, e.MessageID, e.Emoji)
	}
	return thing.Null
}

// waitReplyQueue holds the messages and reactions of an app until they're
// matched against its waiting flows. They're matched one at a time, in the
// order they came in, so the first answer is the one a flow continues with.
type waitReplyQueue struct {
	mu      sync.Mutex
	pending []queuedWaitReply
	running bool
	// droppedAt is when a reply was last dropped because the queue was full,
	// so a flood of them logs once a minute.
	droppedAt time.Time
}

type queuedWaitReply struct {
	session *state.State
	reply   waitReply
}

// queueWaitReply queues the message or reaction of the event for the flows
// that wait for one.
func (a *App) queueWaitReply(session *state.State, event gateway.Event, botID discord.UserID, receivedAt time.Time) {
	reply, ok := waitReplyOf(event, botID, receivedAt)
	if !ok || !a.env.Waits.Waiting(a.id, reply.channelID, receivedAt) {
		return
	}

	q := &a.waitReplies
	q.mu.Lock()
	if len(q.pending) >= maxQueuedReplies {
		logDrop := receivedAt.Sub(q.droppedAt) >= time.Minute
		if logDrop {
			q.droppedAt = receivedAt
		}
		q.mu.Unlock()
		if logDrop {
			slog.Warn("Dropping messages or reactions for waiting flows, too many are queued", slog.String("app_id", a.id))
		}
		return
	}
	q.pending = append(q.pending, queuedWaitReply{session: session, reply: reply})
	if q.running {
		q.mu.Unlock()
		return
	}
	q.running = true
	q.mu.Unlock()

	go a.matchWaitReplies()
}

// matchWaitReplies matches the queued messages and reactions until there are
// none left.
func (a *App) matchWaitReplies() {
	q := &a.waitReplies
	for {
		q.mu.Lock()
		if len(q.pending) == 0 {
			q.running = false
			q.mu.Unlock()
			return
		}
		next := q.pending[0]
		q.pending[0] = queuedWaitReply{}
		q.pending = q.pending[1:]
		q.mu.Unlock()

		a.resumeWaitingFlows(next.session, next.reply)
	}
}

// resumeWaitingFlows continues the flows of the app that wait for the message
// or reaction. Each command, event listener or message continues at most once
// per reply, the run that waited longest, so a user who runs a command twice
// answers one run at a time.
func (a *App) resumeWaitingFlows(session *state.State, reply waitReply) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resumePoints, err := a.env.ResumePointStore.WaitingResumePoints(ctx, a.id, store.WaitReply{
		Type:       string(reply.waitType),
		ChannelID:  reply.channelID.String(),
		UserID:     reply.userID.String(),
		MessageID:  reply.messageID.String(),
		IsBot:      reply.isBot,
		ReceivedAt: reply.receivedAt,
	}, time.Now().UTC(), maxWaitsPerEvent)
	if err != nil {
		slog.Error(
			"Failed to get waiting resume points",
			slog.String("app_id", a.id),
			slog.String("error", err.Error()),
		)
		return
	}

	continued := make(map[string]bool, len(resumePoints))
	var result *thing.Thing
	for _, resumePoint := range resumePoints {
		owner := waitOwner(resumePoint)
		if continued[owner] {
			continue
		}
		if result == nil {
			r := reply.result()
			result = &r
		}
		// Claimed here, in order, and run in the background.
		if run, ok := a.claimTimer(resumePoint, session, result); ok {
			continued[owner] = true
			go run()
		}
	}
}

// waitOwner is the command, event listener or flow of a message the waiting
// flow belongs to.
func waitOwner(resumePoint *model.ResumePoint) string {
	switch {
	case resumePoint.CommandID.Valid:
		return "command:" + resumePoint.CommandID.String
	case resumePoint.EventListenerID.Valid:
		return "event_listener:" + resumePoint.EventListenerID.String
	default:
		return fmt.Sprintf("message:%d:%s", resumePoint.MessageInstanceID.Int64, resumePoint.FlowSourceID.String)
	}
}
