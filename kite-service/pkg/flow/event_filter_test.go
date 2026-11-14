package flow

import (
	"encoding/json"
	"flag"
	"os"
	"slices"
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/ws"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testBotID discord.UserID = 99

type testEventData struct {
	FlowContextData
	event ws.Event
}

func (d testEventData) Event() ws.Event { return d.event }

func filter(target EventFilterTarget, mode ComparsionMode, value string) *FlowNodeData {
	return &FlowNodeData{
		EventFilterTarget: target,
		EventFilterMode:   mode,
		EventFilterValue:  value,
	}
}

func matches(f *FlowNodeData, event ws.Event) bool {
	return eventFilterMatches(f, testEventData{event: event}, testBotID)
}

func TestEventFilterMessageContent(t *testing.T) {
	msg := &gateway.MessageCreateEvent{Message: discord.Message{Content: "!Help me"}}

	assert.False(t, matches(filter(EventFilterTypeMessageContent, ComparsionModeStartsWith, "!help"), msg))

	ignoreCase := filter(EventFilterTypeMessageContent, ComparsionModeStartsWith, "!help")
	ignoreCase.EventFilterIgnoreCase = true
	assert.True(t, matches(ignoreCase, msg))

	edited := &gateway.MessageUpdateEvent{Message: discord.Message{Content: "edited"}}
	assert.True(t, matches(filter(EventFilterTypeMessageContent, ComparsionModeEqual, "edited"), edited))
}

func TestEventFilterMessageFlags(t *testing.T) {
	plain := &gateway.MessageCreateEvent{}
	rich := &gateway.MessageCreateEvent{Message: discord.Message{
		Attachments: []discord.Attachment{{ID: 1}},
		Mentions:    []discord.GuildUser{{User: discord.User{ID: testBotID}}},
	}}

	for _, target := range []EventFilterTarget{
		EventFilterTypeMessageHasAttachment,
		EventFilterTypeMessageMentionsBot,
	} {
		yes := filter(target, ComparsionModeEqual, "")
		no := filter(target, ComparsionModeNotEqual, "")

		assert.True(t, matches(yes, rich), target)
		assert.False(t, matches(yes, plain), target)
		assert.True(t, matches(no, plain), target)
	}

	other := &gateway.MessageCreateEvent{Message: discord.Message{
		Mentions: []discord.GuildUser{{User: discord.User{ID: 5}}},
	}}
	assert.False(t, matches(filter(EventFilterTypeMessageMentionsBot, ComparsionModeEqual, ""), other))
}

func TestEventFilterRole(t *testing.T) {
	member := &discord.Member{RoleIDs: []discord.RoleID{123}}
	msg := &gateway.MessageCreateEvent{Member: member}
	reaction := &gateway.MessageReactionAddEvent{Member: member}
	dm := &gateway.MessageCreateEvent{}

	assert.True(t, matches(filter(EventFilterTypeRoleID, ComparsionModeEqual, "123"), msg))
	assert.True(t, matches(filter(EventFilterTypeRoleID, ComparsionModeEqual, "<@&123>"), reaction))
	assert.True(t, matches(filter(EventFilterTypeRoleID, ComparsionModeEqual, "123"), &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{Member: member}}))
	assert.False(t, matches(filter(EventFilterTypeRoleID, ComparsionModeNotEqual, "123"), msg))
	assert.False(t, matches(filter(EventFilterTypeRoleID, ComparsionModeEqual, "123"), dm))
	assert.True(t, matches(filter(EventFilterTypeRoleID, ComparsionModeNotEqual, "123"), dm))
}

func TestEventFilterEmoji(t *testing.T) {
	custom := &gateway.MessageReactionAddEvent{Emoji: discord.Emoji{ID: 456, Name: "kite"}}
	heart := &gateway.MessageReactionRemoveEvent{Emoji: discord.Emoji{Name: "❤️"}}

	for _, value := range []string{"456", "kite", "<:kite:456>", "<a:kite:456>"} {
		assert.True(t, matches(filter(EventFilterTypeEmoji, ComparsionModeEqual, value), custom), value)
	}
	assert.False(t, matches(filter(EventFilterTypeEmoji, ComparsionModeEqual, "👍"), custom))
	assert.True(t, matches(filter(EventFilterTypeEmoji, ComparsionModeEqual, "❤"), heart))
	assert.True(t, matches(filter(EventFilterTypeEmoji, ComparsionModeNotEqual, "👍"), heart))
}

func TestEventFilterUserIsBot(t *testing.T) {
	ignoreBots := filter(EventFilterTypeUserIsBot, ComparsionModeNotEqual, "")

	assert.False(t, matches(ignoreBots, &gateway.GuildMemberAddEvent{Member: discord.Member{User: discord.User{Bot: true}}}))
	assert.True(t, matches(ignoreBots, &gateway.GuildMemberRemoveEvent{User: discord.User{}}))
	assert.False(t, matches(ignoreBots, &gateway.MessageReactionAddEvent{Member: &discord.Member{User: discord.User{Bot: true}}}))
	assert.False(t, matches(ignoreBots, &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{Member: &discord.Member{User: discord.User{Bot: true}}}}))
}

func TestEventFilterAuditLogAction(t *testing.T) {
	ban := &gateway.GuildAuditLogEntryCreateEvent{AuditLogEntry: discord.AuditLogEntry{ActionType: discord.MemberBanAdd}, GuildID: 1}
	timeout := &gateway.GuildAuditLogEntryCreateEvent{AuditLogEntry: discord.AuditLogEntry{
		ActionType: discord.MemberUpdate,
		Changes:    []discord.AuditLogChange{{Key: "communication_disabled_until", NewValue: []byte(`"2030-01-01T00:00:00Z"`)}},
	}, GuildID: 1}

	assert.True(t, matches(filter(EventFilterTypeAuditLogAction, ComparsionModeOneOf, "member_kick, member_ban_add"), ban))
	assert.False(t, matches(filter(EventFilterTypeAuditLogAction, ComparsionModeNotOneOf, "member_kick,member_ban_add"), ban))
	assert.True(t, matches(filter(EventFilterTypeAuditLogAction, ComparsionModeOneOf, "member_timeout_add,member_timeout_remove"), timeout))
	// Timeouts are named on their own, not as member updates.
	assert.False(t, matches(filter(EventFilterTypeAuditLogAction, ComparsionModeOneOf, "member_update"), timeout))
}

func TestEventFilterVoiceStateAction(t *testing.T) {
	join := &guildevent.VoiceStateUpdate{Action: "join"}
	leave := &guildevent.VoiceStateUpdate{Action: "leave"}
	move := &guildevent.VoiceStateUpdate{Action: "move"}

	assert.True(t, matches(filter(EventFilterTypeVoiceStateAction, ComparsionModeOneOf, "join, move"), join))
	assert.True(t, matches(filter(EventFilterTypeVoiceStateAction, ComparsionModeOneOf, "join, move"), move))
	assert.False(t, matches(filter(EventFilterTypeVoiceStateAction, ComparsionModeOneOf, "join, move"), leave))
	assert.True(t, matches(filter(EventFilterTypeVoiceStateAction, ComparsionModeEqual, "leave"), leave))
	assert.False(t, matches(filter(EventFilterTypeVoiceStateAction, ComparsionModeNotEqual, "leave"), leave))

	rawJoin := &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{ChannelID: 123}}
	rawLeave := &gateway.VoiceStateUpdateEvent{VoiceState: discord.VoiceState{ChannelID: 0}}
	assert.True(t, matches(filter(EventFilterTypeVoiceStateAction, ComparsionModeEqual, "join"), rawJoin))
	assert.True(t, matches(filter(EventFilterTypeVoiceStateAction, ComparsionModeEqual, "leave"), rawLeave))
}

func TestEventFilterOneOf(t *testing.T) {
	msg := &gateway.MessageCreateEvent{Message: discord.Message{Content: "Yes"}}

	assert.True(t, matches(filter(EventFilterTypeMessageContent, ComparsionModeOneOf, "yes,Yes"), msg))
	assert.False(t, matches(filter(EventFilterTypeMessageContent, ComparsionModeNotOneOf, "no, Yes"), msg))

	ignoreCase := filter(EventFilterTypeMessageContent, ComparsionModeOneOf, "YES,no")
	ignoreCase.EventFilterIgnoreCase = true
	assert.True(t, matches(ignoreCase, msg))
}

func TestEventFilterMultipleValues(t *testing.T) {
	msg := &gateway.MessageCreateEvent{Message: discord.Message{Content: "Free Nitro at discord-gift.xyz"}}
	other := &gateway.MessageCreateEvent{Message: discord.Message{Content: "hello"}}

	contains := filter(EventFilterTypeMessageContent, ComparsionModeContains, "steamcommunity.ru")
	contains.EventFilterValues = []string{"", "discord-gift", "free nitro"}
	assert.True(t, matches(contains, msg))
	assert.False(t, matches(contains, other))

	ignoreCase := filter(EventFilterTypeMessageContent, ComparsionModeStartsWith, "!hi")
	ignoreCase.EventFilterValues = []string{"FREE"}
	ignoreCase.EventFilterIgnoreCase = true
	assert.True(t, matches(ignoreCase, msg))

	// Not equal passes only if the content is none of the values.
	notEqual := filter(EventFilterTypeMessageContent, ComparsionModeNotEqual, "hi")
	notEqual.EventFilterValues = []string{"hello"}
	assert.False(t, matches(notEqual, other))
	assert.True(t, matches(notEqual, msg))

	// An empty first value doesn't match everything.
	emptyFirst := filter(EventFilterTypeMessageContent, ComparsionModeContains, "")
	emptyFirst.EventFilterValues = []string{"nitro"}
	assert.False(t, matches(emptyFirst, other))

	// Only empty values match only empty content.
	for _, mode := range []ComparsionMode{ComparsionModeContains, ComparsionModeStartsWith, ComparsionModeEndsWith} {
		allEmpty := filter(EventFilterTypeMessageContent, mode, "")
		allEmpty.EventFilterValues = []string{"", ""}
		assert.False(t, matches(allEmpty, other), mode)
		assert.True(t, matches(allEmpty, &gateway.MessageCreateEvent{}), mode)
	}

	member := &discord.Member{RoleIDs: []discord.RoleID{123}}
	roleMsg := &gateway.MessageCreateEvent{Member: member}
	hasRole := filter(EventFilterTypeRoleID, ComparsionModeEqual, "456")
	hasRole.EventFilterValues = []string{"<@&123>"}
	assert.True(t, matches(hasRole, roleMsg))
	hasRole.EventFilterMode = ComparsionModeNotEqual
	assert.False(t, matches(hasRole, roleMsg))
}

func TestEventFilterDeletedMessage(t *testing.T) {
	seen := &guildevent.MessageDelete{
		MessageDeleteEvent: gateway.MessageDeleteEvent{ID: 1, ChannelID: 2, GuildID: 3},
		Message:            &discord.Message{ID: 1, Content: "secret"},
	}
	unseen := &guildevent.MessageDelete{MessageDeleteEvent: gateway.MessageDeleteEvent{ID: 1, ChannelID: 2, GuildID: 3}}

	assert.True(t, matches(filter(EventFilterTypeMessageContent, ComparsionModeContains, "sec"), seen))
	assert.False(t, matches(filter(EventFilterTypeMessageContent, ComparsionModeContains, "sec"), unseen))
}

func eventFlowWithFilter(eventType string, f FlowNodeData) FlowData {
	return FlowData{
		Nodes: []FlowNode{
			{ID: "entry", Type: FlowNodeTypeEntryEvent, Data: FlowNodeData{EventType: eventType}},
			{ID: "filter", Type: FlowNodeTypeOptionEventFilter, Data: f},
		},
		Edges: []FlowEdge{{ID: "e", Source: "filter", Target: "entry"}},
	}
}

func TestFilterEvent(t *testing.T) {
	entry, err := CompileEventListener(eventFlowWithFilter("guild_member_add", *filter(EventFilterTypeUserIsBot, ComparsionModeNotEqual, "")))
	require.NoError(t, err)

	bot := &gateway.GuildMemberAddEvent{Member: discord.Member{User: discord.User{Bot: true}}}
	human := &gateway.GuildMemberAddEvent{Member: discord.Member{User: discord.User{}}}
	assert.False(t, entry.FilterEvent(testEventData{event: bot}, testBotID))
	assert.True(t, entry.FilterEvent(testEventData{event: human}, testBotID))
}

func TestEventFilterGuildMemberUpdate(t *testing.T) {
	roleEntry, err := CompileEventListener(eventFlowWithFilter("guild_member_update", *filter(EventFilterTypeRoleID, ComparsionModeEqual, "123")))
	require.NoError(t, err)

	withRole := &gateway.GuildMemberUpdateEvent{User: discord.User{ID: 1}, RoleIDs: []discord.RoleID{123}}
	withoutRole := &gateway.GuildMemberUpdateEvent{User: discord.User{ID: 1}}
	assert.True(t, roleEntry.FilterEvent(testEventData{event: withRole}, testBotID))
	assert.False(t, roleEntry.FilterEvent(testEventData{event: withoutRole}, testBotID))

	botEntry, err := CompileEventListener(eventFlowWithFilter("guild_member_update", *filter(EventFilterTypeUserIsBot, ComparsionModeNotEqual, "")))
	require.NoError(t, err)

	bot := &gateway.GuildMemberUpdateEvent{User: discord.User{Bot: true}}
	human := &gateway.GuildMemberUpdateEvent{User: discord.User{Bot: false}}
	assert.False(t, botEntry.FilterEvent(testEventData{event: bot}, testBotID))
	assert.True(t, botEntry.FilterEvent(testEventData{event: human}, testBotID))
}

func TestFilterEventParameters(t *testing.T) {
	data := eventFlowWithFilter("message_create", *filter(EventFilterTypeMessageContent, ComparsionModeStartsWith, "{{ params.prefix }}help"))
	data.Parameters = []FlowParameter{{Key: "prefix", Type: FlowParameterTypeText, Value: "!"}}
	entry, err := CompileEventListener(data)
	require.NoError(t, err)

	message := func(content string) testEventData {
		return testEventData{event: &gateway.MessageCreateEvent{Message: discord.Message{Content: content}}}
	}
	assert.True(t, entry.FilterEvent(message("!help me"), testBotID))
	assert.False(t, entry.FilterEvent(message("{{ params.prefix }}help"), testBotID))
}

func TestFilterEventMultipleValuesParameters(t *testing.T) {
	f := filter(EventFilterTypeMessageContent, ComparsionModeContains, "nitro")
	f.EventFilterValues = []string{"{{ params.word }}"}
	data := eventFlowWithFilter("message_create", *f)
	data.Parameters = []FlowParameter{{Key: "word", Type: FlowParameterTypeText, Value: "scam"}}
	entry, err := CompileEventListener(data)
	require.NoError(t, err)

	message := func(content string) testEventData {
		return testEventData{event: &gateway.MessageCreateEvent{Message: discord.Message{Content: content}}}
	}
	assert.True(t, entry.FilterEvent(message("a scam link"), testBotID))
	assert.False(t, entry.FilterEvent(message("hello"), testBotID))
}

func TestValidateEventFilters(t *testing.T) {
	tests := []struct {
		name      string
		eventType string
		filter    *FlowNodeData
		wantErr   bool
	}{
		{"content on messages", "message_create", filter(EventFilterTypeMessageContent, ComparsionModeContains, "hi"), false},
		{"content on edited messages", "message_update", filter(EventFilterTypeMessageContent, ComparsionModeContains, "hi"), false},
		{"content on member joins", "guild_member_add", filter(EventFilterTypeMessageContent, ComparsionModeContains, "hi"), true},
		{"emoji on messages", "message_create", filter(EventFilterTypeEmoji, ComparsionModeEqual, "👍"), true},
		{"emoji on reactions", "message_reaction_add", filter(EventFilterTypeEmoji, ComparsionModeEqual, "👍"), false},
		{"role on removed reactions", "message_reaction_remove", filter(EventFilterTypeRoleID, ComparsionModeEqual, "1"), true},
		{"role contains", "message_create", filter(EventFilterTypeRoleID, ComparsionModeContains, "1"), true},
		{"yes or no contains", "message_create", filter(EventFilterTypeMessageHasAttachment, ComparsionModeContains, ""), true},
		{"ignore bots on joins", "guild_member_add", filter(EventFilterTypeUserIsBot, ComparsionModeNotEqual, ""), false},
		{"unknown event type", "something_new", filter(EventFilterTypeGuildID, ComparsionModeEqual, "1"), true},
		{"audit log action one of", "guild_audit_log_entry_create", filter(EventFilterTypeAuditLogAction, ComparsionModeOneOf, "member_ban_add"), false},
		{"audit log action equal", "guild_audit_log_entry_create", filter(EventFilterTypeAuditLogAction, ComparsionModeEqual, "member_ban_add"), true},
		{"audit log action on messages", "message_create", filter(EventFilterTypeAuditLogAction, ComparsionModeOneOf, "member_ban_add"), true},
		{"channels one of", "message_create", filter(EventFilterTypeChannelID, ComparsionModeOneOf, "1,2"), false},
		{"role one of", "message_create", filter(EventFilterTypeRoleID, ComparsionModeOneOf, "1,2"), true},
		{"content of deleted messages", "message_delete", filter(EventFilterTypeMessageContent, ComparsionModeContains, "hi"), false},
		{"voice state update channel", "voice_state_update", filter(EventFilterTypeChannelID, ComparsionModeEqual, "1"), false},
		{"voice state update message content", "voice_state_update", filter(EventFilterTypeMessageContent, ComparsionModeEqual, "hi"), true},
		{"content with more values", "message_create", withValues(filter(EventFilterTypeMessageContent, ComparsionModeContains, "hi"), "hey"), false},
		{"emoji with more values", "message_reaction_add", withValues(filter(EventFilterTypeEmoji, ComparsionModeEqual, "👍"), "👎"), true},
		{"yes or no with more values", "message_create", withValues(filter(EventFilterTypeUserIsBot, ComparsionModeEqual, ""), "1"), true},
		{"audit log action with more values", "guild_audit_log_entry_create", withValues(filter(EventFilterTypeAuditLogAction, ComparsionModeOneOf, "member_ban_add"), "member_kick"), true},
		{"voice action with more values", "voice_state_update", withValues(filter(EventFilterTypeVoiceStateAction, ComparsionModeOneOf, "join"), "leave"), true},
		{"too many values", "message_create", withValues(filter(EventFilterTypeMessageContent, ComparsionModeContains, "hi"), make([]string, MaxEventFilterValues)...), true},
		{"member update role", "guild_member_update", filter(EventFilterTypeRoleID, ComparsionModeEqual, "123"), false},
		{"member update message content", "guild_member_update", filter(EventFilterTypeMessageContent, ComparsionModeEqual, "hi"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := CompileEventListener(eventFlowWithFilter(tt.eventType, *tt.filter))
			require.NoError(t, err)

			err = ValidateEventFilters(entry)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func withValues(f *FlowNodeData, values ...string) *FlowNodeData {
	f.EventFilterValues = values
	return f
}

var update = flag.Bool("update", false, "update the generated files")

// The editor reads the event filter targets of each event type and the modes
// of each target from this file, run `go test ./pkg/flow -update` to update it.
const eventFilterTargetsFile = "../../../kite-web/src/lib/flow/eventFilterTargets.gen.json"

func TestEventFilterTargetsFile(t *testing.T) {
	file := struct {
		Events  map[string][]EventFilterTarget         `json:"events"`
		Modes   map[EventFilterTarget][]ComparsionMode `json:"modes"`
		Boolean []EventFilterTarget                    `json:"boolean"`
	}{Events: eventFilterTargets, Modes: map[EventFilterTarget][]ComparsionMode{}}

	for _, targets := range eventFilterTargets {
		for _, target := range targets {
			if modes := eventFilterModes(target); modes != nil {
				file.Modes[target] = modes
			}
			if isBooleanEventFilterTarget(target) && !slices.Contains(file.Boolean, target) {
				file.Boolean = append(file.Boolean, target)
			}
		}
	}
	slices.Sort(file.Boolean)

	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	checkGeneratedFile(t, eventFilterTargetsFile, append(data, '\n'))
}

// checkGeneratedFile fails if the file at path isn't data, or writes it with
// -update.
func checkGeneratedFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	current, err := os.ReadFile(path)
	if err != nil || string(current) != string(data) {
		t.Fatalf("%s is out of date, run `go test ./pkg/flow -update`", path)
	}
}
