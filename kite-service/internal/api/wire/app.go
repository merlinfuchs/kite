package wire

import (
	"errors"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"gopkg.in/guregu/null.v4"
)

type App struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	Description    null.String `json:"description"`
	Enabled        bool        `json:"enabled"`
	DisabledReason null.String `json:"disabled_reason"`
	// DiscordID is empty for apps on the Kite bot, which have no bot of
	// their own.
	DiscordID string `json:"discord_id"`
	// AvatarURL is the avatar of the app's bot, Discord's default avatar if it
	// has none. It's empty for apps on the Kite bot.
	AvatarURL     string            `json:"avatar_url"`
	DiscordStatus *AppDiscordStatus `json:"discord_status,omitempty"`
	// BotType is "own" for apps with a custom bot and "shared" for apps on
	// the Kite bot.
	BotType string `json:"bot_type"`
	// DiscordGuildID is the server of an app on the Kite bot.
	DiscordGuildID null.String `json:"discord_guild_id"`
	// Ref is where the app came from, like "xenon" for links from Xenon.
	Ref           null.String `json:"ref"`
	OwnerUserID   string      `json:"owner_user_id"`
	CreatorUserID string      `json:"creator_user_id"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	// TokenInvalid is set when the app was disabled because Discord doesn't
	// accept its token.
	TokenInvalid bool `json:"token_invalid"`
	// NoCredits is set when the app is paused because it used all of its
	// credits for the month. It stays enabled and connected, but runs no
	// flows.
	NoCredits bool `json:"no_credits"`

	CommandsDeployPending bool                 `json:"commands_deploy_pending"`
	CommandsDeployError   *CommandsDeployError `json:"commands_deploy_error"`

	// Discord's approximate counts, null until first fetched.
	DiscordGuildCount       null.Int `json:"discord_guild_count"`
	DiscordUserInstallCount null.Int `json:"discord_user_install_count"`

	// CreditNoticesEnabled is whether the owner gets a DM from the bot when
	// the app used 80% or all of its credits for the month.
	CreditNoticesEnabled bool `json:"credit_notices_enabled"`
}

type CommandsDeployError struct {
	Message     string `json:"message"`
	Command     string `json:"command,omitempty"`
	CommandType string `json:"command_type,omitempty"`
}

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

func (e AppDiscordStatusEntry) Validate() error {
	return validation.ValidateStruct(&e,
		validation.Field(&e.ActivityName, validation.Length(0, 128)),
		validation.Field(&e.ActivityState, validation.Length(0, 128)),
		validation.Field(&e.ActivityURL, validation.When(
			e.ActivityType == int(discord.StreamingActivity),
			validation.Required.Error("Streaming needs a Twitch or YouTube URL"),
			validation.By(func(value interface{}) error {
				if !flow.IsStreamURL(value.(string)) {
					return errors.New("Discord only accepts Twitch or YouTube URLs for streaming")
				}
				return nil
			}),
		)),
	)
}

type AppGetResponse = App

// AppSetupGetResponse is how far a new app is through the setup checklist.
type AppSetupGetResponse struct {
	Invited bool `json:"invited"`
	// HasFlow is whether the app has something that can run, like a command.
	HasFlow bool `json:"has_flow"`
	RanFlow bool `json:"ran_flow"`
}

type AppCreateRequest struct {
	DiscordToken string `json:"discord_token"`
}

func (req AppCreateRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.DiscordToken, validation.Required),
	)
}

type AppCreateResponse = App

type AppUpdateRequest struct {
	Name        string      `json:"name"`
	Description null.String `json:"description"`
	Enabled     bool        `json:"enabled"`
}

func (req AppUpdateRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Name, validation.Required, validation.Length(0, 80)),
		validation.Field(&req.Description, validation.Length(0, 200)),
	)
}

type AppUpdateResponse = App

type AppCreditNoticesUpdateRequest struct {
	Enabled bool `json:"enabled"`
}

func (req AppCreditNoticesUpdateRequest) Validate() error {
	return nil
}

type AppCreditNoticesUpdateResponse = App

type AppStatusUpdateRequest struct {
	DiscordStatus *AppDiscordStatus `json:"discord_status,omitempty"`
}

func (req AppStatusUpdateRequest) Validate() error {
	if req.DiscordStatus == nil {
		return nil
	}

	return validation.ValidateStruct(req.DiscordStatus,
		validation.Field(&req.DiscordStatus.Statuses, validation.Length(0, 10)),
	)
}

type AppStatusUpdateResponse = App

type AppTokenUpdateRequest struct {
	DiscordToken string `json:"discord_token"`
}

func (req AppTokenUpdateRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.DiscordToken, validation.Required),
	)
}

type AppTokenUpdateResponse = App

// AppSwitchToCustomRequest moves an app on the Kite bot to the user's own
// bot, with its token.
type AppSwitchToCustomRequest struct {
	DiscordToken string `json:"discord_token"`
}

func (req AppSwitchToCustomRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.DiscordToken, validation.Required),
	)
}

type AppSwitchToCustomResponse = App

type AppDeleteResponse = Empty

type AppListResponse = []*App

func AppToWire(app *model.App) *App {
	if app == nil {
		return nil
	}

	var status *AppDiscordStatus
	if app.DiscordStatus != nil {
		entries := make([]AppDiscordStatusEntry, len(app.DiscordStatus.Statuses))
		for i, e := range app.DiscordStatus.Statuses {
			entries[i] = AppDiscordStatusEntry(e)
		}

		status = &AppDiscordStatus{
			Statuses:      entries,
			ActiveID:      app.DiscordStatus.ActiveID,
			RotateEnabled: app.DiscordStatus.RotateEnabled,
		}
	}

	return &App{
		ID:             app.ID,
		Name:           app.Name,
		Description:    app.Description,
		Enabled:        app.Enabled,
		DisabledReason: app.DisabledReason,
		DiscordID:      app.DiscordID,
		AvatarURL:      appAvatarURL(app),
		DiscordStatus:  status,
		BotType:        string(app.BotType),
		DiscordGuildID: app.DiscordGuildID,
		Ref:            app.Ref,
		OwnerUserID:    app.OwnerUserID,
		CreatorUserID:  app.CreatorUserID,
		CreatedAt:      app.CreatedAt,
		UpdatedAt:      app.UpdatedAt,
		TokenInvalid:   model.HasInvalidToken(app),
		NoCredits:      model.HasNoCredits(app),

		CommandsDeployPending: app.CommandsDeployAt.Valid,
		CommandsDeployError:   (*CommandsDeployError)(app.CommandsDeployError),

		DiscordGuildCount:       app.DiscordGuildCount,
		DiscordUserInstallCount: app.DiscordUserInstallCount,

		CreditNoticesEnabled: app.CreditNoticesEnabled,
	}
}

// appAvatarURL is the URL of the avatar of the app's bot. The bot's user ID
// is the ID of its application.
func appAvatarURL(app *model.App) string {
	if app.IsShared() {
		return ""
	}
	id, err := discord.ParseSnowflake(app.DiscordID)
	if err != nil {
		return ""
	}
	// Without a hash, the discriminator "0" makes it the default avatar of
	// the user ID.
	user := discord.User{
		ID:            discord.UserID(id),
		Avatar:        discord.Hash(app.DiscordAvatar.String),
		Discriminator: "0",
	}
	return user.AvatarURL()
}

type AppEmojiListResponse = []*AppEmoji

type AppEmoji struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Animated  bool   `json:"animated"`
	Available bool   `json:"available"`
}

type AppEntityListResponse = []*AppEntity

type AppEntity struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
	// Enabled is always true for messages and variables.
	Enabled bool `json:"enabled"`
	// Source is where an event listener's events come from, like "webhook",
	// empty for other entities. Each source has its own page.
	Source string `json:"source"`
}
