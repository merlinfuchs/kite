package engine

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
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
	// waitRecheckInterval is how often the tracker looks up an app without
	// waiting flows again, for waits created by another process, like a
	// webhook listener that runs in the API.
	waitRecheckInterval = 15 * time.Second
	// waitRecheckIntervalIdle is that for apps whose commands and event
	// listeners have no wait blocks. Their waits are in flows of buttons,
	// which run in this process and tell the tracker, or were stored before
	// the process started, which the first lookup finds.
	waitRecheckIntervalIdle = 10 * time.Minute
	// maxWaitsPerEvent bounds how many waiting flows one message or reaction
	// is matched against.
	maxWaitsPerEvent = 25
	// maxQueuedReplies bounds the messages and reactions of an app that wait
	// to be matched against its waiting flows.
	maxQueuedReplies = 1000
)

// WaitTracker knows until when each app may have flows that wait for a
// message or reaction, so messages of apps without any don't have to be
// looked up in the database.
type WaitTracker struct {
	store store.ResumePointStore

	mu   sync.Mutex
	apps map[string]trackedWaits
}

type trackedWaits struct {
	until     time.Time
	checkedAt time.Time
}

func NewWaitTracker(store store.ResumePointStore) *WaitTracker {
	return &WaitTracker{
		store: store,
		apps:  make(map[string]trackedWaits),
	}
}

// Add records a flow of the app that waits until until.
func (t *WaitTracker) Add(appID string, until time.Time) {
	if t == nil {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	// Also for apps that weren't looked up yet, so a lookup that runs right
	// now and misses the wait can't record that the app has none.
	tracked := t.apps[appID]
	if until.After(tracked.until) {
		tracked.until = until
	}
	t.apps[appID] = tracked
}

// MaybeActive reports whether the app may have flows that wait at now, from
// what the tracker knows without looking it up. It's also true when a lookup
// is due, which Active then makes. Apps without waits skip the rest of the
// work for each message and reaction with it.
func (t *WaitTracker) MaybeActive(appID string, now time.Time, recheck time.Duration) bool {
	if t == nil || t.store == nil {
		return false
	}

	t.mu.Lock()
	tracked, ok := t.apps[appID]
	t.mu.Unlock()
	return !ok || now.Sub(tracked.checkedAt) >= recheck || now.Before(tracked.until)
}

// Active reports whether the app may have flows that wait at now. It looks
// the app up again after recheck, also while it has waiting flows, so a wait
// that was answered early doesn't keep the app looking up every message until
// its timeout.
func (t *WaitTracker) Active(ctx context.Context, appID string, now time.Time, recheck time.Duration) bool {
	if t == nil || t.store == nil {
		return false
	}

	t.mu.Lock()
	tracked, ok := t.apps[appID]
	t.mu.Unlock()

	if ok && now.Sub(tracked.checkedAt) < recheck {
		return now.Before(tracked.until)
	}

	until, err := t.store.LatestWaitUntil(ctx, appID)
	if err != nil {
		slog.Error(
			"Failed to look up waiting flows",
			slog.String("app_id", appID),
			slog.String("error", err.Error()),
		)
		return now.Before(tracked.until)
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	next := trackedWaits{until: until.Time, checkedAt: now}
	// A wait added during the lookup may be missing from its result.
	if latest := t.apps[appID]; latest.until.After(tracked.until) && latest.until.After(next.until) {
		next.until = latest.until
	}
	t.apps[appID] = next
	return now.Before(next.until)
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
	// after it. Messages use the wait's WaitAfterID instead.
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

// matches reports whether the waiting flow continues with the reply.
func (r waitReply) matches(resumePoint *model.ResumePoint) bool {
	// A message can come in before the wait is stored and still be sent after
	// the question, like while the flow adds reactions to it.
	if r.waitType == flow.WaitTypeReaction && r.receivedAt.Before(resumePoint.CreatedAt) {
		return false
	}

	if resumePoint.WaitUserID.Valid {
		if resumePoint.WaitUserID.String != r.userID.String() {
			return false
		}
	} else if r.isBot {
		return false
	}

	// Reactions have to be on the message, a message is its own ID.
	if r.waitType == flow.WaitTypeReaction && resumePoint.WaitMessageID.Valid && resumePoint.WaitMessageID.String != r.messageID.String() {
		return false
	}

	// Discord's IDs tell the order it got things in, also when the gateway
	// delivers a message only after the flow asked the next question.
	if r.waitType == flow.WaitTypeMessage && resumePoint.WaitAfterID.Valid {
		after, err := discord.ParseSnowflake(resumePoint.WaitAfterID.String)
		if err == nil && discord.Snowflake(r.messageID) <= after {
			return false
		}
	}
	return true
}

// updateHasWaitBlocks sets hasWaitBlocks from the commands and event
// listeners. Callers must hold the write lock.
func (a *App) updateHasWaitBlocks() {
	waits := func(data flow.FlowData) bool {
		for _, node := range data.Nodes {
			if node.Type == flow.FlowNodeTypeSuspendWaitMessage || node.Type == flow.FlowNodeTypeSuspendWaitReaction {
				return true
			}
		}
		return false
	}

	has := false
	for _, cmd := range a.commands {
		has = has || waits(cmd.cmd.FlowSource)
	}
	for _, listener := range a.listeners {
		has = has || waits(listener.listener.FlowSource)
	}
	a.hasWaitBlocks.Store(has)
}

// waitReplyQueue holds the messages and reactions of an app until they're
// matched against its waiting flows. They're matched one at a time, in the
// order they came in, so the first answer is the one a flow continues with.
type waitReplyQueue struct {
	mu      sync.Mutex
	pending []queuedWaitReply
	running bool
}

type queuedWaitReply struct {
	session *state.State
	reply   waitReply
}

// queueWaitReply queues the message or reaction of the event for the flows
// that wait for one.
func (a *App) queueWaitReply(session *state.State, event gateway.Event, botID discord.UserID, receivedAt time.Time) {
	if !a.env.Waits.MaybeActive(a.id, receivedAt, a.waitRecheckInterval()) {
		return
	}
	reply, ok := waitReplyOf(event, botID, receivedAt)
	if !ok {
		return
	}

	q := &a.waitReplies
	q.mu.Lock()
	if len(q.pending) >= maxQueuedReplies {
		q.mu.Unlock()
		slog.Warn("Dropping message or reaction for waiting flows, too many are queued", slog.String("app_id", a.id))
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

	now := time.Now().UTC()
	if !a.env.Waits.Active(ctx, a.id, now, a.waitRecheckInterval()) {
		return
	}

	resumePoints, err := a.env.ResumePointStore.WaitingResumePoints(ctx, a.id, store.WaitReply{
		Type:      string(reply.waitType),
		ChannelID: reply.channelID.String(),
		UserID:    reply.userID.String(),
		MessageID: reply.messageID.String(),
		IsBot:     reply.isBot,
	}, now, maxWaitsPerEvent)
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
		if continued[owner] || !reply.matches(resumePoint) {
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

// waitRecheckInterval is how often the app looks up waits it doesn't know
// about, see WaitTracker.Active.
func (a *App) waitRecheckInterval() time.Duration {
	if a.hasWaitBlocks.Load() {
		return waitRecheckInterval
	}
	return waitRecheckIntervalIdle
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
