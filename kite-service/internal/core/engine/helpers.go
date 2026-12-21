package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"github.com/kitecloud/kite/kite-service/pkg/eval"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"github.com/kitecloud/kite/kite-service/pkg/thing"
	"github.com/openai/openai-go/v2"
	"gopkg.in/guregu/null.v4"
)

type Env struct {
	Config               EngineConfig
	AppStore             store.AppStore
	FeatureProvider      FeatureProvider
	BlockRateLimiter     *BlockRateLimiter
	WebhookCache         *WebhookCache
	LogStore             store.LogStore
	UsageStore           store.UsageStore
	MessageStore         store.MessageStore
	MessageInstanceStore store.MessageInstanceStore
	CommandStore         store.CommandStore
	EventListenerStore   store.EventListenerStore
	PluginInstanceStore  store.PluginInstanceStore
	PluginValueStore     store.PluginValueStore
	PluginRegistry       *plugin.Registry
	VariableStore        store.VariableStore
	VariableValueStore   store.VariableValueStore
	ResumePointStore     store.ResumePointStore
	AppSecretStore       store.AppSecretStore
	AppIntegrationStore  store.AppIntegrationStore
	HttpClient           *http.Client
	OpenaiClient         *openai.Client
	OpenRouterAPIKey     string
	// OpenRouterClient is OpenRouter's API, if there's a key.
	OpenRouterClient *openai.Client
	TokenCrypt       *util.SymmetricCrypt
	CooldownProvider provider.CooldownProvider
	// Voice keeps the voice connections that play audio. Without it, flows
	// can't play audio.
	Voice *VoiceManager
	// Waits knows which apps have flows that wait for a message or reaction.
	// Without it, those flows only time out.
	Waits *WaitTracker
	// Invites works out which invite members joined with. Without it, the
	// invite of Member Join flows is empty.
	Invites *InviteTracker
}

type entityLinks struct {
	CommandID         null.String
	EventListenerID   null.String
	MessageID         null.String
	MessageInstanceID null.Int
	FlowSourceID      null.String // For message templates that have multiple flows
	// EventSource tells Discord event listeners, scheduled tasks and webhooks
	// apart for usage records. They are all event listeners otherwise. The
	// zero value counts as Discord.
	EventSource model.EventSource
}

func (l entityLinks) usageRecordType() model.UsageRecordType {
	switch {
	case l.EventListenerID.Valid:
		switch l.EventSource {
		case model.EventSourceWebhook:
			return model.UsageRecordTypeWebhookFlowExecution
		case model.EventSourceSchedule:
			return model.UsageRecordTypeScheduleFlowExecution
		}
		return model.UsageRecordTypeEventListenerFlowExecution
	case l.MessageID.Valid:
		return model.UsageRecordTypeMessageFlowExecution
	default:
		return model.UsageRecordTypeCommandFlowExecution
	}
}

// FlowProviders returns the providers flows of the app run with, for test
// runs to wrap.
func (s Env) FlowProviders(appID string, session *state.State) flow.FlowProviders {
	return s.flowProviders(appID, session, entityLinks{})
}

// discordProvider is the app's Discord provider. Shared apps can't change the
// Kite bot's status or voice.
func (s Env) discordProvider(appID string, session *state.State) *DiscordProvider {
	p := NewDiscordProvider(appID, s.AppStore, s.FeatureProvider, s.BlockRateLimiter, s.WebhookCache, session, s.Voice)
	p.shared = s.Config.SharedApps
	return p
}

func (s Env) flowProviders(appID string, session *state.State, links entityLinks) flow.FlowProviders {
	var aiProvider provider.AIProvider = &provider.MockAIProvider{}
	if s.OpenaiClient != nil {
		aiProvider = NewAIProvider(appID, s.OpenaiClient, s.OpenRouterClient)
	}

	var decisionProvider provider.DecisionProvider = noDecisionProvider{}
	if s.OpenRouterAPIKey != "" {
		decisionProvider = NewDecisionProvider(s.HttpClient, s.OpenRouterAPIKey)
	}

	var cooldownProvider provider.CooldownProvider = &provider.MockCooldownProvider{}
	if s.CooldownProvider != nil {
		cooldownProvider = s.CooldownProvider
	}

	return flow.FlowProviders{
		Discord: s.discordProvider(appID, session),
		Roblox:  NewRobloxProvider(s.HttpClient),
		Log: NewLogProvider(
			appID,
			s.LogStore,
			links,
		),
		HTTP:            NewHTTPProvider(s.HttpClient),
		AI:              aiProvider,
		Decision:        decisionProvider,
		MessageTemplate: NewMessageTemplateProvider(appID, s.MessageStore, s.MessageInstanceStore),
		Variable:        NewVariableProvider(appID, s.VariableStore, s.VariableValueStore),
		Cooldown:        cooldownProvider,
		ResumePoint:     s.resumePointProvider(appID, links),
		Secret:          NewSecretProvider(appID, s.AppSecretStore, s.TokenCrypt),
		Integration:     NewIntegrationProvider(appID, s.AppSecretStore, s.AppIntegrationStore, s.TokenCrypt),
	}
}

func (s Env) resumePointProvider(appID string, links entityLinks) *ResumePointProvider {
	p := NewResumePointProvider(
		s.ResumePointStore,
		s.TokenCrypt,
		appID,
		links,
	)
	p.waits = s.Waits
	return p
}

// FlowContextData is the trigger of a flow, for test runs.
func FlowContextData(event gateway.Event) flow.FlowContextData {
	return flowContextData(event)
}

func flowContextData(event gateway.Event) flow.FlowContextData {
	if e, ok := event.(*gateway.InteractionCreateEvent); ok {
		return &InteractionData{interaction: &e.InteractionEvent}
	}
	return &EventData{event: event}
}

func (s Env) flowContext(
	ctx context.Context,
	appID string,
	session *state.State,
	data flow.FlowContextData,
	links entityLinks,
	state *flow.FlowContextState,
	node *flow.CompiledFlowNode,
) *flow.FlowContext {
	return s.FlowContextWithProviders(ctx, appID, session, data, s.flowProviders(appID, session, links), state, node)
}

// FlowContextWithProviders is flowContext with other providers, like the ones
// of test runs.
func (s Env) FlowContextWithProviders(
	ctx context.Context,
	appID string,
	session *state.State,
	data flow.FlowContextData,
	providers flow.FlowProviders,
	state *flow.FlowContextState,
	node *flow.CompiledFlowNode,
) *flow.FlowContext {
	var evalCtx eval.Context
	if i := data.Interaction(); i != nil {
		evalCtx = eval.NewContextFromInteraction(i, session)
	} else {
		evalCtx = eval.NewContextFromEvent(data.Event(), session)
	}

	var earlier []eval.Context
	if state != nil {
		earlier = make([]eval.Context, len(state.Triggers))
		for i := range state.Triggers {
			earlier[i] = triggerEvalContext(&state.Triggers[i], session)
		}
	}

	// Earlier interactions and events are of the same app.
	app, _ := evalCtx.Env["app"].(*eval.AppEnv)
	if app != nil {
		for _, c := range earlier {
			c.Env["app"] = app
		}
	}
	evalCtx.SetResumeContext(earlier)

	// Every node of a flow has its parameters, also when it's resumed.
	params := map[string]any{}
	if node != nil && node.Parameters != nil {
		params = node.Parameters
	}
	evalCtx.Env["params"] = params

	fCtx := flow.NewContext(
		ctx,
		flow.Timeout,
		data,
		providers,
		flow.FlowContextLimits{
			MaxStackDepth: s.Config.MaxStackDepth,
			MaxOperations: s.Config.MaxOperations,
			MaxCredits:    s.Config.MaxCredits,
		},
		evalCtx,
		state,
	)

	// The install count and credits are only loaded when a flow uses them,
	// within the timeout of the flow.
	if app != nil {
		appStore := s.AppStore
		app.SetUserInstallCount(func() (int, error) {
			count, err := appStore.AppDiscordUserInstallCount(fCtx, appID)
			if err != nil {
				return 0, fmt.Errorf("failed to get app user install count: %w", err)
			}
			return int(count.Int64), nil
		})

		usageStore, features := s.UsageStore, s.FeatureProvider
		if usageStore != nil && features != nil {
			app.SetCredits(func() (eval.AppCredits, error) {
				start, end := util.StartAndEndOfMonth(time.Now().UTC())
				used, err := usageStore.UsageCreditsUsedBetween(fCtx, appID, start, end)
				if err != nil {
					return eval.AppCredits{}, fmt.Errorf("failed to get credits used: %w", err)
				}
				appFeatures, err := features.AppFeatures(fCtx, appID)
				if err != nil {
					return eval.AppCredits{}, fmt.Errorf("failed to get credit limit: %w", err)
				}
				return eval.AppCredits{Used: used, Limit: appFeatures.UsageCreditsPerMonth}, nil
			})
		}
	}

	// A Member Join listener that uses the invite waited for it before the
	// flow started.
	if invite := inviteFromContext(ctx); invite != nil {
		evalCtx.SetInvite(invite)
	}

	return fCtx
}

func triggerEvalContext(trigger *flow.FlowTrigger, session *state.State) eval.Context {
	if trigger.Interaction != nil {
		return eval.NewContextFromInteraction(trigger.Interaction, session)
	}
	return eval.NewContextFromEvent(trigger.Event, session)
}

func (s Env) executeFlowEvent(
	ctx context.Context,
	appID string,
	node *flow.CompiledFlowNode,
	session *state.State,
	event gateway.Event,
	links entityLinks,
	state *flow.FlowContextState,
) {
	defer s.recoverPanic(appID, links)

	var botID discord.UserID
	if session != nil {
		botID = session.Ready().User.ID
	}

	// Filters only look at the event, so events they drop skip building the
	// flow context.
	data := flowContextData(event)
	if !node.FilterEvent(data, botID) {
		return
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	fCtx := s.flowContext(ctx, appID, session, data, links, state, node)
	defer fCtx.Cancel()

	s.finishFlowRun(appID, links, fCtx, node.Execute(fCtx), "Failed to execute flow event")
}

// executeFlowAfterSleep continues a flow after the durable sleep in node. event
// is the interaction or event the flow ran with before it suspended. reply is
// the message or reaction a flow that waits for one continues with, nil when
// it continues after a sleep or because the wait timed out.
func (s Env) executeFlowAfterSleep(
	ctx context.Context,
	appID string,
	node *flow.CompiledFlowNode,
	session *state.State,
	event gateway.Event,
	links entityLinks,
	state *flow.FlowContextState,
	reply *thing.Thing,
) {
	defer s.recoverPanic(appID, links)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	fCtx := s.flowContext(ctx, appID, session, flowContextData(event), links, state, node)
	defer fCtx.Cancel()

	// The sleep acknowledged the interaction before suspending, so responses
	// have to be follow-ups.
	if interaction := fCtx.Data.Interaction(); interaction != nil {
		fCtx.Discord.MarkInteractionResponded(interaction.ID)
	}

	if reply != nil {
		s.finishFlowRun(appID, links, fCtx, node.ResumeWithReply(fCtx, *reply), "Failed to execute flow after wait")
		return
	}
	s.finishFlowRun(appID, links, fCtx, node.ResumeAfterSleep(fCtx), "Failed to execute flow after sleep")
}

// finishFlowRun records the error and usage of a flow execution.
func (s Env) finishFlowRun(appID string, links entityLinks, fCtx *flow.FlowContext, err error, errMessage string) {
	if err != nil {
		entry := newLogEntry(appID, model.LogLevelError, fmt.Sprintf("%s: %v", errMessage, err), links)

		info := flow.DescribeError(err)
		entry.NodeID = null.NewString(info.NodeID, info.NodeID != "")
		entry.NodeType = null.NewString(string(info.NodeType), info.NodeType != "")
		entry.ErrorCode = null.StringFrom(string(info.Code))
		entry.Details = info.Details

		s.storeLogEntry(entry)
	}

	s.createUsageRecord(
		appID,
		fCtx.CreditsUsed(),
		links,
	)
}

func (s Env) createLogEntry(appID string, level model.LogLevel, message string, links entityLinks) {
	s.storeLogEntry(newLogEntry(appID, level, message, links))
}

func newLogEntry(appID string, level model.LogLevel, message string, links entityLinks) model.LogEntry {
	return model.LogEntry{
		AppID:           appID,
		Level:           level,
		Message:         message,
		CommandID:       links.CommandID,
		EventListenerID: links.EventListenerID,
		MessageID:       links.MessageID,
		CreatedAt:       time.Now().UTC(),
	}
}

func (s Env) storeLogEntry(entry model.LogEntry) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	// Create log entry which will be displayed in the dashboard
	err := s.LogStore.CreateLogEntry(ctx, entry)
	// Deleted while it ran, like an event listener removed in the meantime,
	// so there's nowhere to show the entry.
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		slog.With("error", err).With("app_id", entry.AppID).Error("Failed to create log entry from engine")
	}
}

func (s Env) createUsageRecord(appID string, creditsUsed int, links entityLinks) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()

	start := time.Now()
	err := s.UsageStore.CreateUsageRecord(ctx, model.UsageRecord{
		AppID:           appID,
		Type:            links.usageRecordType(),
		CommandID:       links.CommandID,
		EventListenerID: links.EventListenerID,
		MessageID:       links.MessageID,
		CreditsUsed:     creditsUsed,
		CreatedAt:       time.Now().UTC(),
	})
	duration := time.Since(start)

	if duration > time.Second*10 {
		slog.With("duration", duration).
			With("app_id", appID).
			Warn("Usage record creation took longer than 10 seconds")
	}

	if err != nil {
		slog.With("error", err).With("app_id", appID).Error("Failed to create usage record from engine")
	}
}

func (s Env) recoverPanic(appID string, links entityLinks) {
	if r := recover(); r != nil {
		slog.With("error", r).
			With("app_id", appID).
			With("command_id", links.CommandID.String).
			With("message_id", links.MessageID.String).
			With("event_listener_id", links.EventListenerID.String).
			Error("Recovered from panic in engine handler")
		fmt.Println(fmt.Sprintf("%s", r), "\n", string(debug.Stack()))

		s.createLogEntry(
			appID,
			model.LogLevelError,
			fmt.Sprintf("Recovered from panic: %v", r),
			links,
		)
	}
}
