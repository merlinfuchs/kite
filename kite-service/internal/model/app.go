package model

import (
	"slices"
	"time"

	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/ws"
	"gopkg.in/guregu/null.v4"
)

type AppCounts struct {
	Total int
	// Free counts the apps without an active paid plan.
	Free int
}

type App struct {
	ID             string
	Name           string
	Description    null.String
	Enabled        bool
	DisabledReason null.String
	OwnerUserID    string
	CreatorUserID  string
	// DiscordToken and DiscordID are the app's own bot, empty for shared apps.
	DiscordToken  string
	DiscordID     string
	DiscordStatus *AppDiscordStatus
	BotType       AppBotType
	// DiscordGuildID is the server a shared app runs in, null for own apps.
	DiscordGuildID null.String
	// Ref is where the app came from, like "xenon" for links from Xenon.
	Ref       null.String
	CreatedAt time.Time
	UpdatedAt time.Time

	// CommandsDeployAt is when the commands are deployed to Discord next, or
	// null if Discord is up to date.
	CommandsDeployAt     null.Time
	CommandsDeployedHash null.String
	CommandsDeployError  *CommandsDeployError

	// DiscordGuildCount and DiscordUserInstallCount are Discord's approximate
	// counts of the servers and users that installed the app, as of
	// DiscordCountsUpdatedAt. They're null until first fetched.
	DiscordGuildCount       null.Int
	DiscordUserInstallCount null.Int
	DiscordCountsUpdatedAt  null.Time
	// DiscordVerifyKey is the app's public key as hex, which Discord signs
	// interactions and webhook events with. It's stored when the app is
	// created, or for older apps the first time a flow needs it.
	DiscordVerifyKey null.String
	// DiscordAvatar is the avatar hash of the app's bot, null when it has
	// none. It's stored when the token is set, the avatar is changed in Kite
	// and the bot connects, so it's known while the bot isn't running. Shared
	// apps never have one.
	DiscordAvatar null.String

	// CreditsPausedAt is when the app was paused for using all of its credits
	// for the month. Paused apps stay enabled and connected, so their bot can
	// tell users why it doesn't respond, but run no flows.
	CreditsPausedAt null.Time
	// CreditNoticesEnabled is whether the owner gets a DM from the bot when
	// the app used 80% or all of its credits for the month.
	CreditNoticesEnabled bool
}

// AppBotType is whose bot an app runs on.
type AppBotType string

const (
	// AppBotTypeOwn apps run on a bot of their own, with its token.
	AppBotTypeOwn AppBotType = "own"
	// AppBotTypeShared apps run on the Kite bot in one server, see
	// design/kite-lite.md. The shared process runs them, the clusters don't.
	AppBotTypeShared AppBotType = "shared"
)

// IsShared is whether the app runs on the Kite bot instead of its own bot.
func (a *App) IsShared() bool {
	return a.BotType == AppBotTypeShared
}

// SharedAppMember is a user in the server of an app on the Kite bot, as
// Discord says right now. Who can change the app follows Manage Server, not
// its owner and collaborators, which only list it in their apps.
type SharedAppMember struct {
	// BotInServer is false when the Kite bot isn't in the server, so the
	// user's permissions there aren't known.
	BotInServer   bool
	ManagesServer bool
	// ServerOwner can give every role, others only the roles below their
	// HighestRole, by its position.
	ServerOwner bool
	HighestRole int
}

// CanGiveRole is whether the member could give the role at the position
// themselves, which Discord only allows below their highest role.
func (m SharedAppMember) CanGiveRole(position int) bool {
	return m.ServerOwner || position < m.HighestRole
}

// CommandsDeployError is why the commands couldn't be deployed to Discord.
type CommandsDeployError struct {
	Message string `json:"message"`
	// Command is the name of the root command it's about, if known.
	Command string `json:"command,omitempty"`
	// CommandType is "user" or "message" for context menu commands, empty for
	// slash commands.
	CommandType string `json:"command_type,omitempty"`
}

func (e *CommandsDeployError) Error() string {
	return e.Message
}

// AppDisabledReasonInvalidToken is the reason an app is disabled when Discord
// doesn't accept its token, usually because it was reset.
const AppDisabledReasonInvalidToken = "Discord bot token is invalid, please update it"

// AppDisabledReasonDisallowedIntents is the reason an app is disabled when it
// needs privileged intents that are turned off in the Developer Portal.
const AppDisabledReasonDisallowedIntents = "Your bot needs privileged intents that are turned off. Turn them on under Bot in the Discord Developer Portal, then start the app again."

// AppDisabledReasonSharedBotRemoved is the reason an app on the Kite bot is
// disabled when the bot was removed from its server. Adding the bot again
// starts it.
const AppDisabledReasonSharedBotRemoved = "The Kite bot was removed from this server. Add it again to start the app."

// AppDisabledReasonOwnerBanned is the reason the apps of a user Kite banned
// are stopped. Unbanning them starts the apps stopped for this reason again.
const AppDisabledReasonOwnerBanned = "Kite banned the owner of this app"

// HasInvalidToken reports whether the app was disabled because Discord doesn't
// accept its token.
func HasInvalidToken(app *App) bool {
	return !app.Enabled && app.DisabledReason.String == AppDisabledReasonInvalidToken
}

// HasNoCredits reports whether the app is paused because it used all of its
// credits. Only the credit sweep pauses and unpauses apps.
func HasNoCredits(app *App) bool {
	return app.CreditsPausedAt.Valid
}

type AppCredentials struct {
	DiscordID    string
	DiscordToken string
}

// AppGatewayRequirements describes what an app actually consumes from the
// Discord gateway, so it can identify with only the intents it needs instead
// of every intent it is permitted to have.
type AppGatewayRequirements struct {
	// EventListenerTypes are the types of the app's enabled Discord event
	// listeners.
	EventListenerTypes []EventListenerType
	// PluginEventTypes are the Discord event types the app's enabled plugin
	// instances subscribe to.
	PluginEventTypes []ws.EventType
	// HasMessageInstances reports whether the app has sent messages that Kite
	// still tracks. Those rows are cleaned up in response to MESSAGE_DELETE,
	// which requires the guild messages intent.
	//
	// This is a transitional dependency: once message instance cleanup no
	// longer relies on gateway events, it can be dropped and these apps will
	// stop receiving message traffic they otherwise have no use for.
	HasMessageInstances bool
	// UsesVoice reports whether the app has flows that play audio or count
	// the members in a voice channel. Joining a voice channel needs the bot's
	// own voice state updates, and the cache only knows who is in a voice
	// channel with voice state updates.
	UsesVoice bool
	// UsesPresences reports whether the app has flows that read the status,
	// activity or custom status of members, which the cache only has with
	// presence updates.
	UsesPresences bool
	// WaitsForMessages and WaitsForReactions report whether the app has flows
	// that wait for a message or reaction. A wait in a channel is in a DM when
	// the flow runs in one, so these need the DM intents.
	WaitsForMessages  bool
	WaitsForReactions bool
	// WaitsInChannelsForMessages and WaitsInChannelsForReactions report whether
	// any of those wait in a channel, which needs the server intents. Waits in
	// the user's DMs don't.
	WaitsInChannelsForMessages  bool
	WaitsInChannelsForReactions bool
}

// Intents are the intents the app needs for what it consumes. Message Content
// isn't among them, as event listeners can't tell whether flows read the
// text. Bots of their own get it with guild messages when it's permitted.
func (r AppGatewayRequirements) Intents() Intents {
	var res Intents
	if r.NeedsGuildMessages() {
		res |= Intents(gateway.IntentGuildMessages)
	}
	if r.NeedsDirectMessages() {
		res |= Intents(gateway.IntentDirectMessages)
	}
	if r.NeedsGuildMembers() {
		res |= Intents(gateway.IntentGuildMembers)
	}
	if r.NeedsGuildMessageReactions() {
		res |= Intents(gateway.IntentGuildMessageReactions)
	}
	if r.NeedsGuildModeration() {
		res |= Intents(gateway.IntentGuildModeration)
	}
	if r.NeedsGuildVoiceStates() {
		res |= Intents(gateway.IntentGuildVoiceStates)
	}
	if r.NeedsDirectMessageReactions() {
		res |= Intents(gateway.IntentDirectMessageReactions)
	}
	if r.NeedsGuildPresences() {
		res |= Intents(gateway.IntentGuildPresences)
	}
	return res
}

// NeedsGuildPresences reports whether the app reads the presences of members.
// It's a privileged intent, which the app only gets if it's turned on.
func (r AppGatewayRequirements) NeedsGuildPresences() bool {
	return r.UsesPresences
}

// NeedsGuildMessages reports whether the app consumes guild message events.
func (r AppGatewayRequirements) NeedsGuildMessages() bool {
	if r.HasMessageInstances || r.WaitsInChannelsForMessages {
		return true
	}

	for _, t := range r.EventListenerTypes {
		switch t {
		case EventListenerTypeDiscordMessageCreate,
			EventListenerTypeDiscordMessageUpdate,
			EventListenerTypeDiscordMessageDelete,
			// Boosts are detected from the boost system message.
			EventListenerTypeDiscordGuildBoost:
			return true
		}
	}

	for _, t := range r.PluginEventTypes {
		switch t {
		case "MESSAGE_CREATE", "MESSAGE_UPDATE", "MESSAGE_DELETE":
			return true
		}
	}

	return false
}

// NeedsDirectMessages reports whether the app consumes messages sent to the
// bot in DMs.
func (r AppGatewayRequirements) NeedsDirectMessages() bool {
	if r.WaitsForMessages {
		return true
	}

	for _, t := range r.EventListenerTypes {
		if t == EventListenerTypeDiscordDirectMessageCreate {
			return true
		}
	}

	return false
}

// NeedsGuildMembers reports whether the app consumes guild member events.
func (r AppGatewayRequirements) NeedsGuildMembers() bool {
	for _, t := range r.EventListenerTypes {
		switch t {
		case EventListenerTypeDiscordGuildMemberAdd,
			EventListenerTypeDiscordGuildMemberRemove,
			// Boost removals are detected from GUILD_MEMBER_UPDATE.
			EventListenerTypeDiscordGuildBoostRemove:
			return true
		}
	}

	for _, t := range r.PluginEventTypes {
		switch t {
		case "GUILD_MEMBER_ADD", "GUILD_MEMBER_REMOVE", "GUILD_MEMBER_UPDATE":
			return true
		}
	}

	return false
}

// NeedsGuildMessageReactions reports whether the app consumes reaction events.
func (r AppGatewayRequirements) NeedsGuildMessageReactions() bool {
	if r.WaitsInChannelsForReactions {
		return true
	}

	for _, t := range r.EventListenerTypes {
		switch t {
		case EventListenerTypeDiscordMessageReactionAdd,
			EventListenerTypeDiscordMessageReactionRemove:
			return true
		}
	}

	for _, t := range r.PluginEventTypes {
		switch t {
		case "MESSAGE_REACTION_ADD", "MESSAGE_REACTION_REMOVE":
			return true
		}
	}

	return false
}

// NeedsDirectMessageReactions reports whether the app consumes reactions in
// DMs, which only flows that wait for a reaction do.
func (r AppGatewayRequirements) NeedsDirectMessageReactions() bool {
	return r.WaitsForReactions
}

// NeedsGuildModeration reports whether the app consumes audit log events.
func (r AppGatewayRequirements) NeedsGuildModeration() bool {
	return slices.Contains(r.EventListenerTypes, EventListenerTypeDiscordGuildAuditLogEntryCreate)
}

// NeedsGuildVoiceStates reports whether the app consumes voice state events.
func (r AppGatewayRequirements) NeedsGuildVoiceStates() bool {
	return r.UsesVoice ||
		slices.Contains(r.EventListenerTypes, EventListenerTypeDiscordVoiceStateUpdate) ||
		slices.Contains(r.PluginEventTypes, "VOICE_STATE_UPDATE")
}

// AppDiscordStatus holds the statuses an app can show. ActiveID picks the one
// shown when rotation is off, otherwise the gateway cycles through all of them.
type AppDiscordStatus struct {
	Statuses      []AppDiscordStatusEntry `json:"statuses,omitempty"`
	ActiveID      string                  `json:"active_id,omitempty"`
	RotateEnabled bool                    `json:"rotate_enabled,omitempty"`
}

type AppDiscordStatusEntry struct {
	ID            string `json:"id"`
	Label         string `json:"label,omitempty"`
	Status        string `json:"status,omitempty"`
	ActivityType  int    `json:"activity_type,omitempty"`
	ActivityName  string `json:"activity_name,omitempty"`
	ActivityState string `json:"activity_state,omitempty"`
	ActivityURL   string `json:"activity_url,omitempty"`
}

func (s *AppDiscordStatus) Equals(other *AppDiscordStatus) bool {
	if s == nil && other == nil {
		return true
	}

	if s == nil || other == nil {
		return false
	}

	return s.ActiveID == other.ActiveID &&
		s.RotateEnabled == other.RotateEnabled &&
		slices.Equal(s.Statuses, other.Statuses)
}

// ActiveEntry returns the entry matching ActiveID, falling back to the first
// one if it doesn't match any.
func (s *AppDiscordStatus) ActiveEntry() *AppDiscordStatusEntry {
	if s == nil || len(s.Statuses) == 0 {
		return nil
	}

	for i := range s.Statuses {
		if s.Statuses[i].ID == s.ActiveID {
			return &s.Statuses[i]
		}
	}

	return &s.Statuses[0]
}

// Rotates reports whether the app cycles through more than one status.
func (s *AppDiscordStatus) Rotates() bool {
	return s != nil && s.RotateEnabled && len(s.Statuses) > 1
}

// RotationEntry returns the entry to show at the given time when rotating. It
// advances once per minute without keeping any state.
func (s *AppDiscordStatus) RotationEntry(t time.Time) *AppDiscordStatusEntry {
	return &s.Statuses[int(t.Unix()/60)%len(s.Statuses)]
}

type AppCollaboratorRole string

const (
	AppCollaboratorRoleOwner AppCollaboratorRole = "owner"
	AppCollaboratorRoleAdmin AppCollaboratorRole = "admin"
)

func (r AppCollaboratorRole) CanDeleteApp() bool {
	return r == AppCollaboratorRoleOwner
}

func (r AppCollaboratorRole) CanManageCollaborators() bool {
	return r == AppCollaboratorRoleOwner
}

type AppCollaborator struct {
	AppID     string
	UserID    string
	User      *User
	Role      AppCollaboratorRole
	CreatedAt time.Time
	UpdatedAt time.Time
}

// AppCollaboratorInvite adds the user with a Discord username that no Kite user
// has as a collaborator when they log in.
type AppCollaboratorInvite struct {
	AppID           string
	DiscordUsername string
	Role            AppCollaboratorRole
	CreatedAt       time.Time
	ExpiresAt       time.Time
}

type AppEntity struct {
	ID   string
	Type AppEntityType
	Name string
	// Enabled is always true for messages and variables.
	Enabled bool
}

type AppEntityType string

const (
	AppEntityTypeCommand       AppEntityType = "command"
	AppEntityTypeMessage       AppEntityType = "message"
	AppEntityTypeEventListener AppEntityType = "event_listener"
	AppEntityTypeVariable      AppEntityType = "variable"
)
