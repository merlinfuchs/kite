package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/state"
	disstore "github.com/diamondburned/arikawa/v3/state/store"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	"github.com/diamondburned/arikawa/v3/utils/sendpart"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/message"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"github.com/kitecloud/kite/kite-service/pkg/thing"
	"github.com/openai/openai-go/v2"
	openaioption "github.com/openai/openai-go/v2/option"
	"github.com/openai/openai-go/v2/responses"
	"github.com/openai/openai-go/v2/shared"
	"gopkg.in/guregu/null.v4"
)

// FeatureProvider resolves the premium features an app has access to.
type FeatureProvider interface {
	AppFeatures(ctx context.Context, appID string) (model.Features, error)
	AppFeaturesForApps(ctx context.Context, appIDs []string) (map[string]model.Features, error)
}

type DiscordProvider struct {
	appID           string
	appStore        store.AppStore
	featureProvider FeatureProvider
	rateLimiter     *BlockRateLimiter
	webhooks        *WebhookCache
	session         *state.State
	voice           *VoiceManager
	// shared is set for apps on the Kite bot. Their session only reaches
	// their own server, but commands sent over the bot's gateway connection
	// aren't checked by it.
	shared bool

	interactionResponseMutex sync.Mutex
	interactionsWithResponse map[discord.InteractionID]struct{}
}

func NewDiscordProvider(
	appID string,
	appStore store.AppStore,
	featureProvider FeatureProvider,
	rateLimiter *BlockRateLimiter,
	webhooks *WebhookCache,
	session *state.State,
	voice *VoiceManager,
) *DiscordProvider {
	return &DiscordProvider{
		appID:           appID,
		appStore:        appStore,
		featureProvider: featureProvider,
		rateLimiter:     rateLimiter,
		webhooks:        webhooks,
		session:         session,
		voice:           voice,

		interactionsWithResponse: make(map[discord.InteractionID]struct{}),
	}
}

func (p *DiscordProvider) Member(ctx context.Context, guildID discord.GuildID, userID discord.UserID) (*discord.Member, error) {
	member, err := p.session.Member(guildID, userID)
	if err != nil {
		if util.IsDiscordRestStatusCode(err, http.StatusNotFound) || errors.Is(err, disstore.ErrNotFound) {
			return nil, provider.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get member: %w", err)
	}

	return member, nil
}

func (p *DiscordProvider) User(ctx context.Context, userID discord.UserID) (*discord.User, error) {
	user, err := p.session.User(userID)
	if err != nil {
		if util.IsDiscordRestStatusCode(err, http.StatusNotFound) || errors.Is(err, disstore.ErrNotFound) {
			return nil, provider.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (p *DiscordProvider) Channel(ctx context.Context, channelID discord.ChannelID) (*discord.Channel, error) {
	channel, err := p.session.Channel(channelID)
	if err != nil {
		if util.IsDiscordRestStatusCode(err, http.StatusNotFound) || errors.Is(err, disstore.ErrNotFound) {
			return nil, provider.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get channel: %w", err)
	}

	return channel, nil
}

func (p *DiscordProvider) Role(ctx context.Context, guildID discord.GuildID, roleID discord.RoleID) (*discord.Role, error) {
	role, err := p.session.Role(guildID, roleID)
	if err != nil {
		if util.IsDiscordRestStatusCode(err, http.StatusNotFound) || errors.Is(err, disstore.ErrNotFound) {
			return nil, provider.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get role: %w", err)
	}

	return role, nil
}

func (p *DiscordProvider) Guild(ctx context.Context, guildID discord.GuildID) (*discord.Guild, error) {
	guild, err := p.session.Guild(guildID)
	if err != nil {
		if util.IsDiscordRestStatusCode(err, http.StatusNotFound) || errors.Is(err, disstore.ErrNotFound) {
			return nil, provider.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get guild: %w", err)
	}

	return guild, nil
}

func (p *DiscordProvider) Message(ctx context.Context, channelID discord.ChannelID, messageID discord.MessageID) (*discord.Message, error) {
	msg, err := p.session.Message(channelID, messageID)
	if err != nil {
		if util.IsDiscordRestStatusCode(err, http.StatusNotFound) || errors.Is(err, disstore.ErrNotFound) {
			return nil, provider.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	return msg, nil
}

func (p *DiscordProvider) GuildRoles(ctx context.Context, guildID discord.GuildID) ([]discord.Role, error) {
	roles, err := p.session.Roles(guildID)
	if err != nil {
		return nil, fmt.Errorf("failed to get roles: %w", err)
	}

	return roles, nil
}

func (p *DiscordProvider) CreateInteractionResponse(ctx context.Context, interactionID discord.InteractionID, interactionToken string, response api.InteractionResponse) (*provider.InteractionResponseResource, error) {
	p.interactionResponseMutex.Lock()
	defer p.interactionResponseMutex.Unlock()

	endpoint := api.EndpointInteractions + interactionID.String() + "/" + interactionToken + "/callback?with_response=true"

	var res struct {
		Resource struct {
			Type    api.InteractionResponseType `json:"type"`
			Message *discord.Message            `json:"message,omitempty"`
		} `json:"resource"`
	}
	if err := sendpart.POST(p.session.Client.Client, response, &res, endpoint); err != nil {
		return nil, fmt.Errorf("failed to respond to interaction: %w", util.WithoutRequestURL(err))
	}

	p.interactionsWithResponse[interactionID] = struct{}{}

	return &provider.InteractionResponseResource{
		Type:    res.Resource.Type,
		Message: res.Resource.Message,
	}, nil
}

func (p *DiscordProvider) EditInteractionResponse(ctx context.Context, applicationID discord.AppID, token string, response api.EditInteractionResponseData) (*discord.Message, error) {
	msg, err := p.session.EditInteractionResponse(applicationID, token, response)
	if err != nil {
		return nil, fmt.Errorf("failed to edit interaction response: %w", util.WithoutRequestURL(err))
	}

	return msg, err
}

func (p *DiscordProvider) DeleteInteractionResponse(ctx context.Context, applicationID discord.AppID, token string) error {
	err := p.session.DeleteInteractionResponse(applicationID, token)
	if err != nil {
		return fmt.Errorf("failed to delete interaction response: %w", util.WithoutRequestURL(err))
	}

	return nil
}

func (p *DiscordProvider) CreateInteractionFollowup(ctx context.Context, applicationID discord.AppID, token string, data api.InteractionResponseData) (*discord.Message, error) {
	msg, err := p.session.FollowUpInteraction(applicationID, token, data)
	if err != nil {
		return nil, fmt.Errorf("failed to create interaction followup: %w", util.WithoutRequestURL(err))
	}

	return msg, nil
}

func (p *DiscordProvider) EditInteractionFollowup(ctx context.Context, applicationID discord.AppID, token string, messageID discord.MessageID, data api.EditInteractionResponseData) (*discord.Message, error) {
	msg, err := p.session.EditInteractionFollowup(applicationID, messageID, token, data)
	if err != nil {
		return nil, fmt.Errorf("failed to edit interaction followup: %w", util.WithoutRequestURL(err))
	}

	return msg, nil
}

func (p *DiscordProvider) DeleteInteractionFollowup(ctx context.Context, applicationID discord.AppID, token string, messageID discord.MessageID) error {
	err := p.session.DeleteInteractionFollowup(applicationID, messageID, token)
	if err != nil {
		return fmt.Errorf("failed to delete interaction followup: %w", util.WithoutRequestURL(err))
	}

	return nil
}

func (p *DiscordProvider) CreateMessage(ctx context.Context, channelID discord.ChannelID, message api.SendMessageData) (*discord.Message, error) {
	msg, err := p.session.SendMessageComplex(channelID, message)
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	return msg, nil
}

func (p *DiscordProvider) EditMessage(ctx context.Context, channelID discord.ChannelID, messageID discord.MessageID, message api.EditMessageData) (*discord.Message, error) {
	msg, err := p.session.EditMessageComplex(channelID, messageID, message)
	if err != nil {
		return nil, fmt.Errorf("failed to edit message: %w", err)
	}

	return msg, nil
}

func (p *DiscordProvider) CreateMessageReaction(ctx context.Context, channelID discord.ChannelID, messageID discord.MessageID, emoji discord.APIEmoji) error {
	err := p.session.React(channelID, messageID, emoji)
	if err != nil {
		return fmt.Errorf("failed to create message reaction: %w", err)
	}

	return nil
}

func (p *DiscordProvider) CreatePoll(ctx context.Context, channelID discord.ChannelID, data provider.CreatePollData) (*discord.Message, error) {
	// arikawa's SendMessageData has no poll field, so the request is built by hand.
	body := struct {
		Poll provider.CreatePollData `json:"poll"`
	}{
		Poll: data,
	}

	var msg discord.Message
	err := p.session.RequestJSON(
		&msg,
		http.MethodPost,
		api.EndpointChannels+channelID.String()+"/messages",
		httputil.WithJSONBody(body),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create poll: %w", err)
	}

	return &msg, nil
}

func (p *DiscordProvider) ForwardMessage(ctx context.Context, channelID discord.ChannelID, messageChannelID discord.ChannelID, messageID discord.MessageID) (*discord.Message, error) {
	// arikawa rejects messages without content, embeds, files or components,
	// which forwards are, so the request is built by hand.
	body := struct {
		MessageReference discord.MessageReference `json:"message_reference"`
	}{
		MessageReference: discord.MessageReference{
			Type:      discord.MessageReferenceTypeForward,
			MessageID: messageID,
			ChannelID: messageChannelID,
		},
	}

	var msg discord.Message
	err := p.session.RequestJSON(
		&msg,
		http.MethodPost,
		api.EndpointChannels+channelID.String()+"/messages",
		httputil.WithJSONBody(body),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to forward message: %w", err)
	}

	return &msg, nil
}

func (p *DiscordProvider) EditMember(ctx context.Context, guildID discord.GuildID, userID discord.UserID, data api.ModifyMemberData) error {
	err := p.session.ModifyMember(guildID, userID, data)
	if err != nil {
		return fmt.Errorf("failed to edit member: %w", err)
	}

	return nil
}

func (p *DiscordProvider) CreatePrivateChannel(ctx context.Context, userID discord.UserID) (*discord.Channel, error) {
	channel, err := p.session.CreatePrivateChannel(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create DM channel: %w", err)
	}

	return channel, nil
}

func (p *DiscordProvider) CreateChannel(ctx context.Context, guildID discord.GuildID, data api.CreateChannelData) (*discord.Channel, error) {
	channel, err := p.session.CreateChannel(guildID, data)
	if err != nil {
		return nil, fmt.Errorf("failed to create channel: %w", err)
	}

	return channel, nil
}

func (p *DiscordProvider) EditChannel(ctx context.Context, channelID discord.ChannelID, data api.ModifyChannelData) (*discord.Channel, error) {
	// arikawa's ModifyChannel discards the response body.
	var channel discord.Channel
	err := p.session.Client.WithContext(ctx).RequestJSON(
		&channel,
		http.MethodPatch,
		api.EndpointChannels+channelID.String(),
		httputil.WithJSONBody(data),
		httputil.WithHeaders(data.Header()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to edit channel: %w", err)
	}

	return &channel, nil
}

func (p *DiscordProvider) StartThreadWithMessage(ctx context.Context, channelID discord.ChannelID, messageID discord.MessageID, data api.StartThreadData) (*discord.Channel, error) {
	thread, err := p.session.StartThreadWithMessage(channelID, messageID, data)
	if err != nil {
		return nil, fmt.Errorf("failed to start thread with message: %w", err)
	}

	return thread, nil
}

func (p *DiscordProvider) StartThreadWithoutMessage(ctx context.Context, channelID discord.ChannelID, data api.StartThreadData) (*discord.Channel, error) {
	thread, err := p.session.StartThreadWithoutMessage(channelID, data)
	if err != nil {
		return nil, fmt.Errorf("failed to start thread without message: %w", err)
	}

	return thread, nil
}

func (p *DiscordProvider) StartThreadInForum(ctx context.Context, channelID discord.ChannelID, data api.StartForumThreadData) (*discord.Channel, error) {
	thread, err := p.session.StartThreadInForum(channelID, data)
	if err != nil {
		return nil, fmt.Errorf("failed to start thread in forum: %w", err)
	}

	return thread, nil
}

func (p *DiscordProvider) BotToken() string {
	return strings.TrimPrefix(p.session.Token, "Bot ")
}

func (p *DiscordProvider) APIRequest(ctx context.Context, req provider.DiscordAPIRequest) ([]byte, error) {
	if res, ok := p.cachedAPIResponse(req); ok {
		return res, nil
	}
	return util.DiscordAPIRequest(ctx, p.session.Client, req)
}

func (p *DiscordProvider) UpdateVoiceState(ctx context.Context, guildID discord.GuildID, channelID discord.ChannelID, selfMute bool, selfDeaf bool) error {
	if err := p.allowGatewayCommand(); err != nil {
		return err
	}
	if p.shared {
		// The session of a shared app has no other servers.
		if _, err := p.session.Guild(guildID); err != nil {
			return fmt.Errorf("failed to update voice state: %w", err)
		}
	}

	// Joining another channel or leaving stops the audio and closes the
	// connection playing it.
	if p.voice != nil {
		p.voice.Leave(p.appID, guildID)
	}

	err := p.session.SendGateway(ctx, &gateway.UpdateVoiceStateCommand{
		GuildID:   guildID,
		ChannelID: channelID,
		SelfMute:  selfMute,
		SelfDeaf:  selfDeaf,
	})
	if err != nil {
		return fmt.Errorf("failed to update voice state: %w", err)
	}

	return nil
}

func (p *DiscordProvider) PlayAudio(ctx context.Context, opts provider.PlayAudioOpts) error {
	if p.voice == nil {
		return fmt.Errorf("playing audio isn't available here")
	}
	features, err := p.featureProvider.AppFeatures(ctx, p.appID)
	if err != nil {
		return fmt.Errorf("failed to get app features: %w", err)
	}
	if !features.VoiceAudio {
		return fmt.Errorf("playing audio requires premium")
	}
	if err := p.allowGatewayCommand(); err != nil {
		return err
	}
	if p.shared {
		// Playing joins the channel over the gateway, like UpdateVoiceState.
		if _, err := p.session.Channel(opts.ChannelID); err != nil {
			return fmt.Errorf("failed to play audio: %w", err)
		}
		if _, err := p.session.Guild(opts.GuildID); err != nil {
			return fmt.Errorf("failed to play audio: %w", err)
		}
	}

	return p.voice.Play(ctx, p.appID, p.session, opts)
}

func (p *DiscordProvider) StopAudio(ctx context.Context, guildID discord.GuildID) error {
	if p.voice != nil {
		p.voice.Stop(p.appID, guildID)
	}
	return nil
}

func (p *DiscordProvider) UpdatePresence(ctx context.Context, status discord.Status, activity discord.Activity) error {
	if p.shared {
		return fmt.Errorf("this app runs on the Kite bot, whose status is the same in every server and can't be changed")
	}

	// Part of the same paid feature as rotating statuses in the app settings
	features, err := p.featureProvider.AppFeatures(ctx, p.appID)
	if err != nil {
		return fmt.Errorf("failed to get app features: %w", err)
	}
	if !features.RotatingStatus {
		return fmt.Errorf("setting the status from a flow requires a paid plan")
	}
	if err := p.allowGatewayCommand(); err != nil {
		return err
	}

	err = p.session.SendGateway(ctx, &gateway.UpdatePresenceCommand{
		Status:     status,
		Activities: []discord.Activity{activity},
	})
	if err != nil {
		return fmt.Errorf("failed to update presence: %w", err)
	}

	return nil
}

func (p *DiscordProvider) LeaveGuild(ctx context.Context, guildID discord.GuildID) error {
	err := p.session.Client.WithContext(ctx).LeaveGuild(guildID)
	if err != nil {
		return fmt.Errorf("failed to leave server: %w", err)
	}

	return nil
}

func (p *DiscordProvider) EditServerProfile(ctx context.Context, guildID discord.GuildID, data provider.ServerProfileData) error {
	features, err := p.featureProvider.AppFeatures(ctx, p.appID)
	if err != nil {
		return fmt.Errorf("failed to get app features: %w", err)
	}
	if !features.ServerProfiles {
		return fmt.Errorf("editing the server profile requires premium")
	}
	for _, image := range []option.NullableString{data.Avatar, data.Banner} {
		if image != nil && util.IsAnimatedImageDataURI(image.Val) && !features.AnimatedProfile {
			return fmt.Errorf("animated avatars and banners require a paid plan")
		}
	}
	if !p.rateLimiter.Allow(p.appID, serverProfileRateLimit(guildID)) {
		return fmt.Errorf("the server profile can only be changed 5 times a minute per server, try again in a bit")
	}

	return util.EditServerProfile(ctx, p.session.Client, guildID, data)
}

func (p *DiscordProvider) allowGatewayCommand() error {
	if !p.rateLimiter.Allow(p.appID, gatewayCommandRateLimit) {
		return fmt.Errorf("blocks that change the status or voice state are rate limited, try again in a few seconds")
	}
	return nil
}

func (p *DiscordProvider) AppVerifyKey(ctx context.Context) (string, error) {
	app, err := p.appStore.App(ctx, p.appID)
	if err != nil {
		return "", fmt.Errorf("failed to get app: %w", err)
	}
	if app.DiscordVerifyKey.Valid {
		return app.DiscordVerifyKey.String, nil
	}

	// Fetched the first time it's needed, as it never changes.
	discordApp, err := p.session.Client.WithContext(ctx).CurrentApplication()
	if err != nil {
		return "", fmt.Errorf("failed to get the app's public key from Discord: %w", err)
	}
	if err := p.appStore.UpdateAppDiscordVerifyKey(ctx, p.appID, discordApp.VerifyKey); err != nil {
		slog.Error(
			"Failed to store app verify key",
			slog.String("app_id", p.appID),
			slog.String("error", err.Error()),
		)
	}
	return discordApp.VerifyKey, nil
}

func (p *DiscordProvider) MarkInteractionResponded(interactionID discord.InteractionID) {
	p.interactionResponseMutex.Lock()
	defer p.interactionResponseMutex.Unlock()
	p.interactionsWithResponse[interactionID] = struct{}{}
}

func (p *DiscordProvider) HasCreatedInteractionResponse(ctx context.Context, interactionID discord.InteractionID) (bool, error) {
	p.interactionResponseMutex.Lock()
	defer p.interactionResponseMutex.Unlock()

	_, ok := p.interactionsWithResponse[interactionID]
	return ok, nil
}

func (p *DiscordProvider) AutoDeferInteraction(
	ctx context.Context,
	interactionID discord.InteractionID,
	interactionToken string,
	response api.InteractionResponse,
) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(1500 * time.Millisecond):
		hasCreatedResponse, err := p.HasCreatedInteractionResponse(ctx, interactionID)
		if err != nil {
			return
		}

		if !hasCreatedResponse {
			_, err := p.CreateInteractionResponse(ctx, interactionID, interactionToken, response)
			if err != nil {
				slog.Error(
					"Failed to auto-defer interaction",
					slog.String("interaction_id", interactionID.String()),
					slog.String("error", err.Error()),
				)
			}
		}
	}
}

type LogProvider struct {
	appID    string
	logStore store.LogStore

	links entityLinks
}

func NewLogProvider(appID string, logStore store.LogStore, links entityLinks) *LogProvider {
	return &LogProvider{
		appID:    appID,
		logStore: logStore,
		links:    links,
	}
}

func (p *LogProvider) CreateLogEntry(ctx context.Context, level provider.LogLevel, message string) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	err := p.logStore.CreateLogEntry(ctx, model.LogEntry{
		AppID:           p.appID,
		Level:           model.LogLevel(level),
		Message:         message,
		CommandID:       p.links.CommandID,
		EventListenerID: p.links.EventListenerID,
		MessageID:       p.links.MessageID,
		CreatedAt:       time.Now().UTC(),
	})
	// Like storeLogEntry, entries of what was deleted while it ran are dropped.
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		slog.Error(
			"Failed to create log entry",
			slog.String("app_id", p.appID),
			slog.String("error", err.Error()),
		)
	}
}

type HTTPProvider struct {
	client *http.Client
}

func NewHTTPProvider(client *http.Client) *HTTPProvider {
	return &HTTPProvider{
		client: client,
	}
}

func (p *HTTPProvider) HTTPRequest(ctx context.Context, req *http.Request) (*http.Response, error) {
	return p.client.Do(req)
}

func (p *HTTPProvider) HTTPRequestWithoutRedirects(ctx context.Context, req *http.Request) (*http.Response, error) {
	client := *p.client
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return client.Do(req)
}

type AIProvider struct {
	appID  string
	client *openai.Client
	// searchClient is OpenRouter's API, used for web searches when set.
	searchClient *openai.Client
}

func NewAIProvider(appID string, client *openai.Client, searchClient *openai.Client) *AIProvider {
	return &AIProvider{
		appID:        appID,
		client:       client,
		searchClient: searchClient,
	}
}

// openRouterWebSearch is the web search tool of OpenRouter's API. Parallel's
// fast search costs $0.001, a tenth of OpenAI's, and reads less of each page.
// max_uses bills at most that many searches when the model asks for more,
// which OpenAI's max_tool_calls doesn't.
func openRouterWebSearch(maxSearches int) []map[string]any {
	params := map[string]any{
		"engine":         "parallel",
		"mode":           "fast",
		"max_results":    5,
		"max_characters": 1500,
	}
	if maxSearches > 0 {
		params["max_uses"] = maxSearches
	}
	return []map[string]any{{"type": "openrouter:web_search", "parameters": params}}
}

func (p *AIProvider) CreateResponse(ctx context.Context, opts provider.CreateResponseOpts) (provider.AIResponse, error) {
	client := p.client
	model := opts.Model
	var reqOpts []openaioption.RequestOption
	tools := []responses.ToolUnionParam{}
	if slices.Contains(opts.Tools, provider.AIToolTypeWebSearch) {
		if p.searchClient != nil {
			client = p.searchClient
			// The tiers are OpenAI's models.
			model = "openai/" + opts.Model
			reqOpts = append(reqOpts,
				openaioption.WithJSONSet("tools", openRouterWebSearch(opts.MaxToolCalls)),
				// Zero data retention endpoints only, even if the account's
				// privacy settings don't require it.
				openaioption.WithJSONSet("provider", map[string]any{"zdr": true}),
			)
		} else {
			tools = append(tools, responses.ToolParamOfWebSearch(responses.WebSearchToolTypeWebSearch))
		}
	}

	inputs := responses.ResponseInputParam{}
	if opts.SystemPrompt != "" {
		inputs = append(inputs, responses.ResponseInputItemUnionParam{
			OfMessage: &responses.EasyInputMessageParam{
				Role: responses.EasyInputMessageRoleSystem,
				Content: responses.EasyInputMessageContentUnionParam{
					OfString: openai.String(opts.SystemPrompt),
				},
			},
		})
	}
	inputs = append(inputs, responses.ResponseInputItemUnionParam{
		OfMessage: &responses.EasyInputMessageParam{
			Role: responses.EasyInputMessageRoleUser,
			Content: responses.EasyInputMessageContentUnionParam{
				OfString: openai.String(opts.Prompt),
			},
		},
	})

	params := responses.ResponseNewParams{
		Model: model,
		Input: responses.ResponseNewParamsInputUnion{
			OfInputItemList: inputs,
		},
		Tools: tools,
		// Prompts contain Discord message content, which OpenAI shouldn't keep.
		Store: openai.Bool(false),
	}
	if opts.MaxOutputTokens > 0 {
		params.MaxOutputTokens = openai.Int(int64(opts.MaxOutputTokens))
	}
	if opts.ReasoningEffort != "" {
		params.Reasoning = shared.ReasoningParam{Effort: shared.ReasoningEffort(opts.ReasoningEffort)}
	}
	// OpenRouter's search limits itself with max_uses.
	if opts.MaxToolCalls > 0 && client == p.client {
		params.MaxToolCalls = openai.Int(int64(opts.MaxToolCalls))
	}
	if opts.JSONSchema != nil {
		format := responses.ResponseFormatTextConfigParamOfJSONSchema(opts.JSONSchema.Name, opts.JSONSchema.Schema)
		format.OfJSONSchema.Strict = openai.Bool(true)
		params.Text = responses.ResponseTextConfigParam{Format: format}
	}

	resp, err := client.Responses.New(ctx, params, reqOpts...)
	if err != nil {
		return provider.AIResponse{}, fmt.Errorf("failed to create response: %w", err)
	}

	webSearches := 0
	for _, item := range resp.Output {
		if item.Type == "web_search_call" || item.Type == "openrouter:web_search" {
			webSearches++
		}
	}
	// What each app costs in AI, which credits don't tell.
	slog.Info(
		"AI block response",
		slog.String("app_id", p.appID),
		slog.String("model", model),
		slog.String("status", string(resp.Status)),
		slog.Int("input_tokens", int(resp.Usage.InputTokens)),
		slog.Int("cached_input_tokens", int(resp.Usage.InputTokensDetails.CachedTokens)),
		slog.Int("output_tokens", int(resp.Usage.OutputTokens)),
		slog.Int("web_searches", webSearches),
		// In dollars, only from OpenRouter.
		slog.String("cost", resp.Usage.JSON.ExtraFields["cost"].Raw()),
	)

	res := provider.AIResponse{
		Text:         resp.OutputText(),
		OutputTokens: int(resp.Usage.OutputTokens),
	}

	// Reasoning can use up the whole token budget and leave no answer, which
	// would otherwise pass as an empty but successful one.
	if res.Text == "" && resp.Status == responses.ResponseStatusIncomplete {
		return res, fmt.Errorf("response incomplete: %s", resp.IncompleteDetails.Reason)
	}
	return res, nil
}

const openRouterDecisionsURL = "https://openrouter.ai/api/alpha/decisions"

// DecisionProvider asks decision models through OpenRouter's decisions API.
type DecisionProvider struct {
	client *http.Client
	apiKey string
	url    string
}

func NewDecisionProvider(client *http.Client, apiKey string) *DecisionProvider {
	return &DecisionProvider{
		client: client,
		apiKey: apiKey,
		url:    openRouterDecisionsURL,
	}
}

type decisionQuestion struct {
	Type         provider.DecisionType `json:"type"`
	Instructions string                `json:"instructions"`
	Criteria     any                   `json:"criteria"`
}

type decisionAnswer struct {
	Choice        string             `json:"choice"`
	Noul          float64            `json:"noul"`
	Score         float64            `json:"score"`
	Confidence    *float64           `json:"confidence"`
	Probabilities map[string]float64 `json:"probabilities"`
}

func (p *DecisionProvider) Decide(ctx context.Context, opts provider.DecideOpts) (provider.Decision, error) {
	var criteria any
	switch opts.Type {
	case provider.DecisionTypeScore:
		criteria = opts.Levels
	default:
		// Options without guidance are sent as null, which the API takes as
		// just the name.
		options := make(map[string]any, len(opts.Options))
		for name, guidance := range opts.Options {
			if guidance == "" {
				options[name] = nil
			} else {
				options[name] = guidance
			}
		}
		criteria = options
	}

	body, err := json.Marshal(map[string]any{
		"model": opts.Model,
		"state": opts.Input,
		"questions": map[string]decisionQuestion{
			"answer": {
				Type:         opts.Type,
				Instructions: opts.Question,
				Criteria:     criteria,
			},
		},
	})
	if err != nil {
		return provider.Decision{}, fmt.Errorf("failed to marshal decision request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.url, bytes.NewReader(body))
	if err != nil {
		return provider.Decision{}, fmt.Errorf("failed to create decision request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return provider.Decision{}, fmt.Errorf("failed to get decision: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var res struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&res)

		// Problems with Kite's own key or credits are the operator's, not
		// something the app's flow should show.
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusPaymentRequired, http.StatusForbidden:
			slog.Error("OpenRouter rejected decision request", slog.Int("status", resp.StatusCode), slog.String("message", res.Error.Message))
			return provider.Decision{}, errors.New("failed to get decision: AI is unavailable right now")
		}
		return provider.Decision{}, fmt.Errorf("failed to get decision: status %d: %s", resp.StatusCode, res.Error.Message)
	}

	var res struct {
		Answers map[string]decisionAnswer `json:"answers"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1024*1024)).Decode(&res); err != nil {
		return provider.Decision{}, fmt.Errorf("failed to decode decision: %w", err)
	}

	answer, ok := res.Answers["answer"]
	if !ok {
		return provider.Decision{}, errors.New("decision has no answer")
	}

	decision := provider.Decision{
		Choice: answer.Choice,
		Noul:   answer.Noul,
		Score:  answer.Score,
	}
	if answer.Confidence != nil {
		decision.Confidence = *answer.Confidence
	} else {
		decision.Confidence = answer.Probabilities[answer.Choice]
	}
	return decision, nil
}

// noDecisionProvider is used without an OpenRouter key. It fails, as a flow
// shouldn't act on an answer no model gave.
type noDecisionProvider struct{}

func (noDecisionProvider) Decide(ctx context.Context, opts provider.DecideOpts) (provider.Decision, error) {
	return provider.Decision{}, errors.New("AI decisions aren't configured")
}

// Variable IDs come from user-authored flow data, so lookups are scoped to the app.
type VariableProvider struct {
	appID              string
	variableStore      store.VariableStore
	variableValueStore store.VariableValueStore

	// Whether each variable of the app is scoped, loaded the first time it's
	// needed. The provider lives for one flow run.
	mu     sync.Mutex
	scoped map[string]bool
}

func NewVariableProvider(appID string, variableStore store.VariableStore, variableValueStore store.VariableValueStore) *VariableProvider {
	return &VariableProvider{
		appID:              appID,
		variableStore:      variableStore,
		variableValueStore: variableValueStore,
	}
}

func (p *VariableProvider) VariableScoped(ctx context.Context, id string) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.scoped == nil {
		variables, err := p.variableStore.VariablesByAppWithoutTotals(ctx, p.appID)
		if err != nil {
			return false, fmt.Errorf("failed to get variables: %w", err)
		}

		p.scoped = make(map[string]bool, len(variables))
		for _, v := range variables {
			p.scoped[v.ID] = v.Scoped
		}
	}

	return p.scoped[id], nil
}

func (p *VariableProvider) UpdateVariable(ctx context.Context, id string, scope null.String, operation provider.VariableOperation, value thing.Thing) (thing.Thing, error) {
	v := model.VariableValue{
		VariableID: id,
		Scope:      scope,
		Data:       value,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}

	newValue, err := p.variableValueStore.UpdateVariableValue(ctx, p.appID, operation, v)
	if err != nil {
		return thing.Null, fmt.Errorf("failed to %s variable value: %w", operation, err)
	}

	return newValue.Data, nil
}

func (p *VariableProvider) Variable(ctx context.Context, id string, scope null.String) (thing.Thing, error) {
	row, err := p.variableValueStore.VariableValue(ctx, p.appID, id, scope)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return thing.Null, provider.ErrNotFound
		}
		return thing.Null, fmt.Errorf("failed to get variable value: %w", err)
	}

	return row.Data, nil
}

func (p *VariableProvider) VariableValues(ctx context.Context, id string, opts provider.VariableListOptions) ([]provider.VariableValue, error) {
	rows, err := p.variableValueStore.ListVariableValues(ctx, p.appID, id, opts.ScopePrefix, string(opts.Sort), opts.Limit, opts.Skip)
	if err != nil {
		return nil, fmt.Errorf("failed to list variable values: %w", err)
	}

	values := make([]provider.VariableValue, len(rows))
	for i, row := range rows {
		values[i] = provider.VariableValue{
			Scope:     row.Scope,
			Value:     row.Data,
			UpdatedAt: row.UpdatedAt,
		}
	}
	return values, nil
}

func (p *VariableProvider) DeleteVariable(ctx context.Context, id string, scope null.String) error {
	err := p.variableValueStore.DeleteVariableValue(ctx, p.appID, id, scope)
	if err != nil {
		return fmt.Errorf("failed to delete variable value: %w", err)
	}

	return nil
}

type MessageTemplateProvider struct {
	// Template IDs come from user-authored flow data, so lookups are scoped to
	// the app to keep a flow from using another app's templates.
	appID                string
	messageStore         store.MessageStore
	messageInstanceStore store.MessageInstanceStore
}

func NewMessageTemplateProvider(appID string, messageStore store.MessageStore, messageInstanceStore store.MessageInstanceStore) *MessageTemplateProvider {
	return &MessageTemplateProvider{
		appID:                appID,
		messageStore:         messageStore,
		messageInstanceStore: messageInstanceStore,
	}
}

func (p *MessageTemplateProvider) MessageTemplate(ctx context.Context, id string) (*message.MessageData, error) {
	message, err := p.messageStore.Message(ctx, p.appID, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	return &message.Data, nil
}

func (p *MessageTemplateProvider) LinkMessageTemplateInstance(ctx context.Context, instance provider.MessageTemplateInstance) error {
	message, err := p.messageStore.Message(ctx, p.appID, instance.MessageTemplateID)
	if err != nil {
		return fmt.Errorf("failed to get message: %w", err)
	}

	_, err = p.messageInstanceStore.CreateMessageInstance(ctx, p.appID, &model.MessageInstance{
		MessageID:        message.ID,
		DiscordMessageID: instance.MessageID.String(),
		DiscordChannelID: instance.ChannelID.String(),
		DiscordGuildID:   instance.GuildID.String(),
		Ephemeral:        instance.Ephemeral,
		Hidden:           true,
		FlowSources:      message.FlowSources,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("failed to create message instance: %w", err)
	}

	return nil
}

// maxPendingTimers bounds the durable sleeps an app can have waiting, a busy
// listener could otherwise create one for every message.
const maxPendingTimers = 1000

// timerExpiry is how long after resume_at a timer that couldn't resume, e.g.
// because the app's gateway was down, is kept before it's deleted.
const timerExpiry = time.Hour

type ResumePointProvider struct {
	resumePointStore store.ResumePointStore
	tokenCrypt       *util.SymmetricCrypt

	appID string
	links entityLinks
	// waits learns about flows that wait for a message or reaction.
	waits *WaitTracker
}

func NewResumePointProvider(
	resumePointStore store.ResumePointStore,
	tokenCrypt *util.SymmetricCrypt,
	appID string,
	links entityLinks,
) *ResumePointProvider {
	return &ResumePointProvider{
		resumePointStore: resumePointStore,
		tokenCrypt:       tokenCrypt,
		appID:            appID,
		links:            links,
	}
}

// timerFields checks the app's limit of pending timers and prepares the
// columns only timers have.
func (p *ResumePointProvider) timerFields(ctx context.Context, s flow.ResumePoint) (resumeAt, expiresAt null.Time, interactionToken null.String, err error) {
	pending, err := p.resumePointStore.CountPendingTimerResumePoints(ctx, p.appID)
	if err != nil {
		return resumeAt, expiresAt, interactionToken, fmt.Errorf("failed to count pending timers: %w", err)
	}
	if pending >= maxPendingTimers {
		return resumeAt, expiresAt, interactionToken, fmt.Errorf("too many sleeping flows, at most %d can wait at the same time", maxPendingTimers)
	}

	if s.InteractionToken != "" {
		token, err := p.tokenCrypt.EncryptString(s.InteractionToken)
		if err != nil {
			return resumeAt, expiresAt, interactionToken, fmt.Errorf("failed to encrypt interaction token: %w", err)
		}
		interactionToken = null.StringFrom(token)
	}

	return null.TimeFrom(s.ResumeAt), null.TimeFrom(s.ResumeAt.Add(timerExpiry)), interactionToken, nil
}

func (p *ResumePointProvider) CreateResumePoint(ctx context.Context, s flow.ResumePoint) (flow.ResumePoint, error) {
	if s.ID == "" {
		s.ID = util.UniqueID()
	}

	var expiresAt, resumeAt null.Time
	var interactionToken null.String
	switch s.Type {
	case flow.ResumePointTypeModal:
		expiresAt = null.NewTime(time.Now().UTC().Add(time.Hour*1), true)
	case flow.ResumePointTypeTimer, flow.ResumePointTypeWait:
		var err error
		resumeAt, expiresAt, interactionToken, err = p.timerFields(ctx, s)
		if err != nil {
			return s, err
		}
	}

	var waitType, waitChannelID, waitUserID, waitMessageID, waitAfterID null.String
	var waitUntil null.Time
	if s.Type == flow.ResumePointTypeWait && s.Wait != nil {
		waitType = null.StringFrom(string(s.Wait.Type))
		waitChannelID = null.StringFrom(s.Wait.ChannelID.String())
		waitUserID = null.NewString(s.Wait.UserID.String(), s.Wait.UserID.IsValid())
		waitMessageID = null.NewString(s.Wait.MessageID.String(), s.Wait.MessageID.IsValid())
		waitAfterID = null.NewString(s.Wait.AfterID.String(), s.Wait.AfterID.IsValid())
		waitUntil = null.TimeFrom(s.Wait.Until)
	}

	// TODO: Implement some kind of expiration for other resume point types
	// Maybe based on last usage?

	err := p.resumePointStore.CreateResumePoint(ctx, &model.ResumePoint{
		ID:                s.ID,
		Type:              model.ResumePointType(s.Type),
		AppID:             p.appID,
		CommandID:         p.links.CommandID,
		EventListenerID:   p.links.EventListenerID,
		MessageID:         p.links.MessageID,
		MessageInstanceID: p.links.MessageInstanceID,
		FlowSourceID:      p.links.FlowSourceID,
		FlowNodeID:        s.NodeID,
		FlowState:         s.State,
		CreatedAt:         time.Now().UTC(),
		ExpiresAt:         expiresAt,
		ResumeAt:          resumeAt,
		InteractionToken:  interactionToken,
		WaitType:          waitType,
		WaitChannelID:     waitChannelID,
		WaitUserID:        waitUserID,
		WaitMessageID:     waitMessageID,
		WaitUntil:         waitUntil,
		WaitAfterID:       waitAfterID,
	})
	if err == nil && s.Type == flow.ResumePointTypeWait && s.Wait != nil {
		p.waits.Add(p.appID, s.Wait.ChannelID, s.Wait.Until)
	}

	return s, err
}

type ValueProvider struct {
	pluginInstanceID string
	pluginValueStore store.PluginValueStore
}

func NewValueProvider(pluginInstanceID string, pluginValueStore store.PluginValueStore) *ValueProvider {
	return &ValueProvider{
		pluginInstanceID: pluginInstanceID,
		pluginValueStore: pluginValueStore,
	}
}

func (p *ValueProvider) UpdateValue(ctx context.Context, key string, op provider.VariableOperation, value thing.Thing) (thing.Thing, error) {
	v := model.PluginValue{
		PluginInstanceID: p.pluginInstanceID,
		Key:              key,
		Value:            value,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}

	newValue, err := p.pluginValueStore.UpdatePluginValue(ctx, op, v)
	if err != nil {
		return thing.Null, fmt.Errorf("failed to %s plugin value: %w", op, err)
	}

	return newValue.Value, nil
}

func (p *ValueProvider) GetValue(ctx context.Context, key string) (thing.Thing, error) {
	v, err := p.pluginValueStore.GetPluginValue(ctx, p.pluginInstanceID, key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return thing.Null, nil
		}
		return thing.Null, fmt.Errorf("failed to get plugin value: %w", err)
	}

	return v.Value, nil
}

func (p *ValueProvider) DeleteValue(ctx context.Context, key string) error {
	err := p.pluginValueStore.DeletePluginValue(ctx, p.pluginInstanceID, key)
	if err != nil {
		return fmt.Errorf("failed to delete plugin value: %w", err)
	}

	return nil
}

type RobloxProvider struct {
	client *http.Client
}

func NewRobloxProvider(client *http.Client) *RobloxProvider {
	return &RobloxProvider{
		client: client,
	}
}

func (p *RobloxProvider) UserByID(ctx context.Context, id int64) (*thing.RobloxUserValue, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://users.roblox.com/v1/users/%d", id), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create roblox user request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get roblox user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// User-not-found is a normal outcome here. Drain first: closing an
		// unread body makes net/http drop the connection instead of pooling it,
		// so every miss would otherwise cost a fresh TCP + TLS handshake.
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4*1024))
		return nil, provider.ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, robloxError(resp, "failed to get roblox user")
	}

	var v thing.RobloxUserValue
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return nil, fmt.Errorf("failed to decode roblox user: %w", err)
	}

	return &v, nil
}

func (p *RobloxProvider) UsersByUsername(ctx context.Context, username string) ([]thing.RobloxUserValue, error) {
	data := struct {
		Usernames []string `json:"usernames"`
	}{
		Usernames: []string{username},
	}

	body, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal roblox users request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://users.roblox.com/v1/usernames/users", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create roblox users request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get roblox users: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, robloxError(resp, "failed to get roblox users")
	}

	var v struct {
		Data []thing.RobloxUserValue `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return nil, fmt.Errorf("failed to decode roblox users: %w", err)
	}

	return v.Data, nil
}

func (p *RobloxProvider) UserAvatarURL(ctx context.Context, id int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://thumbnails.roblox.com/v1/users/avatar-headshot?userIds=%d&size=150x150&format=Png", id), nil)
	if err != nil {
		return "", fmt.Errorf("failed to create roblox avatar request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to get roblox avatar: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", robloxError(resp, "failed to get roblox avatar")
	}

	var v struct {
		Data []struct {
			State    string `json:"state"`
			ImageURL string `json:"imageUrl"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return "", fmt.Errorf("failed to decode roblox avatar: %w", err)
	}

	// Avatars that are blocked or still rendering have no usable image.
	if len(v.Data) == 0 || v.Data[0].State != "Completed" {
		return "", nil
	}
	return v.Data[0].ImageURL, nil
}

// robloxError reads the error of a failed Roblox request. Without it, the
// error body decodes into an empty user.
func robloxError(resp *http.Response, msg string) error {
	if resp.StatusCode == http.StatusTooManyRequests {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4*1024))
		return fmt.Errorf("%s: Roblox is rate limiting requests, try again later", msg)
	}

	var res struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&res)
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4*1024))
	if len(res.Errors) > 0 && res.Errors[0].Message != "" {
		return fmt.Errorf("%s: status %d: %s", msg, resp.StatusCode, res.Errors[0].Message)
	}
	return fmt.Errorf("%s: status %d", msg, resp.StatusCode)
}

type SecretProvider struct {
	appID          string
	appSecretStore store.AppSecretStore
	tokenCrypt     *util.SymmetricCrypt

	// Decrypted secrets, as a flow can send the same request many times.
	mu     sync.Mutex
	values map[string]string
}

func NewSecretProvider(appID string, appSecretStore store.AppSecretStore, tokenCrypt *util.SymmetricCrypt) *SecretProvider {
	return &SecretProvider{
		appID:          appID,
		appSecretStore: appSecretStore,
		tokenCrypt:     tokenCrypt,
	}
}

// Secrets only decrypts the secrets a flow uses.
func (p *SecretProvider) Secrets(ctx context.Context, names []string) (map[string]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	var missing []string
	for _, name := range names {
		if _, ok := p.values[name]; !ok {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		secrets, err := p.appSecretStore.AppSecretsByNames(ctx, p.appID, missing)
		if err != nil {
			return nil, fmt.Errorf("failed to get secrets: %w", err)
		}

		if p.values == nil {
			p.values = make(map[string]string, len(secrets))
		}
		for _, secret := range secrets {
			value, err := p.tokenCrypt.DecryptString(secret.ValueEncrypted)
			if err != nil {
				return nil, fmt.Errorf("failed to decrypt secret %s: %w", secret.Name, err)
			}
			p.values[secret.Name] = value
		}
	}

	res := make(map[string]string, len(names))
	for _, name := range names {
		if value, ok := p.values[name]; ok {
			res[name] = value
		}
	}
	return res, nil
}

type IntegrationProvider struct {
	appID               string
	appSecretStore      store.AppSecretStore
	appIntegrationStore store.AppIntegrationStore
	tokenCrypt          *util.SymmetricCrypt

	// Loaded once per run, as blocks in loops need them again and again.
	mu          sync.Mutex
	choices     map[string]bool
	credentials map[string]string
}

func NewIntegrationProvider(appID string, appSecretStore store.AppSecretStore, appIntegrationStore store.AppIntegrationStore, tokenCrypt *util.SymmetricCrypt) *IntegrationProvider {
	return &IntegrationProvider{
		appID:               appID,
		appSecretStore:      appSecretStore,
		appIntegrationStore: appIntegrationStore,
		tokenCrypt:          tokenCrypt,
	}
}

func (p *IntegrationProvider) Choice(ctx context.Context, integrationID string) (null.Bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.choices == nil {
		rows, err := p.appIntegrationStore.AppIntegrations(ctx, p.appID)
		if err != nil {
			return null.Bool{}, fmt.Errorf("failed to get integrations: %w", err)
		}
		p.choices = make(map[string]bool, len(rows))
		for _, row := range rows {
			p.choices[row.IntegrationID] = row.Enabled
		}
	}

	enabled, ok := p.choices[integrationID]
	return null.NewBool(enabled, ok), nil
}

func (p *IntegrationProvider) Credential(ctx context.Context, integrationID string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if value, ok := p.credentials[integrationID]; ok {
		return value, nil
	}

	secret, err := p.appSecretStore.AppIntegrationCredential(ctx, p.appID, integrationID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", provider.ErrNotFound
		}
		return "", fmt.Errorf("failed to get credential: %w", err)
	}

	value, err := p.tokenCrypt.DecryptString(secret.ValueEncrypted)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt credential: %w", err)
	}

	if p.credentials == nil {
		p.credentials = map[string]string{}
	}
	p.credentials[integrationID] = value
	return value, nil
}
