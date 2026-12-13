package flow

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"

	"github.com/kitecloud/kite/kite-service/pkg/auditlog"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
)

// eventFilterTargets lists what event filters can check for each Discord event
// type. A target that isn't in the list doesn't exist for the event and would
// compare against nothing, so saving such a filter is an error. New event
// listener types have to be added here, with the targets their event data has,
// and the editor's copy regenerated with `go test ./pkg/flow -update`.
var eventFilterTargets = map[string][]EventFilterTarget{
	"message_create": {
		EventFilterTypeMessageContent, EventFilterTypeUserID, EventFilterTypeGuildID,
		EventFilterTypeChannelID, EventFilterTypeMessageID, EventFilterTypeRoleID,
		EventFilterTypeMessageHasAttachment, EventFilterTypeMessageMentionsBot,
	},
	"message_update": {
		EventFilterTypeMessageContent, EventFilterTypeUserID, EventFilterTypeGuildID,
		EventFilterTypeChannelID, EventFilterTypeMessageID, EventFilterTypeRoleID,
		EventFilterTypeMessageHasAttachment, EventFilterTypeMessageMentionsBot,
	},
	// DMs have no server, so no guild or roles.
	"direct_message_create": {
		EventFilterTypeMessageContent, EventFilterTypeUserID, EventFilterTypeChannelID,
		EventFilterTypeMessageID, EventFilterTypeMessageHasAttachment,
		EventFilterTypeMessageMentionsBot,
	},
	// The content and author are only known if the bot saw the message.
	"message_delete": {
		EventFilterTypeMessageContent, EventFilterTypeUserID, EventFilterTypeGuildID,
		EventFilterTypeChannelID, EventFilterTypeMessageID,
	},
	"guild_member_add": {
		EventFilterTypeUserID, EventFilterTypeGuildID, EventFilterTypeRoleID,
		EventFilterTypeUserIsBot,
	},
	"guild_member_remove": {
		EventFilterTypeUserID, EventFilterTypeGuildID, EventFilterTypeUserIsBot,
	},
	"message_reaction_add": {
		EventFilterTypeUserID, EventFilterTypeGuildID, EventFilterTypeChannelID,
		EventFilterTypeMessageID, EventFilterTypeRoleID, EventFilterTypeEmoji,
		EventFilterTypeUserIsBot,
	},
	// Discord only sends the user's ID with removed reactions, so there are no
	// roles and no way to tell bots apart.
	"message_reaction_remove": {
		EventFilterTypeUserID, EventFilterTypeGuildID, EventFilterTypeChannelID,
		EventFilterTypeMessageID, EventFilterTypeEmoji,
	},
	"guild_create": {EventFilterTypeGuildID},
	"guild_delete": {EventFilterTypeGuildID},
	// Boosts come from the boost system message, whose content says nothing.
	"guild_boost": {
		EventFilterTypeUserID, EventFilterTypeGuildID, EventFilterTypeChannelID,
		EventFilterTypeMessageID, EventFilterTypeRoleID,
	},
	// Bots can't boost, and the roles are the ones left after the booster
	// role was taken away.
	"guild_boost_remove": {
		EventFilterTypeUserID, EventFilterTypeGuildID, EventFilterTypeRoleID,
	},
	// The user is whoever did it.
	"guild_audit_log_entry_create": {
		EventFilterTypeAuditLogAction, EventFilterTypeUserID, EventFilterTypeGuildID,
		EventFilterTypeChannelID,
	},
	"voice_state_update": {
		EventFilterTypeVoiceStateAction, EventFilterTypeUserID, EventFilterTypeGuildID,
		EventFilterTypeChannelID, EventFilterTypeRoleID, EventFilterTypeUserIsBot,
	},
	// The user is whoever wrote what AutoMod acted on, and the content what
	// they wrote. A blocked message is never posted, so it has no message ID.
	"auto_moderation_action_execution": {
		EventFilterTypeAutoModAction, EventFilterTypeMessageContent, EventFilterTypeUserID,
		EventFilterTypeGuildID, EventFilterTypeChannelID,
	},
}

// EventFilterTargets returns what event filters can check for an event type.
// Schedules and webhooks have no Discord event, so there's nothing to filter.
func EventFilterTargets(eventType string) []EventFilterTarget {
	return eventFilterTargets[eventType]
}

func isBooleanEventFilterTarget(target EventFilterTarget) bool {
	switch target {
	case EventFilterTypeMessageHasAttachment,
		EventFilterTypeMessageMentionsBot,
		EventFilterTypeUserIsBot:
		return true
	}
	return false
}

// eventFilterModes returns the modes a target can use, nil if it can use all.
// Yes or no filters, roles and emojis are either equal or not, and audit log
// and AutoMod actions are picked from a list.
func eventFilterModes(target EventFilterTarget) []ComparsionMode {
	switch {
	case isBooleanEventFilterTarget(target), target == EventFilterTypeRoleID, target == EventFilterTypeEmoji:
		return []ComparsionMode{ComparsionModeEqual, ComparsionModeNotEqual}
	case target == EventFilterTypeAuditLogAction, target == EventFilterTypeVoiceStateAction,
		target == EventFilterTypeAutoModAction:
		return []ComparsionMode{ComparsionModeOneOf, ComparsionModeNotOneOf}
	}
	return nil
}

// MaxEventFilterValues is how many values one event filter can compare with.
const MaxEventFilterValues = 25

// isPickedEventFilterTarget reports whether a filter has no value typed in.
// Yes or no filters have none, and emojis and actions are picked from a list,
// so they can't have more values either.
func isPickedEventFilterTarget(target EventFilterTarget) bool {
	return isBooleanEventFilterTarget(target) ||
		target == EventFilterTypeEmoji ||
		target == EventFilterTypeAuditLogAction ||
		target == EventFilterTypeVoiceStateAction ||
		target == EventFilterTypeAutoModAction
}

// ValidateEventFilters checks that the event filters of an event listener fit
// its event, so a filter can't silently stop the listener from ever running.
func ValidateEventFilters(entry *CompiledFlowNode) error {
	targets := EventFilterTargets(entry.Data.EventType)

	for _, node := range entry.Parents.Default {
		if !node.IsEventFilter() {
			continue
		}

		target := node.Data.EventFilterTarget
		if !slices.Contains(targets, target) {
			if len(targets) == 0 {
				return fmt.Errorf("%s event listeners can't have event filters", entry.Data.EventType)
			}
			return fmt.Errorf("event filter %s isn't available for %s events", target, entry.Data.EventType)
		}

		if modes := eventFilterModes(target); modes != nil && !slices.Contains(modes, node.Data.EventFilterMode) {
			return fmt.Errorf("event filter %s can only use the modes %v", target, modes)
		}

		if len(node.Data.EventFilterValues) > 0 && isPickedEventFilterTarget(target) {
			return fmt.Errorf("event filter %s can't have more than one value", target)
		}
		if len(node.Data.EventFilterValues)+1 > MaxEventFilterValues {
			return fmt.Errorf("an event filter can have at most %d values", MaxEventFilterValues)
		}
	}

	return nil
}

// FilterEvent reports whether the event passes every event filter of the flow.
// botID is the app's own user, zero if unknown.
func (n *CompiledFlowNode) FilterEvent(data FlowContextData, botID discord.UserID) bool {
	for _, node := range n.Parents.Default {
		if node.IsEventFilter() && !eventFilterMatches(&node.Data, data, botID) {
			return false
		}
	}

	return true
}

// eventFilterMatches reports whether an event passes a filter. The value of a
// role filter is a role ID, and equal means the member has the role. The value
// of an emoji filter is a unicode emoji, or the ID, name or mention of a
// custom emoji. Yes or no filters, like user_is_bot, have no value, equal means
// yes and not equal no. EventFilterIgnoreCase only applies to message content.
//
// A filter can have several values. It passes if the event matches any of
// them, and with not equal, not one of or doesn't have role, if it matches
// none of them.
func eventFilterMatches(filter *FlowNodeData, data FlowContextData, botID discord.UserID) bool {
	event := data.Event()
	values := eventFilterValues(filter)
	notEqual := filter.EventFilterMode == ComparsionModeNotEqual

	switch target := filter.EventFilterTarget; {
	case target == EventFilterTypeRoleID:
		return slices.ContainsFunc(values, func(v string) bool {
			return eventMemberHasRole(event, v)
		}) != notEqual
	case target == EventFilterTypeEmoji:
		return slices.ContainsFunc(values, func(v string) bool {
			return eventEmojiMatches(event, v)
		}) != notEqual
	case isBooleanEventFilterTarget(target):
		return eventFilterBool(target, event, botID) != notEqual
	}

	var subject string
	switch filter.EventFilterTarget {
	case EventFilterTypeMessageContent:
		if msg := eventMessage(event); msg != nil {
			subject = msg.Content
		} else if e, ok := event.(*guildevent.AutoModAction); ok {
			subject = e.Content
		}
	case EventFilterTypeUserID:
		subject = data.UserID().String()
	case EventFilterTypeGuildID:
		subject = data.GuildID().String()
	case EventFilterTypeChannelID:
		subject = data.ChannelID().String()
	case EventFilterTypeMessageID:
		subject = data.MessageID().String()
	case EventFilterTypeAuditLogAction:
		if e, ok := event.(*gateway.GuildAuditLogEntryCreateEvent); ok {
			subject = auditlog.Action(e.AuditLogEntry)
		}
	case EventFilterTypeAutoModAction:
		if e, ok := event.(*guildevent.AutoModAction); ok {
			subject = e.ActionName()
		}
	case EventFilterTypeVoiceStateAction:
		subject = voiceStateAction(event)
	}

	if filter.EventFilterIgnoreCase && filter.EventFilterTarget == EventFilterTypeMessageContent {
		subject = strings.ToLower(subject)
		for i, v := range values {
			values[i] = strings.ToLower(v)
		}
	}

	var compare func(value string) bool
	negate := false

	// An empty value only matches an empty subject, so a value left empty or
	// a parameter without a value doesn't let every event through.
	nonEmpty := func(match func(subject, value string) bool) func(string) bool {
		return func(v string) bool { return v == subject || (v != "" && match(subject, v)) }
	}

	switch filter.EventFilterMode {
	case ComparsionModeEqual:
		compare = func(v string) bool { return subject == v }
	case ComparsionModeNotEqual:
		compare = func(v string) bool { return subject == v }
		negate = true
	case ComparsionModeContains:
		compare = nonEmpty(strings.Contains)
	case ComparsionModeStartsWith:
		compare = nonEmpty(strings.HasPrefix)
	case ComparsionModeEndsWith:
		compare = nonEmpty(strings.HasSuffix)
	case ComparsionModeOneOf:
		compare = func(v string) bool { return isOneOf(subject, v) }
	case ComparsionModeNotOneOf:
		compare = func(v string) bool { return isOneOf(subject, v) }
		negate = true
	default:
		return true
	}

	return slices.ContainsFunc(values, compare) != negate
}

// eventFilterValues returns the values a filter compares with: its value and
// its more values, leaving out empty ones. A filter without any value compares
// with an empty value, like before filters could have several values.
func eventFilterValues(filter *FlowNodeData) []string {
	values := make([]string, 0, len(filter.EventFilterValues)+1)
	if filter.EventFilterValue != "" {
		values = append(values, filter.EventFilterValue)
	}
	for _, v := range filter.EventFilterValues {
		if v != "" {
			values = append(values, v)
		}
	}
	if len(values) == 0 {
		return []string{""}
	}
	return values
}

// isOneOf reports whether subject is one of the values separated by commas.
func isOneOf(subject string, values string) bool {
	for _, v := range strings.Split(values, ",") {
		if strings.TrimSpace(v) == subject {
			return true
		}
	}
	return false
}

func eventMessage(event any) *discord.Message {
	switch e := event.(type) {
	case *gateway.MessageCreateEvent:
		return &e.Message
	case *gateway.MessageUpdateEvent:
		return &e.Message
	case *guildevent.MessageDelete:
		return e.Message
	}
	return nil
}

func eventFilterBool(target EventFilterTarget, event any, botID discord.UserID) bool {
	if target == EventFilterTypeUserIsBot {
		switch e := event.(type) {
		case *gateway.GuildMemberAddEvent:
			return e.User.Bot
		case *gateway.GuildMemberRemoveEvent:
			return e.User.Bot
		case *gateway.MessageReactionAddEvent:
			return e.Member != nil && e.Member.User.Bot
		case *gateway.VoiceStateUpdateEvent:
			return e.Member != nil && e.Member.User.Bot
		case *guildevent.VoiceStateUpdate:
			return e.Member != nil && e.Member.User.Bot
		}
		return false
	}

	msg := eventMessage(event)
	if msg == nil {
		return false
	}

	switch target {
	case EventFilterTypeMessageHasAttachment:
		return len(msg.Attachments) > 0
	case EventFilterTypeMessageMentionsBot:
		return botID.IsValid() && slices.ContainsFunc(msg.Mentions, func(u discord.GuildUser) bool {
			return u.ID == botID
		})
	}
	return false
}

func eventMemberHasRole(event any, value string) bool {
	var member *discord.Member
	switch e := event.(type) {
	case *gateway.MessageCreateEvent:
		member = e.Member
	case *gateway.MessageUpdateEvent:
		member = e.Member
	case *gateway.MessageReactionAddEvent:
		member = e.Member
	case *gateway.GuildMemberAddEvent:
		member = &e.Member
	case *gateway.VoiceStateUpdateEvent:
		member = e.Member
	case *guildevent.VoiceStateUpdate:
		member = e.Member
	case *guildevent.BoostRemove:
		member = &discord.Member{RoleIDs: e.RoleIDs}
	}
	if member == nil {
		return false
	}

	// Accept a role mention too, it's what people copy from Discord.
	roleID := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(value), "<@&"), ">")
	return slices.ContainsFunc(member.RoleIDs, func(id discord.RoleID) bool {
		return id.String() == roleID
	})
}

var customEmojiPattern = regexp.MustCompile(`^<a?:(\w+):(\d+)>$`)

func eventEmojiMatches(event any, value string) bool {
	var emoji discord.Emoji
	switch e := event.(type) {
	case *gateway.MessageReactionAddEvent:
		emoji = e.Emoji
	case *gateway.MessageReactionRemoveEvent:
		emoji = e.Emoji
	default:
		return false
	}

	value = strings.TrimSpace(value)
	if match := customEmojiPattern.FindStringSubmatch(value); match != nil {
		value = match[2]
	}

	if emoji.ID.IsValid() {
		return value == emoji.ID.String() || value == emoji.Name
	}

	// Some unicode emojis come with or without a variation selector.
	return strings.ReplaceAll(value, "\uFE0F", "") == strings.ReplaceAll(emoji.Name, "\uFE0F", "")
}

func voiceStateAction(event any) string {
	switch e := event.(type) {
	case *guildevent.VoiceStateUpdate:
		return e.Action
	case *gateway.VoiceStateUpdateEvent:
		if !e.ChannelID.IsValid() {
			return "leave"
		}
		return "join"
	}
	return ""
}
