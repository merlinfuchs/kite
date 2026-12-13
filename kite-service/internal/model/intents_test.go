package model

import (
	"encoding/json"
	"testing"

	"github.com/diamondburned/arikawa/v3/gateway"
)

func TestIntentsJSON(t *testing.T) {
	var i Intents
	if err := json.Unmarshal([]byte(`["message_content","guild_messages"]`), &i); err != nil {
		t.Fatal(err)
	}
	if gateway.Intents(i) != gateway.IntentGuildMessages|gateway.IntentMessageContent {
		t.Errorf("intents = %d", i)
	}
	raw, _ := json.Marshal(i)
	if string(raw) != `["guild_messages","message_content"]` {
		t.Errorf("JSON = %s, want the names in the order of their bits", raw)
	}
	if err := json.Unmarshal([]byte(`["presence"]`), &i); err == nil {
		t.Error("unknown intent parsed")
	}
}

// Waits in the user's DMs only need the DM intents. Waits in a channel also
// need them, as the channel is a DM when the flow runs in one.
func TestWaitIntents(t *testing.T) {
	inDMs := AppGatewayRequirements{WaitsForMessages: true, WaitsForReactions: true}.Intents()
	want := Intents(gateway.IntentDirectMessages | gateway.IntentDirectMessageReactions)
	if inDMs&want != want {
		t.Errorf("waits in DMs lack DM intents: %v", inDMs)
	}
	if gateway.Intents(inDMs)&(gateway.IntentGuildMessages|gateway.IntentGuildMessageReactions) != 0 {
		t.Errorf("waits in DMs request server intents: %v", inDMs)
	}

	inChannels := AppGatewayRequirements{
		WaitsForMessages: true, WaitsForReactions: true,
		WaitsInChannelsForMessages: true, WaitsInChannelsForReactions: true,
	}.Intents()
	want |= Intents(gateway.IntentGuildMessages | gateway.IntentGuildMessageReactions)
	if inChannels&want != want {
		t.Errorf("waits in channels lack intents: %v", inChannels)
	}
}
