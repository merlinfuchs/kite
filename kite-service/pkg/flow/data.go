package flow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/kitecloud/kite/kite-service/pkg/eval"
	"github.com/kitecloud/kite/kite-service/pkg/js"
	"github.com/kitecloud/kite/kite-service/pkg/message"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"github.com/kitecloud/kite/kite-service/pkg/schedule"
	"gopkg.in/guregu/null.v4"
)

// Allows between 1 and 3 words, each between 1 and 32 characters long.
var commandNameRe = regexp.MustCompile(`^[-_a-z0-9]{1,32}( [-_a-z0-9]{1,32}){0,2}$`)

// Allows only lowercase alphanumeric characters and underscores.
var commandOptionNameRe = regexp.MustCompile(`^[a-z0-9_]+$`)

// Discord's limits for command arguments. Numbers have to fit in a JavaScript
// number without losing precision.
const (
	maxCommandArgumentLength = 6000
	maxCommandArgumentNumber = 1<<53 - 1
)

// notBlank rejects strings of only whitespace, which Discord trims to nothing.
var notBlank = validation.By(func(value any) error {
	if s, ok := value.(string); ok && s != "" && strings.TrimSpace(s) == "" {
		return errors.New("cannot be blank")
	}
	return nil
})

// Allows only lowercase alphanumeric characters and underscores.
var resultKeyRe = regexp.MustCompile(`^[a-z0-9_]+$`)

// A single placeholder, like {{arg('seconds')}}. Matches placeholderRegex in
// kite-web/src/lib/flow/dataSchema.ts.
var singlePlaceholderRe = regexp.MustCompile(`^\{\{[^{}]+\}\}$`)

type FlowData struct {
	Nodes []FlowNode `json:"nodes"`
	Edges []FlowEdge `json:"edges"`
	// Parameters are the values blocks use as {{params.<key>}}, which are set
	// next to the flow instead of in each block.
	Parameters []FlowParameter `json:"parameters,omitempty"`
}

// WithCommandName returns the flow with the name of its command entry
// changed, without changing the flow it's called on.
func (d FlowData) WithCommandName(name string) FlowData {
	d.Nodes = slices.Clone(d.Nodes)
	for i, node := range d.Nodes {
		if node.Type == FlowNodeTypeEntryCommand {
			d.Nodes[i].Data.Name = name
		}
	}
	return d
}

// CommandType is the type in Discord of the flow's command.
func (d FlowData) CommandType() discord.CommandType {
	for _, node := range d.Nodes {
		if node.Type == FlowNodeTypeEntryCommand {
			return node.Data.CommandType.Discord()
		}
	}
	return discord.ChatInputCommand
}

func (d FlowData) Validate() error {
	return validation.ValidateStruct(&d,
		validation.Field(&d.Nodes),
		validation.Field(&d.Edges, validation.By(func(any) error {
			notes := make(map[string]bool)
			for _, n := range d.Nodes {
				if n.Type == FlowNodeTypeNote {
					notes[n.ID] = true
				}
			}
			for _, e := range d.Edges {
				if notes[e.Source] || notes[e.Target] {
					return errors.New("notes can't be connected")
				}
			}
			return nil
		})),
		validation.Field(&d.Parameters, validation.Length(0, 50), validation.By(func(any) error {
			keys := make(map[string]bool, len(d.Parameters))
			for _, p := range d.Parameters {
				if keys[p.Key] {
					return fmt.Errorf("parameter %s is defined twice", p.Key)
				}
				keys[p.Key] = true
			}
			return nil
		})),
	)
}

type FlowParameterType string

const (
	FlowParameterTypeText     FlowParameterType = "text"
	FlowParameterTypeTextarea FlowParameterType = "textarea"
	FlowParameterTypeChannel  FlowParameterType = "channel"
	FlowParameterTypeRole     FlowParameterType = "role"
	// A channel category, like the one tickets are created in.
	FlowParameterTypeCategory FlowParameterType = "category"
	// A forum or media channel, like the one Create forum post posts in.
	FlowParameterTypeForum FlowParameterType = "forum"
	// Yes or no, picked from a menu. The value is true or false.
	FlowParameterTypeBoolean FlowParameterType = "boolean"
	// A value picked from a list of options.
	FlowParameterTypeDropdown FlowParameterType = "dropdown"
)

// MaxParameterOptions is how many options a dropdown parameter can have, as
// many as a Discord select menu.
const MaxParameterOptions = 25

type FlowParameterOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Picked is whether the value is picked from a server, as the ID of a channel,
// category, forum or role.
func (t FlowParameterType) Picked() bool {
	return t == FlowParameterTypeChannel || t == FlowParameterTypeCategory || t == FlowParameterTypeForum || t == FlowParameterTypeRole
}

// FlowParameter is a value the blocks of a flow use as {{params.<key>}}.
type FlowParameter struct {
	Key         string                `json:"key"`
	Label       string                `json:"label,omitempty"`
	Description string                `json:"description,omitempty"`
	Type        FlowParameterType     `json:"type"`
	Required    bool                  `json:"required,omitempty"`
	Options     []FlowParameterOption `json:"options,omitempty"`
	// Value is the selected option, boolean, or channel/category/role ID,
	// depending on the type.
	Value string `json:"value"`
}

func (p FlowParameter) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.Key, validation.Required, validation.Length(1, 100), validation.Match(ParameterKeyPattern)),
		validation.Field(&p.Label, validation.Length(0, 100)),
		validation.Field(&p.Description, validation.Length(0, 500)),
		validation.Field(&p.Type, validation.Required, validation.In(
			FlowParameterTypeText,
			FlowParameterTypeTextarea,
			FlowParameterTypeChannel,
			FlowParameterTypeRole,
			FlowParameterTypeCategory,
			FlowParameterTypeForum,
			FlowParameterTypeBoolean,
			FlowParameterTypeDropdown,
		)),
		validation.Field(&p.Options, validation.By(func(any) error {
			if p.Type != FlowParameterTypeDropdown {
				if len(p.Options) > 0 {
					return errors.New("options are only allowed for a dropdown")
				}
				return nil
			}
			if len(p.Options) == 0 {
				return errors.New("a dropdown must have at least one option")
			}
			if len(p.Options) > MaxParameterOptions {
				return fmt.Errorf("a dropdown can have at most %d options", MaxParameterOptions)
			}
			seen := make(map[string]bool, len(p.Options))
			for _, option := range p.Options {
				if strings.TrimSpace(option.Label) == "" || strings.TrimSpace(option.Value) == "" {
					return errors.New("dropdown option labels and values can't be blank")
				}
				if utf8.RuneCountInString(option.Label) > 100 || utf8.RuneCountInString(option.Value) > 100 {
					return errors.New("dropdown option labels and values can't be longer than 100 characters")
				}
				if seen[option.Value] {
					return errors.New("dropdown option values must be unique")
				}
				seen[option.Value] = true
			}
			return nil
		})),
		validation.Field(&p.Value, validation.Length(0, 4000), validation.By(func(any) error {
			return p.CheckValue(p.Value)
		})),
	)
}

type FlowNodeType string

const (
	FlowNodeTypeEntryCommand         FlowNodeType = "entry_command"
	FlowNodeTypeEntryEvent           FlowNodeType = "entry_event"
	FlowNodeTypeEntryComponentButton FlowNodeType = "entry_component_button"

	// Notes are text the editor puts on the canvas. They aren't blocks:
	// nothing connects to them, so they never run.
	FlowNodeTypeNote FlowNodeType = "note"

	FlowNodeTypeOptionCommandArgument    FlowNodeType = "option_command_argument"
	FlowNodeTypeOptionCommandPermissions FlowNodeType = "option_command_permissions"
	FlowNodeTypeOptionCommandContexts    FlowNodeType = "option_command_contexts"
	FlowNodeTypeOptionEventFilter        FlowNodeType = "option_event_filter"
	FlowNodeTypeOptionCommandCooldown    FlowNodeType = "option_command_cooldown"

	FlowNodeTypeActionResponseCreate        FlowNodeType = "action_response_create"
	FlowNodeTypeActionResponseEdit          FlowNodeType = "action_response_edit"
	FlowNodeTypeActionResponseDelete        FlowNodeType = "action_response_delete"
	FlowNodeTypeActionResponseDefer         FlowNodeType = "action_response_defer"
	FlowNodeTypeActionWebhookResponseCreate FlowNodeType = "action_webhook_response_create"
	FlowNodeTypeActionMessageCreate         FlowNodeType = "action_message_create"
	FlowNodeTypeActionMessageEdit           FlowNodeType = "action_message_edit"
	FlowNodeTypeActionMessageDelete         FlowNodeType = "action_message_delete"
	FlowNodeTypeActionPrivateMessageCreate  FlowNodeType = "action_private_message_create"
	FlowNodeTypeActionMessageReactionCreate FlowNodeType = "action_message_reaction_create"
	FlowNodeTypeActionMessageReactionDelete FlowNodeType = "action_message_reaction_delete"
	FlowNodeTypeActionMessagePin            FlowNodeType = "action_message_pin"
	FlowNodeTypeActionMessageUnpin          FlowNodeType = "action_message_unpin"
	FlowNodeTypeActionPollCreate            FlowNodeType = "action_poll_create"
	FlowNodeTypeActionMessageForward        FlowNodeType = "action_message_forward"
	FlowNodeTypeActionMemberBan             FlowNodeType = "action_member_ban"
	FlowNodeTypeActionMemberUnban           FlowNodeType = "action_member_unban"
	FlowNodeTypeActionMemberKick            FlowNodeType = "action_member_kick"
	FlowNodeTypeActionMemberTimeout         FlowNodeType = "action_member_timeout"
	FlowNodeTypeActionMemberEdit            FlowNodeType = "action_member_edit"
	FlowNodeTypeActionMemberRoleAdd         FlowNodeType = "action_member_role_add"
	FlowNodeTypeActionMemberRoleRemove      FlowNodeType = "action_member_role_remove"
	FlowNodeTypeActionMemberGet             FlowNodeType = "action_member_get"
	FlowNodeTypeActionUserGet               FlowNodeType = "action_user_get"
	FlowNodeTypeActionChannelGet            FlowNodeType = "action_channel_get"
	FlowNodeTypeActionChannelCreate         FlowNodeType = "action_channel_create"
	FlowNodeTypeActionChannelEdit           FlowNodeType = "action_channel_edit"
	FlowNodeTypeActionChannelDelete         FlowNodeType = "action_channel_delete"
	FlowNodeTypeActionThreadCreate          FlowNodeType = "action_thread_create"
	FlowNodeTypeActionThreadMemberAdd       FlowNodeType = "action_thread_member_add"
	FlowNodeTypeActionThreadMemberRemove    FlowNodeType = "action_thread_member_remove"
	FlowNodeTypeActionForumPostCreate       FlowNodeType = "action_forum_post_create"
	FlowNodeTypeActionRoleGet               FlowNodeType = "action_role_get"
	FlowNodeTypeActionGuildGet              FlowNodeType = "action_guild_get"
	FlowNodeTypeActionMessageGet            FlowNodeType = "action_message_get"
	FlowNodeTypeActionRobloxUserGet         FlowNodeType = "action_roblox_user_get"
	FlowNodeTypeActionBloxlinkUserGet       FlowNodeType = "action_bloxlink_user_get"
	FlowNodeTypeActionBloxlinkMemberList    FlowNodeType = "action_bloxlink_member_list"
	FlowNodeTypeActionBloxlinkUserUpdate    FlowNodeType = "action_bloxlink_user_update"
	FlowNodeTypeActionHTTPRequest           FlowNodeType = "action_http_request"
	FlowNodeTypeActionDiscordAPIRequest     FlowNodeType = "action_discord_api_request"
	FlowNodeTypeActionAIChatCompletion      FlowNodeType = "action_ai_chat_completion"
	FlowNodeTypeActionAISearchWeb           FlowNodeType = "action_ai_web_search"
	FlowNodeTypeActionAIScore               FlowNodeType = "action_ai_score"
	FlowNodeTypeActionAITranslate           FlowNodeType = "action_ai_translate"
	FlowNodeTypeActionExpressionEvaluate    FlowNodeType = "action_expression_evaluate"
	FlowNodeTypeActionJavaScriptRun         FlowNodeType = "action_javascript_run"
	FlowNodeTypeActionRandomGenerate        FlowNodeType = "action_random_generate"
	FlowNodeTypeActionValueLookup           FlowNodeType = "action_value_lookup"
	FlowNodeTypeActionLog                   FlowNodeType = "action_log"
	FlowNodeTypeActionVariableSet           FlowNodeType = "action_variable_set"
	FlowNodeTypeActionVariableDelete        FlowNodeType = "action_variable_delete"
	FlowNodeTypeActionVariableGet           FlowNodeType = "action_variable_get"
	FlowNodeTypeActionVariableList          FlowNodeType = "action_variable_list"
	FlowNodeTypeActionVoiceChannelJoin      FlowNodeType = "action_voice_channel_join"
	FlowNodeTypeActionVoiceChannelLeave     FlowNodeType = "action_voice_channel_leave"
	FlowNodeTypeActionVoiceAudioPlay        FlowNodeType = "action_voice_audio_play"
	FlowNodeTypeActionVoiceAudioStop        FlowNodeType = "action_voice_audio_stop"
	FlowNodeTypeActionStatusSet             FlowNodeType = "action_status_set"
	FlowNodeTypeActionServerLeave           FlowNodeType = "action_server_leave"
	FlowNodeTypeActionServerProfileEdit     FlowNodeType = "action_server_profile_edit"
	FlowNodeTypeActionPersonaMessageCreate  FlowNodeType = "action_persona_message_create"

	FlowNodeTypeControlConditionCompare     FlowNodeType = "control_condition_compare"
	FlowNodeTypeControlConditionItemCompare FlowNodeType = "control_condition_item_compare"
	FlowNodeTypeControlConditionUser        FlowNodeType = "control_condition_user"
	FlowNodeTypeControlConditionItemUser    FlowNodeType = "control_condition_item_user"
	FlowNodeTypeControlConditionChannel     FlowNodeType = "control_condition_channel"
	FlowNodeTypeControlConditionItemChannel FlowNodeType = "control_condition_item_channel"
	FlowNodeTypeControlConditionRole        FlowNodeType = "control_condition_role"
	FlowNodeTypeControlConditionItemRole    FlowNodeType = "control_condition_item_role"
	FlowNodeTypeControlConditionItemElse    FlowNodeType = "control_condition_item_else"
	FlowNodeTypeControlIf                   FlowNodeType = "control_if"
	FlowNodeTypeControlErrorHandler         FlowNodeType = "control_error_handler"
	FlowNodeTypeControlLoop                 FlowNodeType = "control_loop"
	FlowNodeTypeControlLoopEach             FlowNodeType = "control_loop_each"
	FlowNodeTypeControlLoopEnd              FlowNodeType = "control_loop_end"
	FlowNodeTypeControlLoopExit             FlowNodeType = "control_loop_exit"
	FlowNodeTypeControlFlowEnd              FlowNodeType = "control_flow_end"
	FlowNodeTypeControlSleep                FlowNodeType = "control_sleep"
	FlowNodeTypeControlWebhookVerify        FlowNodeType = "control_webhook_verify"

	FlowNodeTypeControlConditionAIChoice     FlowNodeType = "control_condition_ai_choice"
	FlowNodeTypeControlConditionItemAIChoice FlowNodeType = "control_condition_item_ai_choice"
	FlowNodeTypeControlAICheck               FlowNodeType = "control_ai_check"

	FlowNodeTypeSuspendResponseModal FlowNodeType = "suspend_response_modal"
	FlowNodeTypeSuspendWaitMessage   FlowNodeType = "suspend_wait_message"
	FlowNodeTypeSuspendWaitReaction  FlowNodeType = "suspend_wait_reaction"

	// Roblox group blocks
	FlowNodeTypeActionRobloxGroupMemberGet          FlowNodeType = "action_roblox_group_member_get"
	FlowNodeTypeActionRobloxGroupMemberRoleEdit     FlowNodeType = "action_roblox_group_member_role_edit"
	FlowNodeTypeActionRobloxGroupJoinRequestRespond FlowNodeType = "action_roblox_group_join_request_respond"
)

// EventTypeScheduleCron is the event type of listeners that run on a cron
// schedule instead of reacting to Discord events.
const EventTypeScheduleCron = "cron"

// EventTypeWebhook is the event type of listeners that run when a request is
// sent to their webhook URL.
const EventTypeWebhook = "webhook"

// Same as noteMaxLength and noteTitleMaxLength in the editor.
const (
	noteMaxLength      = 2000
	noteTitleMaxLength = 100
)

type FlowNode struct {
	ID       string           `json:"id"`
	Type     FlowNodeType     `json:"type,omitempty"`
	Data     FlowNodeData     `json:"data" tstype:"FlowNodeData & StringIndexable"`
	Position FlowNodePosition `json:"position"`
	// Only notes have a size, other nodes are as large as their content.
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
}

func (n FlowNode) Validate() error {
	err := validation.ValidateStruct(&n,
		validation.Field(&n.ID, validation.Required),
		validation.Field(&n.Type, validation.Required),
		validation.Field(&n.Data, validation.Required),
	)
	if err != nil {
		return err
	}

	if n.Type == FlowNodeTypeNote {
		title, _ := n.Data.Setting("note_title").(string)
		text, _ := n.Data.Setting("note_text").(string)
		if utf8.RuneCountInString(title) > noteTitleMaxLength || utf8.RuneCountInString(text) > noteMaxLength {
			return errors.New("note is too long")
		}
	}

	return n.Data.Validate(n.Type)
}

type FlowNodeData struct {
	// Shared
	Name           string `json:"name,omitempty"`
	Description    string `json:"description,omitempty"`
	CustomLabel    string `json:"custom_label,omitempty"`
	AuditLogReason string `json:"audit_log_reason,omitempty"`

	// Temporary Variables
	TemporaryName string `json:"temporary_name,omitempty"`

	// Command Entry
	CommandType          CommandType `json:"command_type,omitempty"`
	CommandArgumentOrder []string    `json:"command_argument_order,omitempty"`

	// Command Argument
	CommandArgumentType      CommandArgumentType         `json:"command_argument_type,omitempty"`
	CommandArgumentRequired  bool                        `json:"command_argument_required,omitempty"`
	CommandArgumentChoices   []CommandArgumentChoiceData `json:"command_argument_choices,omitempty"`
	CommandArgumentMinValue  float64                     `json:"command_argument_min_value,omitempty"`
	CommandArgumentMaxValue  float64                     `json:"command_argument_max_value,omitempty"`
	CommandArgumentMaxLength int                         `json:"command_argument_max_length,omitempty"`

	// Command Permissions
	CommandPermissions string `json:"command_permissions,omitempty"`

	// Command Contexts
	CommandDisabledContexts []CommandContextType `json:"command_disabled_contexts,omitempty"`
	// Command Installations
	CommandDisabledIntegrations []CommandDisabledIntegrationType `json:"command_disabled_integrations,omitempty"`

	// Command Cooldown
	CooldownScope           CooldownScope `json:"cooldown_scope,omitempty"`
	CooldownDurationSeconds string        `json:"cooldown_duration_seconds,omitempty"`
	CooldownMessage         string        `json:"cooldown_message,omitempty"`

	// Guild Get, and the guild of member, channel, role and voice blocks
	GuildTarget string `json:"guild_target,omitempty"`

	// Message & Response Create, Edit, Delete
	MessageTarget     string               `json:"message_target,omitempty"`
	ReplyTarget       string               `json:"reply_target,omitempty"`
	MessageData       *message.MessageData `json:"message_data,omitempty"`
	MessageTemplateID string               `json:"message_template_id,omitempty"`
	MessageEphemeral  bool                 `json:"message_ephemeral,omitempty"`

	// Persona Message Create
	PersonaName      string `json:"persona_name,omitempty"`
	PersonaAvatarURL string `json:"persona_avatar_url,omitempty"`

	// Message Reaction Create, Delete
	EmojiData *EmojiData `json:"emoji_data,omitempty"`

	// Poll Create
	PollData *PollData `json:"poll_data,omitempty"`

	// Message Forward
	ForwardChannelTarget string `json:"forward_channel_target,omitempty"`

	// Modal
	ModalData *ModalData `json:"modal_data,omitempty"`

	// Member Ban, Kick, Timeout, Edit, Get
	UserTarget                            string      `json:"user_target,omitempty"`
	MemberBanDeleteMessageDurationSeconds string      `json:"member_ban_delete_message_duration_seconds,omitempty"`
	MemberTimeoutDurationSeconds          string      `json:"member_timeout_duration_seconds,omitempty"`
	MemberData                            *MemberData `json:"member_data,omitempty"`

	// Channel Create, Edit, Delete, Get
	ChannelTarget string       `json:"channel_target,omitempty"`
	ChannelData   *ChannelData `json:"channel_data,omitempty"`

	// Voice Channel Join
	VoiceSelfMute bool `json:"voice_self_mute,omitempty"`
	VoiceSelfDeaf bool `json:"voice_self_deaf,omitempty"`

	// Voice Audio Play
	AudioAssetID    string `json:"audio_asset_id,omitempty"`
	AudioLeaveAfter bool   `json:"audio_leave_after,omitempty"`

	// Status Set
	StatusData *StatusData `json:"status_data,omitempty"`

	// Server Profile Edit
	ServerProfileData *ServerProfileData `json:"server_profile_data,omitempty"`

	// Role Create, Edit, Delete, Get
	RoleTarget string    `json:"role_target,omitempty"`
	RoleData   *RoleData `json:"role_data,omitempty"`

	// Roblox User Get, and the user of the Roblox group blocks
	RobloxUserTarget string           `json:"roblox_user_target,omitempty"`
	RobloxLookupMode RobloxLookupType `json:"roblox_lookup_mode,omitempty"`

	// Roblox Group Member Get, Role Edit, Join Request Respond
	RobloxGroupID           string                  `json:"roblox_group_id,omitempty"`
	RobloxGroupRole         string                  `json:"roblox_group_role,omitempty"`
	RobloxGroupRoleMode     RobloxGroupRoleMode     `json:"roblox_group_role_mode,omitempty"`
	RobloxJoinRequestAction RobloxJoinRequestAction `json:"roblox_join_request_action,omitempty"`

	// Variable Set, Delete
	VariableID        string                     `json:"variable_id,omitempty"`
	VariableScope     string                     `json:"variable_scope,omitempty"`
	VariableValue     string                     `json:"variable_value,omitempty"`
	VariableOperation provider.VariableOperation `json:"variable_operation,omitempty"`

	// Variable List
	VariableSort        provider.VariableListSort `json:"variable_sort,omitempty"`
	VariableScopePrefix string                    `json:"variable_scope_prefix,omitempty"`
	VariableLimit       string                    `json:"variable_limit,omitempty"`
	VariableSkip        string                    `json:"variable_skip,omitempty"`

	// HTTP Request
	HTTPRequestData *HTTPRequestData `json:"http_request_data,omitempty"`

	// Discord API Request
	DiscordAPIRequestData *DiscordAPIRequestData `json:"discord_api_request_data,omitempty"`

	// Webhook Verify
	WebhookVerifyPreset            string `json:"webhook_verify_preset,omitempty"`
	WebhookVerifyKey               string `json:"webhook_verify_key,omitempty"`
	WebhookVerifyAlgorithm         string `json:"webhook_verify_algorithm,omitempty"`
	WebhookVerifyMessage           string `json:"webhook_verify_message,omitempty"`
	WebhookVerifySignature         string `json:"webhook_verify_signature,omitempty"`
	WebhookVerifySignatureEncoding string `json:"webhook_verify_signature_encoding,omitempty"`

	// Webhook Response Create
	WebhookResponseStatus      string `json:"webhook_response_status,omitempty"`
	WebhookResponseContentType string `json:"webhook_response_content_type,omitempty"`
	WebhookResponseBody        string `json:"webhook_response_body,omitempty"`

	// Settings that no field above has, which blocks defined as data use (see
	// block_definitions.json). They are stored next to the others in the
	// node's data. Values are usually templates, but numbers, booleans and
	// lists are accepted too.
	Fields map[string]any `json:"-"`

	// AI Chat Completion
	AIChatCompletionData *AIChatCompletionData `json:"ai_chat_completion_data,omitempty"`

	// AI Choice, Check, Score
	AIDecisionData *AIDecisionData `json:"ai_decision_data,omitempty"`
	// AI Choice option
	AIChoiceName        string `json:"ai_choice_name,omitempty"`
	AIChoiceDescription string `json:"ai_choice_description,omitempty"`

	// AI Translate
	AITranslateData *AITranslateData `json:"ai_translate_data,omitempty"`

	// Random Generate
	RandomMode RandomMode `json:"random_mode,omitempty"`
	RandomMin  string     `json:"random_min,omitempty"`
	RandomMax  string     `json:"random_max,omitempty"`
	// Items of the item and items modes, one per line, or a list placeholder.
	RandomItems string `json:"random_items,omitempty"`
	// How many different items the items mode picks.
	RandomCount string `json:"random_count,omitempty"`

	// Event Entry
	EventType         string `json:"event_type,omitempty"`
	EventScheduleCron string `json:"event_schedule_cron,omitempty"`

	// Event Filter
	EventFilterTarget EventFilterTarget `json:"event_filter_target,omitempty"`
	EventFilterMode   ComparsionMode    `json:"event_filter_mode,omitempty"`
	EventFilterValue  string            `json:"event_filter_value,omitempty"`
	// More values to compare against. The event passes if it matches any of
	// the values, or with not equal if it matches none of them.
	EventFilterValues     []string `json:"event_filter_values,omitempty"`
	EventFilterIgnoreCase bool     `json:"event_filter_ignore_case,omitempty"`

	// Log
	LogLevel   provider.LogLevel `json:"log_level,omitempty"`
	LogMessage string            `json:"log_message,omitempty"`

	// Expression Evaluate
	Expression string `json:"expression,omitempty"`

	// Run JavaScript
	JavaScriptData *JavaScriptData `json:"javascript_data,omitempty"`

	// Value Lookup
	LookupValue      string         `json:"lookup_value,omitempty"`
	LookupMode       ComparsionMode `json:"lookup_mode,omitempty"`
	LookupIgnoreCase bool           `json:"lookup_ignore_case,omitempty"`
	LookupRows       []LookupRow    `json:"lookup_rows,omitempty"`
	LookupDefault    string         `json:"lookup_default,omitempty"`

	// Condition
	ConditionBaseValue      string         `json:"condition_base_value,omitempty"`
	ConditionAllowMultiple  bool           `json:"condition_allow_multiple,omitempty"`
	ConditionItemMode       ComparsionMode `json:"condition_item_mode,omitempty"`
	ConditionItemValue      string         `json:"condition_item_value,omitempty"`
	ConditionItemIgnoreCase bool           `json:"condition_item_ignore_case,omitempty"`
	// Loop
	LoopCount string `json:"loop_count,omitempty"`
	// Sleep
	SleepDurationSeconds string `json:"sleep_duration_seconds,omitempty"`

	// Wait for message, Wait for reaction
	WaitFrom           WaitFrom     `json:"wait_from,omitempty"`
	WaitLocation       WaitLocation `json:"wait_location,omitempty"`
	WaitTimeoutSeconds string       `json:"wait_timeout_seconds,omitempty"`
}

// flowNodeDataFields maps the JSON names of FlowNodeData's fields to their
// index, to tell them apart from the settings kept in Fields.
var flowNodeDataFields = func() map[string]int {
	res := make(map[string]int)
	t := reflect.TypeOf(FlowNodeData{})
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			res[name] = i
		}
	}
	return res
}()

// flowNodeDataFieldsFolded is flowNodeDataFields by lowercase name, as
// encoding/json matches keys to fields regardless of case.
var flowNodeDataFieldsFolded = func() map[string]int {
	res := make(map[string]int, len(flowNodeDataFields))
	for name, i := range flowNodeDataFields {
		res[strings.ToLower(name)] = i
	}
	return res
}()

func (d *FlowNodeData) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}

	dataType := reflect.TypeOf(*d)
	fixed := false
	for name, value := range raw {
		i, ok := flowNodeDataFieldsFolded[strings.ToLower(name)]
		if !ok {
			// Settings of blocks defined as data, kept as they are.
			if d.Fields == nil {
				d.Fields = make(map[string]any)
			}
			dec := json.NewDecoder(bytes.NewReader(value))
			// Keeps IDs written as numbers exact.
			dec.UseNumber()
			var v any
			if err := dec.Decode(&v); err != nil {
				return err
			}
			d.Fields[name] = v
			continue
		}

		// Text settings can come as a number or boolean, e.g. from the flow AI
		// or a block defined as data, whose settings accept both.
		if dataType.Field(i).Type.Kind() == reflect.String && len(value) > 0 && value[0] != '"' && string(value) != "null" {
			raw[name], _ = json.Marshal(string(value))
			fixed = true
		}
	}

	if fixed {
		var err error
		if b, err = json.Marshal(raw); err != nil {
			return err
		}
	}

	type plain FlowNodeData
	fields := d.Fields
	if err := json.Unmarshal(b, (*plain)(d)); err != nil {
		return err
	}
	d.Fields = fields
	return nil
}

func (d FlowNodeData) MarshalJSON() ([]byte, error) {
	type plain FlowNodeData
	b, err := json.Marshal(plain(d))
	if err != nil || len(d.Fields) == 0 {
		return b, err
	}

	names := make([]string, 0, len(d.Fields))
	for name := range d.Fields {
		if _, ok := flowNodeDataFields[name]; !ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)

	// Appended to the other fields' JSON, which stays exactly as it was.
	var buf bytes.Buffer
	buf.Write(b[:len(b)-1])
	for i, name := range names {
		value, err := json.Marshal(d.Fields[name])
		if err != nil {
			return nil, err
		}
		if i > 0 || len(b) > 2 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(name)
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// Setting returns a setting by its JSON name, from a field of FlowNodeData if
// one has that name, otherwise from Fields.
func (d FlowNodeData) Setting(name string) any {
	if i, ok := flowNodeDataFields[name]; ok {
		return reflect.ValueOf(d).Field(i).Interface()
	}
	return d.Fields[name]
}

func (d FlowNodeData) Validate(nodeType FlowNodeType) error {
	// We currently only validate data for entry nodes, as for the other nodes it's less critical that they are valid.

	return validation.ValidateStruct(&d,
		// Shared
		validation.Field(&d.TemporaryName,
			validation.Length(1, 32),
			validation.Match(resultKeyRe).Error("must be lowercase without special characters"),
		),

		// Command Entry
		validation.Field(&d.Name, validation.When(nodeType == FlowNodeTypeEntryCommand,
			validation.Required,
			notBlank,
			validation.Length(1, 32),
			validation.When(
				d.CommandType.Discord() == discord.ChatInputCommand,
				validation.Match(commandNameRe).
					Error("must be lowercase without special characters and up to two spaces"),
			),
		)),
		validation.Field(&d.CommandType, validation.When(nodeType == FlowNodeTypeEntryCommand,
			validation.In("", CommandTypeChatInput, CommandTypeUser, CommandTypeMessage),
		)),
		validation.Field(&d.Description, validation.When(
			nodeType == FlowNodeTypeEntryCommand &&
				d.CommandType.Discord() == discord.ChatInputCommand,
			validation.Required,
			notBlank,
			validation.Length(1, 100),
		)),
		validation.Field(&d.CommandArgumentOrder, validation.When(nodeType == FlowNodeTypeEntryCommand,
			validation.Length(0, 25),
		)),

		// Command Option
		validation.Field(&d.Name, validation.When(nodeType == FlowNodeTypeOptionCommandArgument,
			validation.Required,
			validation.Length(1, 32),
			validation.Match(commandOptionNameRe).
				Error("must be lowercase without special characters"),
		)),
		validation.Field(&d.Description, validation.When(nodeType == FlowNodeTypeOptionCommandArgument,
			validation.Required,
			notBlank,
			validation.Length(1, 100),
		)),
		validation.Field(&d.CommandArgumentMaxLength, validation.When(nodeType == FlowNodeTypeOptionCommandArgument,
			validation.Min(0),
			validation.Max(maxCommandArgumentLength),
		)),
		validation.Field(&d.CommandArgumentMinValue, validation.When(nodeType == FlowNodeTypeOptionCommandArgument,
			validation.Min(float64(-maxCommandArgumentNumber)),
			validation.Max(float64(maxCommandArgumentNumber)),
		)),
		validation.Field(&d.CommandArgumentMaxValue, validation.When(nodeType == FlowNodeTypeOptionCommandArgument,
			validation.Min(float64(-maxCommandArgumentNumber)),
			validation.Max(float64(maxCommandArgumentNumber)),
		)),

		// Event Entry
		validation.Field(&d.EventType, validation.When(nodeType == FlowNodeTypeEntryEvent,
			validation.Required,
		)),
		validation.Field(&d.Description, validation.When(nodeType == FlowNodeTypeEntryEvent,
			validation.Required,
			validation.Length(1, 100),
		)),
		validation.Field(&d.EventScheduleCron, validation.When(
			nodeType == FlowNodeTypeEntryEvent && d.EventType == EventTypeScheduleCron,
			validation.Required,
			validation.Length(1, 100),
			validation.By(func(value any) error {
				_, err := schedule.Parse(value.(string))
				return err
			}),
		)),

		// AI Chat Completion
		// Both AI node types read AIChatCompletionData, so both have to require
		// it -- the web search node is the more expensive of the two.
		validation.Field(&d.AIChatCompletionData, validation.When(
			nodeType == FlowNodeTypeActionAIChatCompletion ||
				nodeType == FlowNodeTypeActionAISearchWeb,
			validation.Required,
		)),

		// If
		validation.Field(&d.ConditionBaseValue, validation.When(
			nodeType == FlowNodeTypeControlIf,
			validation.Required,
			validation.By(func(value any) error {
				condition := value.(string)
				if condition != "true" && condition != "false" && !singlePlaceholderRe.MatchString(condition) {
					return errors.New("must be a single {{ }} placeholder")
				}
				return nil
			}),
		)),

		// AI Choice, Check, Score
		validation.Field(&d.AIDecisionData, validation.When(
			nodeType == FlowNodeTypeControlConditionAIChoice ||
				nodeType == FlowNodeTypeControlAICheck ||
				nodeType == FlowNodeTypeActionAIScore,
			validation.Required,
		)),

		// AI Translate
		validation.Field(&d.AITranslateData, validation.When(
			nodeType == FlowNodeTypeActionAITranslate,
			validation.Required,
		)),

		// Run JavaScript
		validation.Field(&d.JavaScriptData, validation.When(
			nodeType == FlowNodeTypeActionJavaScriptRun,
			validation.Required,
		)),

		// Expression Evaluate
		// Bounded for every node type rather than just entry nodes: an oversized
		// expression is a resource-exhaustion risk at execution time, not just a
		// correctness problem. eval enforces the same limit as a backstop for
		// flows stored before this check existed.
		validation.Field(&d.Expression, validation.Length(0, eval.MaxExpressionLength)),

		// Random Generate
		validation.Field(&d.RandomItems, validation.Length(0, maxRandomItemsLength)),

		// Value Lookup
		// An empty mode means ComparsionModeEqual, the default the editor shows.
		validation.Field(&d.LookupValue, validation.Length(0, maxLookupTextLength)),
		validation.Field(&d.LookupMode, validation.When(nodeType == FlowNodeTypeActionValueLookup,
			validation.In(ComparsionModeEqual, ComparsionModeContains, ComparsionModeStartsWith),
		)),
		validation.Field(&d.LookupRows, validation.Length(0, maxLookupRows)),
		validation.Field(&d.LookupDefault, validation.Length(0, maxLookupTextLength)),

		// Variable List
		// An empty sort means VariableListSortValueDesc, the default the
		// editor shows.
		validation.Field(&d.VariableSort, validation.When(nodeType == FlowNodeTypeActionVariableList,
			validation.In(anys(provider.VariableListSorts)...),
		)),

		// Command Cooldown
		// An empty scope means CooldownScopeUser, the default the editor shows.
		validation.Field(&d.CooldownScope, validation.When(nodeType == FlowNodeTypeOptionCommandCooldown,
			validation.In(CooldownScopeUser, CooldownScopeGuild, CooldownScopeGlobal),
		)),
		validation.Field(&d.CooldownDurationSeconds, validation.When(nodeType == FlowNodeTypeOptionCommandCooldown,
			validation.Required,
			validation.By(func(value any) error {
				// Placeholders can only be checked when the flow runs.
				if singlePlaceholderRe.MatchString(value.(string)) {
					return nil
				}
				_, err := parseCooldownDuration(value.(string))
				return err
			}),
		)),
		validation.Field(&d.CooldownMessage, validation.Length(0, 2000)),
	)
}

// maxRandomItemsLength is the longest list of items a Generate Random Value
// block can have, in characters.
const maxRandomItemsLength = 10000

// maxRandomCount is the most items the items mode of a Generate Random Value
// block picks at once.
const maxRandomCount = 100

// maxCooldownDuration is the longest cooldown a cooldown block can have.
// Cooldowns are kept in memory and reset when Kite restarts, so they have to
// stay short. Longer cooldowns, like daily rewards, should use stored
// variables instead.
const maxCooldownDuration = time.Hour

// parseCooldownDuration parses a cooldown duration given in whole seconds.
// Empty, invalid, fractional, non-positive and too long durations are errors
// rather than silently disabling the cooldown.
func parseCooldownDuration(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, errors.New("cooldown duration is empty")
	}

	seconds, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, errors.New("cooldown duration must be a whole number of seconds")
	}

	// Checked before converting, huge values overflow time.Duration.
	maxSeconds := int64(maxCooldownDuration / time.Second)
	if seconds < 1 || seconds > maxSeconds {
		return 0, fmt.Errorf("cooldown duration must be between 1 and %d seconds", maxSeconds)
	}

	return time.Duration(seconds) * time.Second, nil
}

type CooldownScope string

const (
	CooldownScopeUser   CooldownScope = "user"
	CooldownScopeGuild  CooldownScope = "guild"
	CooldownScopeGlobal CooldownScope = "global"
)

type ComparsionMode string

const (
	ComparsionModeEqual              ComparsionMode = "equal"
	ComparsionModeNotEqual           ComparsionMode = "not_equal"
	ComparsionModeGreaterThan        ComparsionMode = "greater_than"
	ComparsionModeGreaterThanOrEqual ComparsionMode = "greater_than_or_equal"
	ComparsionModeLessThan           ComparsionMode = "less_than"
	ComparsionModeLessThanOrEqual    ComparsionMode = "less_than_or_equal"
	ComparsionModeContains           ComparsionMode = "contains"
	ComparsionModeStartsWith         ComparsionMode = "starts_with"
	ComparsionModeEndsWith           ComparsionMode = "ends_with"

	// Lists of values, separated by commas in event filters and by lines in
	// compare conditions
	ComparsionModeOneOf       ComparsionMode = "one_of"
	ComparsionModeNotOneOf    ComparsionMode = "not_one_of"
	ComparsionModeContainsAny ComparsionMode = "contains_any"

	// User condition
	ComparsionModeHasRole          ComparsionMode = "has_role"
	ComparsionModeNotHasRole       ComparsionMode = "not_has_role"
	ComparsionModeHasPermission    ComparsionMode = "has_permission"
	ComparsionModeNotHasPermission ComparsionMode = "not_has_permission"
)

type CommandArgumentType string

const (
	CommandArgumentTypeString      CommandArgumentType = "string"
	CommandArgumentTypeInteger     CommandArgumentType = "integer"
	CommandArgumentTypeBoolean     CommandArgumentType = "boolean"
	CommandArgumentTypeUser        CommandArgumentType = "user"
	CommandArgumentTypeRole        CommandArgumentType = "role"
	CommandArgumentTypeChannel     CommandArgumentType = "channel"
	CommandArgumentTypeMentionable CommandArgumentType = "mentionable"
	CommandArgumentTypeNumber      CommandArgumentType = "number"
	CommandArgumentTypeAttachment  CommandArgumentType = "attachment"
)

type CommandContextType string

const (
	CommandContextTypeGuild          CommandContextType = "guild"
	CommandContextTypeBotDM          CommandContextType = "bot_dm"
	CommandContextTypePrivateChannel CommandContextType = "private_channel"
)

type CommandType string

const (
	CommandTypeChatInput CommandType = "chat_input"
	CommandTypeUser      CommandType = "user"
	CommandTypeMessage   CommandType = "message"
)

// Discord is the type of the command in Discord. Commands saved before there
// were types have none and are slash commands.
func (t CommandType) Discord() discord.CommandType {
	switch t {
	case CommandTypeUser:
		return discord.UserCommand
	case CommandTypeMessage:
		return discord.MessageCommand
	default:
		return discord.ChatInputCommand
	}
}

type CommandDisabledIntegrationType string

const (
	CommandDisabledIntegrationTypeGuildInstall CommandDisabledIntegrationType = "guild_install"
	CommandDisabledIntegrationTypeUserInstall  CommandDisabledIntegrationType = "user_install"
)

// WaitFrom is whose message or reaction a wait block waits for.
type WaitFrom string

const (
	// WaitFromUser waits for the user in user_target, or the user the flow
	// runs for. It's the default.
	WaitFromUser WaitFrom = "user"
	// WaitFromAnyone waits for anyone but bots.
	WaitFromAnyone WaitFrom = "anyone"
)

// WaitLocation is where a wait block waits.
type WaitLocation string

const (
	// WaitLocationChannel waits in channel_target, or the channel the flow
	// runs in. It's the default.
	WaitLocationChannel WaitLocation = "channel"
	// WaitLocationDM waits in the DMs of the user with the bot.
	WaitLocationDM WaitLocation = "dm"
)

type EventFilterTarget string

const (
	EventFilterTypeMessageContent       EventFilterTarget = "message_content"
	EventFilterTypeUserID               EventFilterTarget = "user_id"
	EventFilterTypeGuildID              EventFilterTarget = "guild_id"
	EventFilterTypeChannelID            EventFilterTarget = "channel_id"
	EventFilterTypeMessageID            EventFilterTarget = "message_id"
	EventFilterTypeRoleID               EventFilterTarget = "role_id"
	EventFilterTypeEmoji                EventFilterTarget = "emoji"
	EventFilterTypeMessageHasAttachment EventFilterTarget = "message_has_attachment"
	EventFilterTypeMessageMentionsBot   EventFilterTarget = "message_mentions_bot"
	EventFilterTypeUserIsBot            EventFilterTarget = "user_is_bot"
	// The action of an audit log entry, see auditlog.Action.
	EventFilterTypeAuditLogAction   EventFilterTarget = "audit_log_action"
	EventFilterTypeVoiceStateAction EventFilterTarget = "voice_state_action"
	// The action AutoMod took, see guildevent.AutoModAction.ActionName.
	EventFilterTypeAutoModAction EventFilterTarget = "automod_action"
)

type RandomMode string

const (
	// Empty is the number mode too, as blocks from before the item mode have
	// no mode.
	RandomModeNumber RandomMode = "number"
	RandomModeItem   RandomMode = "item"
	// Several different items, see randomItems.
	RandomModeItems RandomMode = "items"
)

type RobloxLookupType string

const (
	RobloxLookupTypeID   RobloxLookupType = "id"
	RobloxLookupTypeName RobloxLookupType = "username"
)

type RobloxGroupRoleMode string

const (
	// The member has only this role afterwards.
	RobloxGroupRoleModeSet    RobloxGroupRoleMode = "set"
	RobloxGroupRoleModeAdd    RobloxGroupRoleMode = "add"
	RobloxGroupRoleModeRemove RobloxGroupRoleMode = "remove"
)

type RobloxJoinRequestAction string

const (
	RobloxJoinRequestActionAccept  RobloxJoinRequestAction = "accept"
	RobloxJoinRequestActionDecline RobloxJoinRequestAction = "decline"
)

// maxLookupRows is the most rows a lookup block can have. Every row's key is
// evaluated until one matches, so it bounds the work of a single block.
const maxLookupRows = 500

const (
	maxLookupKeyLength  = 500
	maxLookupTextLength = 2000
)

// LookupRow is a row of a lookup block's table, mapping a key to the value
// the block returns when the key matches.
type LookupRow struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (r LookupRow) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Key, validation.Required, validation.Length(1, maxLookupKeyLength)),
		validation.Field(&r.Value, validation.Length(0, maxLookupTextLength)),
	)
}

type CommandArgumentChoiceData struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

type StatusData struct {
	Status        string `json:"status,omitempty"`
	ActivityType  int    `json:"activity_type,omitempty"`
	ActivityName  string `json:"activity_name,omitempty"`
	ActivityState string `json:"activity_state,omitempty"`
	ActivityURL   string `json:"activity_url,omitempty"`
}

// ServerProfileData is the bot's profile in one server. A field that isn't set
// stays as it is, and one that's empty resets to the bot's own profile.
type ServerProfileData struct {
	Nick      *string `json:"nick,omitempty"`
	AvatarURL *string `json:"avatar_url,omitempty"`
	BannerURL *string `json:"banner_url,omitempty"`
	Bio       *string `json:"bio,omitempty"`
	// NameStyle changes the style of the bot's name, the bot's own has none.
	NameStyle *NameStyleData `json:"name_style,omitempty"`
	// Reset resets the whole profile to the bot's own, the other fields are
	// ignored then.
	Reset bool `json:"reset,omitempty"`
}

type NameStyleData struct {
	// Font and Effect are keys of provider.NameStyleFonts and
	// provider.NameStyleEffects.
	Font   string `json:"font"`
	Effect string `json:"effect"`
	// Colors are hex colors like #5865F2 or numbers, with placeholders.
	Colors []string `json:"colors"`
}

type ChannelData struct {
	Name                 string                    `json:"name,omitempty"`
	Type                 int                       `json:"type,omitempty"`
	Topic                string                    `json:"topic,omitempty"`
	NSFW                 bool                      `json:"nsfw,omitempty"`
	ParentID             string                    `json:"parent,omitempty"`
	Bitrate              string                    `json:"bitrate,omitempty"`
	UserLimit            string                    `json:"user_limit,omitempty"`
	Position             string                    `json:"position,omitempty"`
	RateLimitPerUser     string                    `json:"rate_limit_per_user,omitempty"`
	PermissionOverwrites []PermissionOverwriteData `json:"permission_overwrites,omitempty"`

	// Thread specific, nil for Discord's default, which is invitable
	Invitable *bool `json:"invitable,omitempty"`
	// Thread specific, for editing a thread, nil leaves them as they are
	Archived *bool `json:"archived,omitempty"`
	Locked   *bool `json:"locked,omitempty"`

	// Forum post specific, names or IDs of the forum's tags separated by
	// commas
	AppliedTags string `json:"applied_tags,omitempty"`
}

func (d *ChannelData) ToCreateChannelData(ctx context.Context, evalCtx eval.Context) (api.CreateChannelData, error) {
	res := api.CreateChannelData{
		Type:       discord.ChannelType(d.Type),
		NSFW:       d.NSFW,
		Overwrites: make([]discord.Overwrite, 0, len(d.PermissionOverwrites)),
	}

	name, err := eval.EvalTemplate(ctx, d.Name, evalCtx)
	if err != nil {
		return res, err
	}
	res.Name = name.String()

	// Fields the selected channel type doesn't support are dropped rather than
	// sent. The editor only hides their inputs when the type changes, so a
	// value entered beforehand survives in the stored data, and Discord
	// rejects the whole request for e.g. a topic on a voice channel.
	topic, err := eval.EvalTemplate(ctx, d.Topic, evalCtx)
	if err != nil {
		return res, err
	}
	if channelTypeSupportsTopic(res.Type) {
		res.Topic = topic.String()
	}

	parentID, err := eval.EvalTemplate(ctx, d.ParentID, evalCtx)
	if err != nil {
		return res, err
	}
	res.CategoryID = discord.ChannelID(parentID.Snowflake())

	bitrate, err := eval.EvalTemplate(ctx, d.Bitrate, evalCtx)
	if err != nil {
		return res, err
	}
	userLimit, err := eval.EvalTemplate(ctx, d.UserLimit, evalCtx)
	if err != nil {
		return res, err
	}
	if channelTypeSupportsVoice(res.Type) {
		res.VoiceBitrate = uint(bitrate.Int())
		res.VoiceUserLimit = uint(userLimit.Int())
	}

	position, err := eval.EvalTemplate(ctx, d.Position, evalCtx)
	if err != nil {
		return res, err
	}
	// An empty position keeps the channel where it is, 0 would move it to the
	// top.
	if raw := strings.TrimSpace(position.String()); raw != "" {
		pos, err := strconv.Atoi(raw)
		if err != nil {
			return res, fmt.Errorf("position %q is not a whole number", raw)
		}
		res.Position = option.NewInt(pos)
	}

	if channelTypeSupportsRateLimitPerUser(res.Type) {
		seconds, ok, err := d.EvalRateLimitPerUser(ctx, evalCtx)
		if err != nil {
			return res, err
		}
		if ok {
			res.UserRateLimit = discord.Seconds(seconds)
		}
	}

	for _, overwrite := range d.PermissionOverwrites {
		id, err := eval.EvalTemplate(ctx, overwrite.ID, evalCtx)
		if err != nil {
			return res, err
		}

		allow, err := eval.EvalTemplate(ctx, overwrite.Allow, evalCtx)
		if err != nil {
			return res, err
		}

		deny, err := eval.EvalTemplate(ctx, overwrite.Deny, evalCtx)
		if err != nil {
			return res, err
		}

		res.Overwrites = append(res.Overwrites, discord.Overwrite{
			ID:    discord.Snowflake(id.Snowflake()),
			Type:  discord.OverwriteType(overwrite.Type),
			Allow: discord.Permissions(allow.Int()),
			Deny:  discord.Permissions(deny.Int()),
		})
	}

	return res, nil
}

// channelMaxRateLimitPerUser is the longest slowmode Discord allows (6 hours).
const channelMaxRateLimitPerUser = 21600

// EvalRateLimitPerUser evaluates the slowmode in seconds. ok is false when the
// setting is left empty. 0 is a valid value and turns slowmode off.
func (d *ChannelData) EvalRateLimitPerUser(ctx context.Context, evalCtx eval.Context) (seconds int, ok bool, err error) {
	if d.RateLimitPerUser == "" {
		return 0, false, nil
	}

	value, err := eval.EvalTemplate(ctx, d.RateLimitPerUser, evalCtx)
	if err != nil {
		return 0, false, err
	}

	seconds, err = strconv.Atoi(strings.TrimSpace(value.String()))
	if err != nil {
		return 0, false, fmt.Errorf("slowmode %q is not a whole number of seconds", value.String())
	}
	if seconds < 0 || seconds > channelMaxRateLimitPerUser {
		return 0, false, fmt.Errorf("slowmode must be between 0 and %d seconds, got %d", channelMaxRateLimitPerUser, seconds)
	}

	return seconds, true, nil
}

type PermissionOverwriteData struct {
	ID    string `json:"id,omitempty"`
	Type  int    `json:"type,omitempty"`
	Allow string `json:"allow,omitempty"`
	Deny  string `json:"deny,omitempty"`
}

type RoleData struct {
	Name        string `json:"name,omitempty"`
	Color       int    `json:"color,omitempty"`
	Hoist       bool   `json:"hoist,omitempty"`
	Permissions int    `json:"permissions,omitempty"`
	Position    int    `json:"position,omitempty"`
}

type MemberData struct {
	Nick *string `json:"nick,omitempty"`
}

type EmojiData struct {
	ID string `json:"id,omitempty"`
	// Name is the name of a custom emoji or the unicode of a standard emoji.
	Name string `json:"name,omitempty"`
}

type PollData struct {
	Question string           `json:"question,omitempty"`
	Answers  []PollAnswerData `json:"answers,omitempty"`
	// DurationHours is how long the poll is open for. Empty means 24 hours.
	DurationHours    string `json:"duration_hours,omitempty"`
	AllowMultiselect bool   `json:"allow_multiselect,omitempty"`
}

type PollAnswerData struct {
	Text  string     `json:"text,omitempty"`
	Emoji *EmojiData `json:"emoji,omitempty"`
}

// Discord's limits for polls.
const (
	pollQuestionMaxLength    = 300
	pollAnswerMaxLength      = 55
	pollMaxAnswers           = 10
	pollDefaultDurationHours = 24
	pollMaxDurationHours     = 768
)

// ToCreatePollData evaluates the templates of the poll and checks it against
// Discord's limits, so a bad poll fails with a readable error instead of a
// generic 400 from Discord.
//
// Answers that are empty after evaluation are skipped, so optional command
// arguments can be used as answers.
func (d *PollData) ToCreatePollData(ctx context.Context, evalCtx eval.Context) (provider.CreatePollData, error) {
	res := provider.CreatePollData{
		AllowMultiselect: d.AllowMultiselect,
		LayoutType:       provider.PollLayoutTypeDefault,
	}

	question, err := eval.EvalTemplate(ctx, d.Question, evalCtx)
	if err != nil {
		return res, err
	}
	res.Question.Text = strings.TrimSpace(question.String())
	if res.Question.Text == "" {
		return res, fmt.Errorf("poll question must not be empty")
	}
	if n := utf8.RuneCountInString(res.Question.Text); n > pollQuestionMaxLength {
		return res, fmt.Errorf("poll question is %d characters long, the maximum is %d", n, pollQuestionMaxLength)
	}

	for i, answer := range d.Answers {
		text, err := eval.EvalTemplate(ctx, answer.Text, evalCtx)
		if err != nil {
			return res, err
		}

		media := provider.PollMedia{Text: strings.TrimSpace(text.String())}
		if media.Text == "" {
			continue
		}
		if n := utf8.RuneCountInString(media.Text); n > pollAnswerMaxLength {
			return res, fmt.Errorf("poll answer %d is %d characters long, the maximum is %d", i+1, n, pollAnswerMaxLength)
		}

		if answer.Emoji != nil {
			// Discord wants only the ID for custom emojis and only the name
			// for standard ones.
			if answer.Emoji.ID != "" {
				id, err := discord.ParseSnowflake(answer.Emoji.ID)
				if err != nil {
					return res, fmt.Errorf("poll answer %d has an invalid emoji ID: %w", i+1, err)
				}
				media.Emoji = &provider.PollEmoji{ID: discord.EmojiID(id)}
			} else if answer.Emoji.Name != "" {
				media.Emoji = &provider.PollEmoji{Name: answer.Emoji.Name}
			}
		}

		res.Answers = append(res.Answers, provider.PollAnswer{PollMedia: media})
	}

	if len(res.Answers) == 0 {
		return res, fmt.Errorf("poll must have at least one answer")
	}
	if len(res.Answers) > pollMaxAnswers {
		return res, fmt.Errorf("poll has %d answers, the maximum is %d", len(res.Answers), pollMaxAnswers)
	}

	res.Duration = pollDefaultDurationHours
	if d.DurationHours != "" {
		duration, err := eval.EvalTemplate(ctx, d.DurationHours, evalCtx)
		if err != nil {
			return res, err
		}

		hours, err := strconv.Atoi(strings.TrimSpace(duration.String()))
		if err != nil {
			return res, fmt.Errorf("poll duration %q is not a whole number of hours", duration.String())
		}
		if hours < 1 || hours > pollMaxDurationHours {
			return res, fmt.Errorf("poll duration must be between 1 and %d hours, got %d", pollMaxDurationHours, hours)
		}
		res.Duration = hours
	}

	return res, nil
}

type ModalData struct {
	Title      string               `json:"title,omitempty"`
	Components []ModalComponentData `json:"components,omitempty"`
}

// ModalComponentData is one component of a modal. The modal's components are
// labels and text displays, and a label holds the one input it describes in
// Components.
//
// Modals saved before labels existed have no type at either level. Their
// components are labels whose text input carries the label text itself.
type ModalComponentData struct {
	Type        string `json:"type,omitempty"`
	CustomID    string `json:"custom_id,omitempty"`
	Style       int    `json:"style,omitempty"`
	Label       string `json:"label,omitempty"`
	Description string `json:"description,omitempty"`
	// Content is the markdown shown by a text display.
	Content   string `json:"content,omitempty"`
	MinLength int    `json:"min_length,omitempty"`
	MaxLength int    `json:"max_length,omitempty"`
	// MinValues and MaxValues limit how many options can be picked in a
	// select menu or checkbox group, or how many files can be uploaded.
	MinValues int  `json:"min_values,omitempty"`
	MaxValues int  `json:"max_values,omitempty"`
	Required  bool `json:"required,omitempty"`
	// Value is the text a text input starts with, or the color a color
	// picker starts with, like #5865F2.
	Value        string                     `json:"value,omitempty"`
	Placeholder  string                     `json:"placeholder,omitempty"`
	Options      []ModalComponentOptionData `json:"options,omitempty"`
	ChannelTypes []int                      `json:"channel_types,omitempty"`
	// Default is whether a checkbox starts checked.
	Default    bool                 `json:"default,omitempty"`
	Components []ModalComponentData `json:"components,omitempty"`
}

type ModalComponentOptionData struct {
	Label       string `json:"label,omitempty"`
	Value       string `json:"value,omitempty"`
	Description string `json:"description,omitempty"`
	Default     bool   `json:"default,omitempty"`
	// Emoji is shown next to the label. Only the options of select menus
	// can have one.
	Emoji *EmojiData `json:"emoji,omitempty"`
}

const (
	ModalComponentTypeLabel             = "label"
	ModalComponentTypeTextDisplay       = "text_display"
	ModalComponentTypeTextInput         = "text_input"
	ModalComponentTypeStringSelect      = "string_select"
	ModalComponentTypeUserSelect        = "user_select"
	ModalComponentTypeRoleSelect        = "role_select"
	ModalComponentTypeMentionableSelect = "mentionable_select"
	ModalComponentTypeChannelSelect     = "channel_select"
	ModalComponentTypeRadioGroup        = "radio_group"
	ModalComponentTypeCheckboxGroup     = "checkbox_group"
	ModalComponentTypeCheckbox          = "checkbox"
	ModalComponentTypeFileUpload        = "file_upload"
	ModalComponentTypeColorPicker       = "color_picker"
)

type HTTPRequestData struct {
	URL      string                    `json:"url,omitempty"`
	Method   string                    `json:"method,omitempty"`
	Headers  []HTTPRequestDataKeyValue `json:"headers,omitempty"`
	Query    []HTTPRequestDataKeyValue `json:"query,omitempty"`
	BodyJSON json.RawMessage           `json:"body_json,omitempty"`
}

type HTTPRequestDataKeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type DiscordAPIRequestData struct {
	// Operation is the operationId of the endpoint in Discord's OpenAPI spec.
	Operation  string                    `json:"operation,omitempty"`
	PathParams []HTTPRequestDataKeyValue `json:"path_params,omitempty"`
	Query      []HTTPRequestDataKeyValue `json:"query,omitempty"`
	BodyJSON   json.RawMessage           `json:"body_json,omitempty"`
}

type AIChatCompletionData struct {
	Model               string `json:"model,omitempty"`
	SystemPrompt        string `json:"system_prompt,omitempty"`
	Prompt              string `json:"prompt,omitempty"`
	MaxCompletionTokens string `json:"max_completion_tokens,omitempty"`
}

type AIDecisionData struct {
	Question string `json:"question,omitempty"`
	// What the question is about, like a message.
	Input string `json:"input,omitempty"`
	// Choice: below this confidence, from 0 to 1, the else branch runs.
	MinConfidence string `json:"min_confidence,omitempty"`
	// Check: the probability of yes from which the yes branch runs, and
	// below which the no branch runs. In between, the unsure branch runs.
	// An unset one is the other one, and both default to 0.5.
	YesThreshold string `json:"yes_threshold,omitempty"`
	NoThreshold  string `json:"no_threshold,omitempty"`
	// Score: the levels, lowest first.
	Levels []string `json:"levels,omitempty"`
}

type JavaScriptData struct {
	// The body of a function with the parameter input. Placeholders in it
	// aren't evaluated, they would let anyone who can put text in them run
	// code. Values go in through inputs.
	Code   string            `json:"code,omitempty"`
	Inputs []JavaScriptInput `json:"inputs,omitempty"`
	// The stored variables the code can use, by the names it uses for them.
	Variables []JavaScriptVariable `json:"variables,omitempty"`
}

// MaxJavaScriptVariables is how many stored variables a Run JavaScript block
// can use.
const MaxJavaScriptVariables = 10

// JavaScriptVariable is a stored variable the code uses as name, like
// variables.get({name: "xp"}). The name stays the same when the variable is
// renamed, or gets another ID when a template is added.
type JavaScriptVariable struct {
	Name       string `json:"name"`
	VariableID string `json:"variable_id,omitempty"`
}

type JavaScriptInput struct {
	// Property of input in the code.
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
}

func (d JavaScriptData) Validate() error {
	return validation.ValidateStruct(&d,
		validation.Field(&d.Code, validation.Required, validation.Length(1, js.MaxCodeLength)),
		validation.Field(&d.Inputs, validation.Length(0, js.MaxInputs), validation.By(func(value any) error {
			names := map[string]bool{}
			for _, input := range value.([]JavaScriptInput) {
				if !ParameterKeyPattern.MatchString(input.Name) || len(input.Name) > 32 {
					return fmt.Errorf("input name %q must start with a letter or _ and have up to 32 letters, digits and _", input.Name)
				}
				if names[input.Name] {
					return fmt.Errorf("input name %q is used twice", input.Name)
				}
				names[input.Name] = true
			}
			return nil
		})),
		validation.Field(&d.Variables, validation.Length(0, MaxJavaScriptVariables), validation.By(func(value any) error {
			names := map[string]bool{}
			for _, v := range value.([]JavaScriptVariable) {
				if !ParameterKeyPattern.MatchString(v.Name) || len(v.Name) > 32 {
					return fmt.Errorf("variable name %q must start with a letter or _ and have up to 32 letters, digits and _", v.Name)
				}
				if names[v.Name] {
					return fmt.Errorf("variable name %q is used twice", v.Name)
				}
				names[v.Name] = true
			}
			return nil
		})),
	)
}

// VariableIDs are the IDs of the stored variables the block uses: its
// variable_id, and those of a Run JavaScript block's variables.
func (d FlowNodeData) VariableIDs() []string {
	var ids []string
	if d.VariableID != "" {
		ids = append(ids, d.VariableID)
	}
	if d.JavaScriptData != nil {
		for _, v := range d.JavaScriptData.Variables {
			if v.VariableID != "" {
				ids = append(ids, v.VariableID)
			}
		}
	}
	return ids
}

// RemapVariableIDs replaces each ID of VariableIDs with what f returns for
// it, like when a template's variables get the IDs of the app's.
func (d *FlowNodeData) RemapVariableIDs(f func(id string) (string, error)) error {
	var err error
	if d.VariableID != "" {
		if d.VariableID, err = f(d.VariableID); err != nil {
			return err
		}
	}
	if d.JavaScriptData != nil {
		for i, v := range d.JavaScriptData.Variables {
			if v.VariableID == "" {
				continue
			}
			if d.JavaScriptData.Variables[i].VariableID, err = f(v.VariableID); err != nil {
				return err
			}
		}
	}
	return nil
}

type AITranslateData struct {
	Text string `json:"text,omitempty"`
	// A code of aiTranslateLanguages, or a placeholder that becomes one.
	Language string `json:"language,omitempty"`
}

func (d AITranslateData) Validate() error {
	return validation.ValidateStruct(&d,
		validation.Field(&d.Text, validation.Required, validation.Length(1, aiTranslateMaxLength)),
		validation.Field(&d.Language, validation.Required, validation.By(func(value any) error {
			language := value.(string)
			if _, ok := aiTranslateLanguages[language]; !ok && !singlePlaceholderRe.MatchString(language) {
				return errors.New("unsupported language")
			}
			return nil
		})),
	)
}

// aiTranslateLanguages are the languages AI Translate translates to, by the
// code a block stores. Mirrors translateLanguages in
// kite-web/src/lib/flow/translateLanguages.ts.
var aiTranslateLanguages = map[string]string{
	"ar":    "Arabic",
	"bg":    "Bulgarian",
	"cs":    "Czech",
	"da":    "Danish",
	"de":    "German",
	"el":    "Greek",
	"en":    "English",
	"es":    "Spanish",
	"fi":    "Finnish",
	"fil":   "Filipino",
	"fr":    "French",
	"he":    "Hebrew",
	"hi":    "Hindi",
	"hr":    "Croatian",
	"hu":    "Hungarian",
	"id":    "Indonesian",
	"it":    "Italian",
	"ja":    "Japanese",
	"ko":    "Korean",
	"lt":    "Lithuanian",
	"ms":    "Malay",
	"nl":    "Dutch",
	"no":    "Norwegian",
	"pl":    "Polish",
	"pt-BR": "Portuguese (Brazil)",
	"pt-PT": "Portuguese (Portugal)",
	"ro":    "Romanian",
	"ru":    "Russian",
	"sv":    "Swedish",
	"th":    "Thai",
	"tr":    "Turkish",
	"uk":    "Ukrainian",
	"vi":    "Vietnamese",
	"zh-CN": "Chinese (Simplified)",
	"zh-TW": "Chinese (Traditional)",
}

// aiTranslateLanguageCode returns the code of aiTranslateLanguages that s is,
// ignoring case, as placeholders can hold codes like pt-br or EN.
func aiTranslateLanguageCode(s string) (string, bool) {
	for code := range aiTranslateLanguages {
		if strings.EqualFold(code, s) {
			return code, true
		}
	}
	return "", false
}

const (
	AIModelSmall  = "small"
	AIModelMedium = "medium"
	AIModelLarge  = "large"
)

type aiModelTier struct {
	Model           string
	ReasoningEffort string
	// MaxInputLength bounds the bytes of the prompt and system prompt together,
	// so the input steps of one block fit the credits limit of a run.
	MaxInputLength int
	aiModelCost
}

// Credits for a plain completion versus one with web search. A search costs
// $0.001 through OpenRouter, or $0.01 with OpenAI's own search, plus about
// 3,000 tokens of results.
type aiModelCost struct {
	Chat   int
	Search int
}

// aiMaxWebSearches bounds what one web search block costs, since every search
// is billed per call. The tiers' Search credits assume it.
const aiMaxWebSearches = 1

// aiDefaultOutputTokens and aiMaxOutputTokens cap reasoning and answer
// together. Reasoning isn't given extra room on top: the model spends whatever
// is left on the answer, so any allowance would let answers run past the
// block's max_completion_tokens.
const (
	aiDefaultOutputTokens = aiOutputStepTokens
	aiMaxOutputTokens     = 1000
)

// A block's credits cover one step of input and one of output. Every further
// step costs the tier's Chat credits again, as it costs Kite about as much as
// the first: 8,000 bytes are about 2,000 tokens, which cost about as much as
// 500 output tokens.
const (
	aiInputStepLength  = 8000
	aiOutputStepTokens = 500
)

// extraStepCredits prices the steps of n after the first.
func (t aiModelTier) extraStepCredits(n int, stepSize int) int {
	return t.Chat * (max(0, n-1) / stepSize)
}

// AI blocks store a tier rather than a model, so the model behind a tier can
// be swapped for a newer or cheaper one without touching stored flows.
//
// aiModelTiers is the single source of truth for both the save-time allowlist
// and metering. Pricing used to be a switch with a cheap default arm, which
// meant any model not named in it billed the tenant at the floor while the
// operator paid the real rate on their own API key. A model swapped in here has
// to fit its tier's credits; change the credits deliberately if it doesn't.
// AI Translate runs on the model of AIModelSmall, so it has to fit that block's
// credits too.
var aiModelTiers = map[string]aiModelTier{
	AIModelSmall: {
		Model:           "gpt-6-luna",
		ReasoningEffort: "none",
		MaxInputLength:  64000,
		aiModelCost:     aiModelCost{Chat: 5, Search: 250},
	},
	AIModelMedium: {
		Model:           "gpt-6-luna",
		ReasoningEffort: "low",
		MaxInputLength:  64000,
		aiModelCost:     aiModelCost{Chat: 20, Search: 300},
	},
	AIModelLarge: {
		Model:           "gpt-6.1-terra",
		ReasoningEffort: "none",
		MaxInputLength:  8000,
		aiModelCost:     aiModelCost{Chat: 100, Search: 600},
	},
}

// aiModelAliases maps what flows stored before tiers existed. Those flows are
// still in the database and in message components, and a block keeps its old
// value until someone edits it, so these can't be dropped. The empty string is
// an unset model. The editor saved gpt-5.4-nano for its "gpt-5-nano" option
// from May to August 2026.
var aiModelAliases = map[string]string{
	"":             AIModelSmall,
	"gpt-4o-mini":  AIModelSmall,
	"gpt-4.1-nano": AIModelSmall,
	"gpt-5-nano":   AIModelSmall,
	"gpt-5.4-nano": AIModelSmall,
	"gpt-4.1-mini": AIModelMedium,
	"gpt-4.1":      AIModelLarge,
}

// resolveAIModel returns the tier a stored model value runs as.
func resolveAIModel(model string) (aiModelTier, bool) {
	if tier, ok := aiModelAliases[model]; ok {
		model = tier
	}
	tier, ok := aiModelTiers[model]
	return tier, ok
}

// maxAIModelCost is the ceiling of aiModelTiers, taken per field so it does not
// depend on one tier being the most expensive for both.
var maxAIModelCost = func() aiModelCost {
	var ceiling aiModelCost
	for _, t := range aiModelTiers {
		ceiling.Chat = max(ceiling.Chat, t.Chat)
		ceiling.Search = max(ceiling.Search, t.Search)
	}
	return ceiling
}()

// AICreditsCost prices one AI node before it runs: its first input and output
// step.
//
// Unknown models are charged the most expensive tier rather than the least, so
// anything that reaches execution without passing the allowlist -- a flow saved
// before it existed, or one embedded in a message, which the API does not
// validate -- is over-charged rather than run for free.
func AICreditsCost(model string, webSearch bool) int {
	cost := maxAIModelCost
	if tier, ok := resolveAIModel(model); ok {
		cost = tier.aiModelCost
	}

	if webSearch {
		return cost.Search
	}
	return cost.Chat
}

func (d AIChatCompletionData) Validate() error {
	return validation.ValidateStruct(&d,
		validation.Field(&d.Model, validation.By(func(value any) error {
			if _, ok := resolveAIModel(value.(string)); !ok {
				return errors.New("unsupported model")
			}
			return nil
		})),
		validation.Field(&d.Prompt, validation.Required, validation.Length(1, 4000)),
	)
}

type FlowNodePosition struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type FlowEdge struct {
	ID           string      `json:"id"`
	Type         string      `json:"type,omitempty"`
	Source       string      `json:"source"`
	Target       string      `json:"target"`
	SourceHandle null.String `json:"sourceHandle,omitempty"`
	TargetHandle null.String `json:"targetHandle,omitempty"`
}

func (e FlowEdge) Validate() error {
	return validation.ValidateStruct(&e,
		validation.Field(&e.ID, validation.Required),
		validation.Field(&e.Source, validation.Required),
		validation.Field(&e.Target, validation.Required),
	)
}

// guildMediaChannel is Discord's media channel type, which arikawa doesn't
// define yet.
const guildMediaChannel discord.ChannelType = 16

// channelTypeSupportsTopic reports whether Discord accepts a topic for the
// given channel type. Voice, stage and category channels have no topic.
func channelTypeSupportsTopic(t discord.ChannelType) bool {
	switch t {
	case discord.GuildText, discord.GuildAnnouncement, discord.GuildForum, guildMediaChannel:
		return true
	default:
		return false
	}
}

// channelTypeSupportsRateLimitPerUser reports whether Discord accepts a
// slowmode for the given channel type. Announcement and category channels have
// none.
func channelTypeSupportsRateLimitPerUser(t discord.ChannelType) bool {
	switch t {
	case discord.GuildText, discord.GuildVoice, discord.GuildStageVoice, discord.GuildForum, guildMediaChannel:
		return true
	default:
		return false
	}
}

// channelTypeSupportsVoice reports whether Discord accepts bitrate and user
// limit for the given channel type.
func channelTypeSupportsVoice(t discord.ChannelType) bool {
	return t == discord.GuildVoice || t == discord.GuildStageVoice
}

// anys is values for validation.In.
func anys[T any](values []T) []any {
	res := make([]any, len(values))
	for i, v := range values {
		res[i] = v
	}
	return res
}
