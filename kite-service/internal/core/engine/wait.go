package engine

import (
	"context"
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
	// maxWaitsPerEvent bounds how many waiting flows one message or reaction
	// continues.
	maxWaitsPerEvent = 25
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

	// An app that wasn't looked up yet is, which finds this wait too.
	tracked, ok := t.apps[appID]
	if !ok {
		return
	}
	if until.After(tracked.until) {
		tracked.until = until
	}
	t.apps[appID] = tracked
}

// Active reports whether the app may have flows that wait at now.
func (t *WaitTracker) Active(ctx context.Context, appID string, now time.Time) bool {
	if t == nil || t.store == nil {
		return false
	}

	t.mu.Lock()
	tracked, ok := t.apps[appID]
	t.mu.Unlock()

	if ok && (now.Before(tracked.until) || now.Sub(tracked.checkedAt) < waitRecheckInterval) {
		return now.Before(tracked.until)
	}

	until, err := t.store.LatestWaitUntil(ctx, appID)
	if err != nil {
		slog.Error(
			"Failed to look up waiting flows",
			slog.String("app_id", appID),
			slog.String("error", err.Error()),
		)
		return false
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	tracked = t.apps[appID]
	if until.Time.After(tracked.until) {
		tracked.until = until.Time
	}
	tracked.checkedAt = now
	t.apps[appID] = tracked
	return now.Before(tracked.until)
}

// waitReply is a message or reaction that waiting flows may continue with.
type waitReply struct {
	waitType  flow.WaitType
	channelID discord.ChannelID
	userID    discord.UserID
	messageID discord.MessageID
	// isBot is set for bots and webhooks, which only continue flows that
	// wait for them by ID.
	isBot  bool
	result thing.Thing
	// receivedAt is when the event came in. Only waits that started before
	// it count, otherwise a quick answer to the previous question would also
	// answer the next one, which the flow asks right after it.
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
			result:     thing.NewDiscordMessage(e.Message),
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
			result:     flow.NewReactionResult(e.UserID, e.ChannelID, e.MessageID, e.Emoji),
			receivedAt: receivedAt,
		}, true
	}
	return waitReply{}, false
}

// matches reports whether the waiting flow continues with the reply.
func (r waitReply) matches(resumePoint *model.ResumePoint) bool {
	if r.receivedAt.Before(resumePoint.CreatedAt) {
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

// resumeWaitingFlows continues the flows of the app that wait for the message
// or reaction of the event.
func (a *App) resumeWaitingFlows(session *state.State, event gateway.Event, botID discord.UserID, receivedAt time.Time) {
	reply, ok := waitReplyOf(event, botID, receivedAt)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	now := time.Now().UTC()
	if !a.env.Waits.Active(ctx, a.id, now) {
		return
	}

	resumePoints, err := a.env.ResumePointStore.WaitingResumePoints(ctx, a.id, reply.channelID.String(), string(reply.waitType), now, maxWaitsPerEvent)
	if err != nil {
		slog.Error(
			"Failed to get waiting resume points",
			slog.String("app_id", a.id),
			slog.String("error", err.Error()),
		)
		return
	}

	for _, resumePoint := range resumePoints {
		if reply.matches(resumePoint) {
			go a.resumeFlowWithReply(resumePoint, session, reply.result)
		}
	}
}
