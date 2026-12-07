package engine

import (
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
)

// The Kite bot sends each event to the app of its server, so an event without
// a guild ID never runs a flow there.
func TestEventGuildIDOfDerivedEvents(t *testing.T) {
	const guildID discord.GuildID = 1
	events := map[string]gateway.Event{
		"message edit": &guildevent.MessageEdit{MessageUpdateEvent: gateway.MessageUpdateEvent{
			Message: discord.Message{GuildID: guildID},
		}},
		"message delete": &guildevent.MessageDelete{MessageDeleteEvent: gateway.MessageDeleteEvent{GuildID: guildID}},
		"boost remove":   &guildevent.BoostRemove{GuildMemberUpdateEvent: gateway.GuildMemberUpdateEvent{GuildID: guildID}},
		"voice state update": &guildevent.VoiceStateUpdate{VoiceStateUpdateEvent: gateway.VoiceStateUpdateEvent{
			VoiceState: discord.VoiceState{GuildID: guildID},
		}},
	}
	for name, event := range events {
		if got := EventGuildID(event); got != guildID {
			t.Errorf("%s: guild ID %d, want %d", name, got, guildID)
		}
	}
}
