package engine

import (
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/diamondburned/arikawa/v3/utils/ws"
	"github.com/kitecloud/kite/kite-service/pkg/auditlog"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
)

type InteractionData struct {
	interaction *discord.InteractionEvent
}

func (d *InteractionData) Interaction() *discord.InteractionEvent {
	return d.interaction
}

func (d *InteractionData) UserID() discord.UserID {
	return d.interaction.SenderID()
}

func (d *InteractionData) GuildID() discord.GuildID {
	return d.interaction.GuildID
}

func (d *InteractionData) ChannelID() discord.ChannelID {
	return d.interaction.ChannelID
}

// MessageID is only set for component interactions (e.g. a button click),
// where it's the message the component is attached to. Command interactions
// have no associated message.
func (d *InteractionData) MessageID() discord.MessageID {
	if d.interaction.Message != nil {
		return d.interaction.Message.ID
	}
	return 0
}

func (d *InteractionData) CommandData() *discord.CommandInteraction {
	data, _ := d.interaction.Data.(*discord.CommandInteraction)
	return data
}

func (d *InteractionData) MessageComponentData() discord.ComponentInteraction {
	data, _ := d.interaction.Data.(discord.ComponentInteraction)
	return data
}

func (d *InteractionData) Event() ws.Event {
	return nil
}

// EventGuildID is the server an event happened in, or zero for events outside
// of one, like DMs. The Kite bot sends each event to the app of its server.
func EventGuildID(event gateway.Event) discord.GuildID {
	if e, ok := event.(*gateway.InteractionCreateEvent); ok {
		return e.GuildID
	}
	return (&EventData{event: event}).GuildID()
}

type EventData struct {
	event ws.Event
}

func (d *EventData) Interaction() *discord.InteractionEvent {
	return nil
}

func (d *EventData) UserID() discord.UserID {
	switch data := d.event.(type) {
	case *gateway.MessageCreateEvent:
		return data.Author.ID
	case *gateway.MessageUpdateEvent:
		return data.Author.ID
	case *gateway.GuildMemberAddEvent:
		return data.User.ID
	case *gateway.GuildMemberRemoveEvent:
		return data.User.ID
	case *gateway.GuildMemberUpdateEvent:
		return data.User.ID
	case *guildevent.BoostRemove:
		// The member who stopped boosting.
		return data.User.ID
	case *gateway.MessageReactionAddEvent:
		return data.UserID
	case *gateway.MessageReactionRemoveEvent:
		return data.UserID
	case *gateway.GuildAuditLogEntryCreateEvent:
		return data.UserID
	case *gateway.VoiceStateUpdateEvent:
		return data.UserID
	case *guildevent.VoiceStateUpdate:
		return data.UserID
	case *guildevent.AutoModAction:
		// Whoever wrote what AutoMod acted on.
		return data.UserID
	case *guildevent.MessageDelete:
		// The author, if the bot saw the message.
		if data.Message != nil {
			return data.Message.Author.ID
		}
	}
	return 0
}

func (d *EventData) GuildID() discord.GuildID {
	switch data := d.event.(type) {
	case *gateway.MessageCreateEvent:
		return data.GuildID
	case *gateway.MessageDeleteEvent:
		return data.GuildID
	case *gateway.MessageUpdateEvent:
		return data.GuildID
	case *guildevent.MessageEdit:
		return data.GuildID
	case *gateway.GuildMemberAddEvent:
		return data.GuildID
	case *gateway.GuildMemberRemoveEvent:
		return data.GuildID
	case *gateway.GuildMemberUpdateEvent:
		return data.GuildID
	case *guildevent.BoostRemove:
		return data.GuildID
	case *gateway.MessageReactionAddEvent:
		return data.GuildID
	case *gateway.MessageReactionRemoveEvent:
		return data.GuildID
	case *state.GuildJoinEvent:
		return data.ID
	case *state.GuildLeaveEvent:
		return data.ID
	case *guildevent.MessageDelete:
		return data.GuildID
	case *gateway.GuildAuditLogEntryCreateEvent:
		return data.GuildID
	case *guildevent.AutoModAction:
		return data.GuildID
	case *gateway.VoiceStateUpdateEvent:
		return data.GuildID
	case *guildevent.VoiceStateUpdate:
		return data.GuildID
	}
	return 0
}

func (d *EventData) ChannelID() discord.ChannelID {
	switch data := d.event.(type) {
	case *gateway.MessageCreateEvent:
		return data.ChannelID
	case *gateway.MessageDeleteEvent:
		return data.ChannelID
	case *gateway.MessageUpdateEvent:
		return data.ChannelID
	case *gateway.MessageReactionAddEvent:
		return data.ChannelID
	case *gateway.MessageReactionRemoveEvent:
		return data.ChannelID
	case *guildevent.MessageDelete:
		return data.ChannelID
	case *gateway.GuildAuditLogEntryCreateEvent:
		return auditlog.ChannelID(data.AuditLogEntry)
	case *guildevent.AutoModAction:
		return data.ChannelID
	case *gateway.VoiceStateUpdateEvent:
		return data.ChannelID
	case *guildevent.VoiceStateUpdate:
		if !data.ChannelID.IsValid() && data.OldChannelID.IsValid() {
			return data.OldChannelID
		}
		return data.ChannelID
	}
	return 0
}

func (d *EventData) MessageID() discord.MessageID {
	switch data := d.event.(type) {
	case *gateway.MessageCreateEvent:
		return data.ID
	case *gateway.MessageUpdateEvent:
		return data.ID
	case *gateway.MessageDeleteEvent:
		return data.ID
	case *guildevent.MessageDelete:
		return data.ID
	case *gateway.MessageReactionAddEvent:
		return data.MessageID
	case *gateway.MessageReactionRemoveEvent:
		return data.MessageID
	case *guildevent.AutoModAction:
		// Zero when AutoMod blocked the message.
		return data.MessageID
	}
	return 0
}

func (d *EventData) CommandData() *discord.CommandInteraction {
	return nil
}

func (d *EventData) MessageComponentData() discord.ComponentInteraction {
	return nil
}

func (d *EventData) Event() ws.Event {
	return d.event
}
