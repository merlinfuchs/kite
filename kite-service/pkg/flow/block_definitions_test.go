package flow

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/eval"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"github.com/kitecloud/kite/kite-service/pkg/thing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type blockTestProvider struct {
	provider.MockDiscordProvider

	req      provider.DiscordAPIRequest
	response string
}

func (p *blockTestProvider) APIRequest(ctx context.Context, req provider.DiscordAPIRequest) ([]byte, error) {
	p.req = req
	return []byte(p.response), nil
}

type blockTestContextData struct {
	TestContextData
}

func (d *blockTestContextData) GuildID() discord.GuildID {
	return 5
}

func (d *blockTestContextData) ChannelID() discord.ChannelID {
	return 6
}

func executeBlock(t *testing.T, p provider.DiscordProvider, nodeType FlowNodeType, dataJSON string) (*FlowContext, error) {
	var data FlowNodeData
	require.NoError(t, json.Unmarshal([]byte(dataJSON), &data))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	c := NewContext(
		ctx,
		5*time.Second,
		&blockTestContextData{},
		FlowProviders{
			Discord: p,
			Log:     &provider.MockLogProvider{},
		}, FlowContextLimits{
			MaxStackDepth: 10,
			MaxOperations: 1000,
			MaxCredits:    1000,
		},
		eval.NewContext(eval.Env{}),
		nil,
	)
	t.Cleanup(c.Cancel)

	// Below an entry, as blocks like Create channel message resume from a
	// component when they are the entry.
	node := &CompiledFlowNode{
		ID:   "0",
		Type: FlowNodeTypeEntryEvent,
		Children: ConnectedFlowNodes{Default: []*CompiledFlowNode{
			{ID: "1", Type: nodeType, Data: data},
		}},
	}
	return c, node.Execute(c)
}

func TestBlockDefinitionRoleCreate(t *testing.T) {
	p := &blockTestProvider{response: `{"id":"7","name":"Mods","color":16711680}`}
	c, err := executeBlock(t, p, "action_role_create", `{
		"audit_log_reason": "because",
		"name": "Mods",
		"permissions": "8",
		"color": "{{16711680}}",
		"hoist": true
	}`)
	require.NoError(t, err)

	assert.Equal(t, "POST", p.req.Method)
	// The guild the flow runs in.
	assert.Equal(t, "/guilds/5/roles", p.req.Path)
	assert.Equal(t, api.AuditLogReason("because"), p.req.Reason)
	assert.JSONEq(t, `{"name":"Mods","permissions":"8","color":16711680,"hoist":true}`, string(p.req.Body))

	result := c.GetNodeResult("1")
	assert.Equal(t, thing.TypeDiscordRole, result.Type)
	assert.Equal(t, discord.RoleID(7), result.DiscordRole().ID)
}

func TestBlockDefinitionRoleEdit(t *testing.T) {
	p := &blockTestProvider{response: `{"id":"7","name":"Admins","color":16711680}`}
	c, err := executeBlock(t, p, "action_role_edit", `{
		"role_target": "7",
		"name": "Admins",
		"color": "#ff0000",
		"mentionable": false
	}`)
	require.NoError(t, err)

	assert.Equal(t, "PATCH", p.req.Method)
	assert.Equal(t, "/guilds/5/roles/7", p.req.Path)
	// Empty settings are left out, so the role keeps them.
	assert.JSONEq(t, `{"name":"Admins","color":16711680,"mentionable":false}`, string(p.req.Body))

	result := c.GetNodeResult("1")
	assert.Equal(t, thing.TypeDiscordRole, result.Type)
	assert.Equal(t, discord.RoleID(7), result.DiscordRole().ID)
}

func TestBlockDefinitionRoleDelete(t *testing.T) {
	p := &blockTestProvider{}
	_, err := executeBlock(t, p, "action_role_delete", `{
		"audit_log_reason": "cleanup",
		"guild_target": "9",
		"role_target": "7"
	}`)
	require.NoError(t, err)

	assert.Equal(t, "DELETE", p.req.Method)
	assert.Equal(t, "/guilds/9/roles/7", p.req.Path)
	assert.Equal(t, api.AuditLogReason("cleanup"), p.req.Reason)
}

func TestBlockDefinitionMessageList(t *testing.T) {
	p := &blockTestProvider{response: `[{"id":"8","content":"hi"},{"id":"9","content":"hello"}]`}
	c, err := executeBlock(t, p, "action_message_list", `{
		"channel_target": "3",
		"limit": 5,
		"before": "10"
	}`)
	require.NoError(t, err)

	assert.Equal(t, "GET", p.req.Method)
	assert.Equal(t, "/channels/3/messages?before=10&limit=5", p.req.Path)
	assert.Nil(t, p.req.Body)

	result := c.GetNodeResult("1").Array()
	require.Len(t, result, 2)
	assert.Equal(t, "hi", result[0].DiscordMessage().Content)
}

func TestBlockDefinitionMessagePublish(t *testing.T) {
	p := &blockTestProvider{response: `{"id":"2","channel_id":"1","content":"news"}`}
	c, err := executeBlock(t, p, "action_message_publish", `{"channel_target":"1","message_target":"2"}`)
	require.NoError(t, err)

	assert.Equal(t, "POST", p.req.Method)
	assert.Equal(t, "/channels/1/messages/2/crosspost", p.req.Path)
	assert.Nil(t, p.req.Body)

	result := c.GetNodeResult("1")
	assert.Equal(t, thing.TypeDiscordMessage, result.Type)
	assert.Equal(t, discord.MessageID(2), result.DiscordMessage().ID)
}

func TestBlockDefinitionPollEnd(t *testing.T) {
	p := &blockTestProvider{response: `{"id":"2","channel_id":"6","content":""}`}
	c, err := executeBlock(t, p, "action_poll_end", `{"message_target":"2"}`)
	require.NoError(t, err)

	assert.Equal(t, "POST", p.req.Method)
	// Falls back to the channel the flow runs in when channel_target is omitted.
	assert.Equal(t, "/channels/6/polls/2/expire", p.req.Path)
	assert.Nil(t, p.req.Body)

	result := c.GetNodeResult("1")
	assert.Equal(t, thing.TypeDiscordMessage, result.Type)
	assert.Equal(t, discord.MessageID(2), result.DiscordMessage().ID)
}

func TestBlockDefinitionBulkDelete(t *testing.T) {
	for name, ids := range map[string]string{
		"separated":              `"11, 12 13"`,
		"placeholder":            `"{{['11', '12', '13']}}"`,
		"list":                   `["11", "12", "13"]`,
		"list with placeholders": `["{{'11'}}", "12", "13"]`,
	} {
		t.Run(name, func(t *testing.T) {
			p := &blockTestProvider{}
			_, err := executeBlock(t, p, "action_message_bulk_delete", `{"message_ids": `+ids+`}`)
			require.NoError(t, err)

			// The channel the flow runs in.
			assert.Equal(t, "/channels/6/messages/bulk-delete", p.req.Path)
			assert.JSONEq(t, `{"messages":["11","12","13"]}`, string(p.req.Body))
		})
	}
}

func TestBlockDefinitionMemberVoiceEdit(t *testing.T) {
	p := &blockTestProvider{}
	_, err := executeBlock(t, p, "action_member_voice_edit", `{
		"user_target": "3",
		"member_voice_mute": "true",
		"member_voice_deaf": "false",
		"channel_target": "4"
	}`)
	require.NoError(t, err)
	assert.Equal(t, "PATCH", p.req.Method)
	assert.Equal(t, "/guilds/5/members/3", p.req.Path)
	assert.JSONEq(t, `{"mute":true,"deaf":false,"channel_id":"4"}`, string(p.req.Body))

	// Empty settings are left unchanged.
	p = &blockTestProvider{}
	_, err = executeBlock(t, p, "action_member_voice_edit", `{"user_target": "3", "member_voice_mute": "true"}`)
	require.NoError(t, err)
	assert.JSONEq(t, `{"mute":true}`, string(p.req.Body))

	_, err = executeBlock(t, &blockTestProvider{}, "action_member_voice_edit", `{"user_target": "3", "channel_target": "not-a-channel"}`)
	assert.ErrorContains(t, err, "invalid value for channel_target: must be an ID")
}

func TestBlockDefinitionErrors(t *testing.T) {
	tests := map[string]struct {
		nodeType FlowNodeType
		data     string
		err      string
	}{
		"too few IDs": {
			nodeType: "action_message_bulk_delete",
			data:     `{"message_ids": "11"}`,
			err:      "invalid value for message_ids: must be at least 2 IDs",
		},
		"missing required field": {
			nodeType: "action_message_bulk_delete",
			data:     `{}`,
			err:      "message_ids is required",
		},
		"not an ID": {
			nodeType: "action_message_list",
			data:     `{"channel_target": "1/../../guilds/2"}`,
			err:      "invalid value for channel_target: must be an ID",
		},
		"not a number": {
			nodeType: "action_invite_create",
			data:     `{"max_age": "one day"}`,
			err:      "invalid value for max_age: must be a whole number",
		},
		"out of range": {
			nodeType: "action_message_list",
			data:     `{"limit": 500}`,
			err:      "invalid value for limit: must be at most 100",
		},
		"not a boolean": {
			nodeType: "action_invite_create",
			data:     `{"temporary": "yes"}`,
			err:      "invalid value for temporary: must be true or false",
		},
		"bad color": {
			nodeType: "action_role_create",
			data:     `{"color": "#ff00"}`,
			err:      "invalid value for color: must be a number or a hex color like #ff0000",
		},
		"color out of range": {
			nodeType: "action_role_edit",
			data:     `{"role_target": "7", "color": "16777216"}`,
			err:      "invalid value for color: must be a number or a hex color like #ff0000",
		},
		"too long": {
			nodeType: "action_role_create",
			data:     `{"name": "` + strings.Repeat("a", 101) + `"}`,
			err:      "invalid value for name: must be at most 100 characters",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := executeBlock(t, &blockTestProvider{}, tt.nodeType, tt.data)
			require.Error(t, err)
			assert.ErrorContains(t, err, tt.err)
		})
	}
}

func TestBlockDefinitionCredits(t *testing.T) {
	node := &CompiledFlowNode{Type: "action_role_create"}
	assert.Equal(t, 1, node.CreditsCost())
}

// Blocks that only read from Discord or stored variables are free, see
// credit-system.md in the docs.
func TestReadBlocksAreFree(t *testing.T) {
	for _, nodeType := range []FlowNodeType{
		FlowNodeTypeActionVariableGet,
		"action_guild_get",
		"action_channel_get",
		"action_role_get",
		"action_member_get",
		"action_user_get",
		"action_message_get",
		"action_message_list",
	} {
		node := &CompiledFlowNode{Type: nodeType}
		assert.Equal(t, 0, node.CreditsCost(), nodeType)
	}

	node := &CompiledFlowNode{Type: "action_erlc_server_get"}
	assert.Equal(t, 1, node.CreditsCost())
}

// Request blocks have no handler that could price them, so CreditsCost
// needs their definition's credits.
func TestRequestBlocksHaveCredits(t *testing.T) {
	for _, def := range blockDefinitions {
		if def.Run.Kind == "request" {
			assert.NotNil(t, def.Credits, def.Type)
		}
	}
}

// The editor takes the fields of a result from its thing, so the response of
// a request has to be wrapped in it.
func TestRequestBlocksWrapResultInThing(t *testing.T) {
	for _, def := range blockDefinitions {
		if def.Run.Kind != "request" || def.Result == nil || def.Result.Thing == "" {
			continue
		}
		body, want := []byte(`{}`), thing.Type(def.Result.Thing)
		if def.Result.List {
			body = []byte(`[{}]`)
		}
		res, err := blockResult(def, body)
		require.NoError(t, err, def.Type)
		if def.Result.List {
			require.Equal(t, thing.TypeArray, res.Type, def.Type)
			res = res.Array()[0]
		}
		assert.Equal(t, want, res.Type, def.Type)
	}
}

// Fields named like a setting of FlowNodeData read it, which only works for
// text settings like channel_target, and for emojis.
func TestBlockDefinitionFieldSettings(t *testing.T) {
	dataType := reflect.TypeOf(FlowNodeData{})
	for _, block := range blockDefinitions {
		for _, field := range block.Fields {
			if field.Type == "emoji" {
				assert.Equalf(t, "emoji_data", field.Name, "%s.%s", block.Type, field.Name)
				continue
			}
			if i, ok := flowNodeDataFields[field.Name]; ok {
				assert.Equalf(t, reflect.String, dataType.Field(i).Type.Kind(), "%s.%s", block.Type, field.Name)
			}
		}
	}
}

// A placeholder that turns out empty doesn't fall back to the server the flow
// runs in, which could ban someone on the wrong server.
func TestBlockDefinitionNoFallbackForEmptyPlaceholder(t *testing.T) {
	p := &blockTestProvider{response: `{"id":"7"}`}
	_, err := executeBlock(t, p, "action_role_create", `{"guild_target": "{{''}}"}`)
	assert.ErrorContains(t, err, "guild_target is required")
	assert.Empty(t, p.req.Path)
}

// The blocks that used to be written in Go send the same requests as the
// arikawa calls they replaced, except that bans send delete_message_seconds
// rather than rounding down to whole days.
func TestBlockDefinitionConvertedBlocks(t *testing.T) {
	tests := []struct {
		nodeType FlowNodeType
		data     string
		method   string
		path     string
		body     string
	}{
		{"action_message_delete", `{"channel_target":"1","message_target":"2"}`, "DELETE", "/channels/1/messages/2", ""},
		{"action_message_reaction_create", `{"channel_target":"1","message_target":"2","emoji_data":{"name":"👍"}}`, "PUT", "/channels/1/messages/2/reactions/%F0%9F%91%8D/@me", ""},
		{"action_message_reaction_delete", `{"channel_target":"1","message_target":"2","emoji_data":{"id":"3","name":"kite"}}`, "DELETE", "/channels/1/messages/2/reactions/kite:3/@me", ""},
		{"action_message_pin", `{"channel_target":"1","message_target":"2"}`, "PUT", "/channels/1/pins/2", ""},
		{"action_message_unpin", `{"channel_target":"1","message_target":"2"}`, "DELETE", "/channels/1/pins/2", ""},
		{"action_member_ban", `{"user_target":"4","member_ban_delete_message_duration_seconds":"3600.5"}`, "PUT", "/guilds/5/bans/4", `{"delete_message_seconds":3600}`},
		{"action_member_unban", `{"guild_target":"9","user_target":"4"}`, "DELETE", "/guilds/9/bans/4", ""},
		{"action_member_kick", `{"user_target":"4"}`, "DELETE", "/guilds/5/members/4", ""},
		{"action_member_role_add", `{"user_target":"4","role_target":"7"}`, "PUT", "/guilds/5/members/4/roles/7", ""},
		{"action_member_role_remove", `{"user_target":"4","role_target":"7"}`, "DELETE", "/guilds/5/members/4/roles/7", ""},
		{"action_channel_delete", `{"channel_target":"1"}`, "DELETE", "/channels/1", ""},
		{"action_thread_member_add", `{"channel_target":"1","user_target":"4"}`, "PUT", "/channels/1/thread-members/4", ""},
		{"action_thread_member_remove", `{"channel_target":"1","user_target":"4"}`, "DELETE", "/channels/1/thread-members/4", ""},
	}

	for _, tt := range tests {
		t.Run(string(tt.nodeType), func(t *testing.T) {
			p := &blockTestProvider{}
			_, err := executeBlock(t, p, tt.nodeType, tt.data)
			require.NoError(t, err)

			assert.Equal(t, tt.method, p.req.Method)
			assert.Equal(t, tt.path, p.req.Path)
			if tt.body == "" {
				assert.Nil(t, p.req.Body)
			} else {
				assert.JSONEq(t, tt.body, string(p.req.Body))
			}
		})
	}
}

func TestBlockDefinitionTypingTrigger(t *testing.T) {
	p := &blockTestProvider{}
	_, err := executeBlock(t, p, "action_typing_trigger", `{"channel_target":"1"}`)
	require.NoError(t, err)

	assert.Equal(t, "POST", p.req.Method)
	assert.Equal(t, "/channels/1/typing", p.req.Path)
	assert.Nil(t, p.req.Body)

	// Without a channel the bot types where the flow runs.
	_, err = executeBlock(t, p, "action_typing_trigger", `{}`)
	require.NoError(t, err)
	assert.Equal(t, "/channels/6/typing", p.req.Path)
}

func TestBlockDefinitionTimeout(t *testing.T) {
	p := &blockTestProvider{}
	_, err := executeBlock(t, p, "action_member_timeout", `{
		"user_target": "4",
		"member_timeout_duration_seconds": "60.5",
		"audit_log_reason": "spam"
	}`)
	require.NoError(t, err)

	assert.Equal(t, "PATCH", p.req.Method)
	assert.Equal(t, "/guilds/5/members/4", p.req.Path)
	assert.Equal(t, api.AuditLogReason("spam"), p.req.Reason)

	var body struct {
		Until discord.Timestamp `json:"communication_disabled_until"`
	}
	require.NoError(t, json.Unmarshal(p.req.Body, &body))
	assert.WithinDuration(t, time.Now().Add(time.Minute), body.Until.Time(), 5*time.Second)
}

func TestOperationPolicies(t *testing.T) {
	assert.True(t, operations["discord"]["ban_user_from_guild"].Policy.Destructive)
	assert.True(t, operations["discord"]["invite_revoke"].Policy.Destructive)
	assert.Equal(t, "channel", operations["discord"]["create_message"].Policy.Target)
	assert.Zero(t, operations["discord"]["get_channel"].Credits)
}

func TestBlockDefinitionInviteDelete(t *testing.T) {
	p := &blockTestProvider{}
	_, err := executeBlock(t, p, "action_invite_delete", `{
		"invite_code": "kite123",
		"audit_log_reason": "cleanup"
	}`)
	require.NoError(t, err)
	assert.Equal(t, "DELETE", p.req.Method)
	assert.Equal(t, "/invites/kite123", p.req.Path)
	assert.Equal(t, api.AuditLogReason("cleanup"), p.req.Reason)
	assert.Nil(t, p.req.Body)

	for _, code := range []string{" kite123 ", "discord.gg/kite123", "https://discord.gg/kite123", "https://discord.com/invite/kite123?event=1", "discordapp.com/invite/kite123/"} {
		p := &blockTestProvider{}
		_, err := executeBlock(t, p, "action_invite_delete", fmt.Sprintf(`{"invite_code": %q}`, code))
		require.NoError(t, err, code)
		assert.Equal(t, "/invites/kite123", p.req.Path, code)
	}

	_, err = executeBlock(t, &blockTestProvider{}, "action_invite_delete", `{"invite_code": "../other"}`)
	assert.ErrorContains(t, err, "invalid value for path parameter code")
}
