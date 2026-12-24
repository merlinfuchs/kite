package engine

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/diamondburned/arikawa/v3/utils/ws"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
	"github.com/kitecloud/kite/kite-service/pkg/schedule"
	"gopkg.in/guregu/null.v4"
)

type EventListener struct {
	listener *model.EventListener
	flow     *flow.CompiledFlowNode
	env      Env

	// schedule is only set for scheduled listeners.
	schedule *listenerSchedule
	// usesInvites is set for Member Join listeners whose flow reads the
	// invite the member joined with.
	usesInvites bool
}

// NewEventListener compiles a listener. catchUp lets a scheduled listener run
// the latest occurrence it missed while the engine was down.
func NewEventListener(
	listener *model.EventListener,
	env Env,
	catchUp bool,
) (*EventListener, error) {
	flow, err := flow.CompileEventListener(listener.FlowSource)
	if err != nil {
		slog.Error(
			"Failed to compile event listener flow",
			slog.String("app_id", listener.AppID),
			slog.String("event_listener_id", listener.ID),
			slog.String("error", err.Error()),
		)
		return nil, fmt.Errorf("failed to compile event listener flow: %w", err)
	}

	res := &EventListener{
		listener:    listener,
		flow:        flow,
		env:         env,
		usesInvites: usesInvitePlaceholders(listener),
	}

	if listener.Source == model.EventSourceSchedule {
		res.schedule, err = newListenerSchedule(flow.EventScheduleCron(), listener.LastRunAt, catchUp)
		if err != nil {
			slog.Error(
				"Failed to parse event listener schedule",
				slog.String("app_id", listener.AppID),
				slog.String("event_listener_id", listener.ID),
				slog.String("error", err.Error()),
			)
			return nil, fmt.Errorf("failed to parse event listener schedule: %w", err)
		}
	}

	return res, nil
}

// entityLinks attributes runs of the listener to it, and to its source.
func (l *EventListener) entityLinks() entityLinks {
	return entityLinks{
		EventListenerID: null.NewString(l.listener.ID, true),
		EventSource:     l.listener.Source,
	}
}

func (l *EventListener) HandleScheduledRun(session *state.State, occurrence time.Time) {
	l.env.executeFlowEvent(
		context.Background(),
		l.listener.AppID,
		l.flow,
		session,
		&schedule.Event{Time: occurrence},
		l.entityLinks(),
		nil,
	)
}

// eventTypes is the type of a Discord listener. Scheduled and webhook
// listeners get no Discord events.
func (l *EventListener) eventTypes() []model.EventListenerType {
	if l.listener.Source != model.EventSourceDiscord {
		return nil
	}
	return []model.EventListenerType{l.listener.Type}
}

func (l *EventListener) handleEvent(_ model.EventListenerType, session *state.State, event gateway.Event) {
	ctx := context.Background()
	if e, ok := event.(*gateway.GuildMemberAddEvent); ok && l.usesInvites {
		invite := l.env.Invites.Invite(ctx, l.listener.AppID, e.GuildID, e.User.ID)
		ctx = withInvite(ctx, invite)
	}

	// TODO: check listener specific filters as well
	l.env.executeFlowEvent(
		ctx,
		l.listener.AppID,
		l.flow,
		session,
		event,
		l.entityLinks(),
		nil,
	)
}

// ShouldHandleEvent reports whether an event listener runs for an event, for
// test runs. botID is the app's own user.
func ShouldHandleEvent(listener *model.EventListener, e ws.Event, botID discord.UserID) bool {
	if listener.Source != model.EventSourceDiscord {
		return true
	}
	return shouldHandleEvent(listener.Type, e, botID)
}

// shouldHandleEvent reports whether handlers of eventType run for an event.
// botID is the app's own user, zero if unknown.
func shouldHandleEvent(eventType model.EventListenerType, e ws.Event, botID discord.UserID) bool {
	switch d := e.(type) {
	case *gateway.MessageCreateEvent:
		if eventType == model.EventListenerTypeDiscordGuildBoost {
			return isBoostMessage(d.Message)
		}
		// TODO?: It would be better if we check if the author is specifically the current app
		return !d.Author.Bot
	case *gateway.MessageUpdateEvent:
		return !d.Author.Bot
	case *gateway.GuildMemberAddEvent:
		return true
	case *gateway.GuildMemberRemoveEvent:
		return true
	case *gateway.MessageReactionAddEvent:
		// Ignore the app's own reactions, or a flow that adds a reaction
		// would trigger itself. Reactions of other bots still go through,
		// since the remove event can't tell who is a bot without an API call.
		return d.UserID != botID
	case *gateway.MessageReactionRemoveEvent:
		// Same for removals, e.g. a flow removing its own reaction.
		return d.UserID != botID
	// arikawa derives these from GUILD_CREATE and GUILD_DELETE, leaving out
	// guilds that load on connect or recover from an outage.
	case *state.GuildJoinEvent:
		return true
	case *state.GuildLeaveEvent:
		return true
	case *gateway.GuildAuditLogEntryCreateEvent:
		// Ignore the app's own actions, or a flow that logs channel updates
		// by editing a channel would trigger itself.
		return d.UserID != botID
	case *gateway.VoiceStateUpdateEvent:
		return d.UserID != botID
	case *guildevent.VoiceStateUpdate:
		return d.UserID != botID
	// Kite's own events derived from Discord's. Discord's MESSAGE_DELETE
	// never gets here, see listenersForEvent.
	case guildevent.Event:
		return true
	}

	return false
}

// isBoostMessage reports whether a message is the system message Discord posts
// when a member boosts the server. The author is the member who boosted. A
// boost that takes the server to a new level gets one of the tier types
// instead of the plain one.
func isBoostMessage(msg discord.Message) bool {
	switch msg.Type {
	case discord.NitroBoostMessage,
		discord.NitroTier1Message,
		discord.NitroTier2Message,
		discord.NitroTier3Message:
		return true
	}
	return false
}
