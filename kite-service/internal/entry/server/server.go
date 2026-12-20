package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api"
	"github.com/kitecloud/kite/kite-service/internal/config"
	"github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/core/bundle"
	"github.com/kitecloud/kite/kite-service/internal/core/command"
	"github.com/kitecloud/kite/kite-service/internal/core/engine"
	"github.com/kitecloud/kite/kite-service/internal/core/event"
	"github.com/kitecloud/kite/kite-service/internal/core/flowai"
	"github.com/kitecloud/kite/kite-service/internal/core/gateway"
	"github.com/kitecloud/kite/kite-service/internal/core/notify"
	"github.com/kitecloud/kite/kite-service/internal/core/plan"
	"github.com/kitecloud/kite/kite-service/internal/core/prescreen"
	"github.com/kitecloud/kite/kite-service/internal/core/sharedbot"
	"github.com/kitecloud/kite/kite-service/internal/core/testrun"
	"github.com/kitecloud/kite/kite-service/internal/core/usage"
	"github.com/kitecloud/kite/kite-service/internal/db/postgres"
	"github.com/kitecloud/kite/kite-service/internal/db/s3"
	"github.com/kitecloud/kite/kite-service/internal/metrics"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/js"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/counting"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/starboard"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
)

func StartServer(c context.Context, cfg *config.Config) error {
	patchDiscordProxyURL(cfg)

	pg, err := postgres.New(postgres.BuildConnectionDSN(cfg.Database.Postgres), cfg.ClusterCount)
	if err != nil {
		slog.With("error", err).Error("Failed to create postgres client")
		return fmt.Errorf("failed to create postgres client: %w", err)
	}
	metrics.PublishDBPool(func() any { return pg.PoolStats() })

	if err := bundle.SyncOfficial(c, pg, cfg.SharedBot.GrantedIntents()); err != nil {
		return fmt.Errorf("failed to sync official bundles: %w", err)
	}

	// S3 is optional. Without it Kite runs fine, just without support for
	// assets, so a failure here must not stop the server from starting.
	var objectStore store.ObjectStore = store.DisabledObjectStore{}
	s3Client, err := s3.New(cfg.Database.S3)
	if err != nil {
		slog.With("error", err).Warn("Failed to create S3 client, continuing without support for assets")
	} else {
		objectStore = s3Client
	}

	// Bounded: this is the first call that actually reaches S3, and it blocks
	// startup. Without a deadline a configured but unreachable endpoint stalls
	// the whole server for minutes on minio's dial timeout and retries.
	assetCtx, cancelAssetCtx := context.WithTimeout(context.Background(), 10*time.Second)
	assetStore, err := postgres.NewAssetStore(assetCtx, pg, objectStore)
	cancelAssetCtx()
	if err != nil && !errors.Is(err, store.ErrObjectStoreDisabled) {
		slog.With("error", err).Warn("Failed to create asset store, continuing without support for assets")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	configureHTTPTransport(cfg)
	warnUnverifiedBillingWebhook(cfg)
	warnUnverifiedPaddleWebhook(cfg)
	// Clusters run on the same host, so each gets its own port, like the API.
	debugCfg := cfg.Debug
	debugCfg.Port += cfg.ClusterIndex
	if cfg.RunSharedBot {
		// After the ports of the clusters.
		debugCfg.Port = cfg.Debug.Port + cfg.ClusterCount
	}
	startDebugServer(ctx, debugCfg)
	heapDumpName := fmt.Sprintf("cluster-%d", cfg.ClusterIndex)
	if cfg.RunSharedBot {
		heapDumpName = "shared"
	}
	go watchHeap(ctx, cfg.Debug, heapDumpName, 5*time.Minute, 2*time.Second)

	tokenCrypt, err := util.NewSymmetricCrypt(cfg.Encryption.TokenEncryptionKey)
	if err != nil {
		slog.With("error", err).Error("Failed to create token crypt")
		return fmt.Errorf("failed to create token crypt: %w", err)
	}

	for id, integration := range cfg.Integrations {
		if err := flow.ConfigureIntegration(id, integration.APIKey, integration.AppID); err != nil {
			return fmt.Errorf("failed to configure integration: %w", err)
		}
	}

	var openaiClient openai.Client
	var flowAssistant *flowai.Assistant
	if cfg.OpenAI.APIKey != "" {
		openaiClient = openai.NewClient(option.WithAPIKey(cfg.OpenAI.APIKey))
		flowAssistant = flowai.NewAssistant(&openaiClient, flowai.Config{
			Model:           cfg.Assistant.Model,
			ReasoningEffort: cfg.Assistant.ReasoningEffort,
			MaxOutputTokens: cfg.Assistant.MaxOutputTokens,
			Format:          cfg.Assistant.Format,
			Decisions:       flowAIDecisions(cfg),
			Pages:           flowai.NewLinkReader(cfg.Assistant.JinaAPIKey),
		})
	}

	// The OpenAI SDK works with OpenRouter's API, for web searches.
	var openRouterClient *openai.Client
	if cfg.OpenRouter.APIKey != "" {
		client := openai.NewClient(
			option.WithAPIKey(cfg.OpenRouter.APIKey),
			option.WithBaseURL("https://openrouter.ai/api/v1/"),
		)
		openRouterClient = &client
	}

	cooldownProvider := provider.NewMemoryCooldownProvider()
	go cooldownProvider.Run(ctx)

	pluginRegistry := plugin.NewRegistry()
	pluginRegistry.Register(
		counting.NewCountingPlugin(),
		starboard.NewStarboardPlugin(),
	)

	planManager := plan.NewPlanManager(pg, pg, pg, pg, plan.PlansFromConfig(cfg.Billing.Plans), plan.PlanManagerConfig{
		DiscordBotToken:      cfg.Discord.BotToken,
		DiscordGuildID:       cfg.Discord.GuildID,
		DiscordCreatorRoleID: cfg.Discord.CreatorRoleID,
		CreditAddon:          plan.CreditAddonFromConfig(cfg.Billing.CreditAddon),
	})

	httpClient := engineHTTPClient(cfg)

	engine := engine.NewEngine(
		engine.Env{
			Config: engine.EngineConfig{
				MaxStackDepth:          cfg.Engine.MaxStackDepth,
				MaxOperations:          cfg.Engine.MaxOperations,
				MaxCredits:             cfg.Engine.MaxCredits,
				ClusterCount:           cfg.ClusterCount,
				ClusterIndex:           cfg.ClusterIndex,
				SharedApps:             cfg.RunSharedBot,
				PopulateInterval:       cfg.Engine.PopulateInterval,
				RemoveDanglingInterval: cfg.Engine.RemoveDanglingInterval,
				PopulateOverlap:        cfg.Engine.PopulateOverlap,
			},
			AppStore:             pg,
			FeatureProvider:      planManager,
			LogStore:             pg,
			UsageStore:           pg,
			MessageStore:         pg,
			MessageInstanceStore: pg,
			CommandStore:         pg,
			EventListenerStore:   pg,
			PluginInstanceStore:  pg,
			PluginValueStore:     pg,
			PluginRegistry:       pluginRegistry,
			VariableStore:        pg,
			VariableValueStore:   pg,
			AppSecretStore:       pg,
			AppIntegrationStore:  pg,
			ResumePointStore:     pg,
			HttpClient:           httpClient,
			OpenaiClient:         &openaiClient,
			OpenRouterAPIKey:     cfg.OpenRouter.APIKey,
			OpenRouterClient:     openRouterClient,
			TokenCrypt:           tokenCrypt,
			CooldownProvider:     cooldownProvider,
			Voice:                engine.NewVoiceManager(assetStore),
		},
	)
	engine.Run(ctx)

	handler := event.NewEventHandlerWrapper(engine, pg)

	sharedBot := sharedbot.New(cfg.SharedBot.Token)
	if cfg.RunSharedBot {
		if sharedBot == nil {
			return errors.New("the Kite bot needs shared_bot.token")
		}

		sharedGateway := sharedbot.NewGateway(sharedBot, pg, handler, sharedbot.GatewayConfig{
			Intents:          cfg.SharedBot.GrantedIntents(),
			PopulateInterval: cfg.Engine.PopulateInterval,
			AppBaseURL:       cfg.App.PublicBaseURL,
		})
		if err := sharedGateway.Run(ctx); err != nil {
			return fmt.Errorf("failed to start the Kite bot: %w", err)
		}
		engine.RunScheduler(ctx, sharedGateway)
		js.Warm(ctx, time.Minute)

		// The API, command deploys and other jobs run in the clusters.
		<-c.Done()
		return nil
	}

	// A nil *sharedbot.Bot would be a SharedBot that isn't nil.
	var commandSharedBot command.SharedBot
	if sharedBot != nil {
		commandSharedBot = sharedBot
	}
	commandManager := command.NewCommandManager(pg, pg, pg, pluginRegistry, tokenCrypt, commandSharedBot)

	gateway := gateway.NewGatewayManager(pg, pg, planManager, handler, tokenCrypt, pluginRegistry, gateway.GatewayManagerConfig{
		ClusterCount:           cfg.ClusterCount,
		ClusterIndex:           cfg.ClusterIndex,
		PopulateInterval:       cfg.Gateway.PopulateInterval,
		RemoveDanglingInterval: cfg.Gateway.RemoveDanglingInterval,
		PopulateOverlap:        cfg.Gateway.PopulateOverlap,
		StartInterval:          cfg.Gateway.StartInterval,
		AppBaseURL:             cfg.App.PublicBaseURL,
	})
	gateway.Run(ctx)
	engine.RunScheduler(ctx, gateway)

	// After the gateways have reconnected, which is when the server is
	// busiest after a deploy.
	js.Warm(ctx, time.Minute)

	notifier := notify.NewNotifier(cfg.Discord.BotToken, cfg.Discord.ReviewChannelID, cfg.App.PublicBaseURL)

	creditNotifier := notify.NewAppOwnerNotifier(pg, tokenCrypt, notifier, cfg.App.PublicBaseURL)
	paddleClient, err := billing.NewPaddleClient(cfg.Billing.Paddle)
	if err != nil {
		return fmt.Errorf("failed to create paddle client: %w", err)
	}

	usage := usage.NewUsageManager(pg, pg, pg, pg, pg, pg, pg, assetStore, pg, pg, pg, pg, planManager, creditNotifier)

	if cfg.IsPrimaryCluster() {
		planManager.Run(ctx)
		usage.Run(ctx)
		commandManager.Run(ctx)

		if cfg.OpenAI.APIKey != "" && cfg.Prescreen.Model != "" {
			go prescreen.New(&openaiClient, cfg.Prescreen.Model, pg, notifier).Run(ctx)
		}

		lemonSqueezyClient := billing.NewReconcileLemonSqueezyClient(cfg.Billing.LemonSqueezyAPIKey, cfg.Billing.LemonSqueezySigningSecret)
		if lemonSqueezyClient != nil || paddleClient != nil {
			billing.NewSubscriptionManager(pg, pg, planManager, lemonSqueezyClient, paddleClient).Run(ctx)
		}
	}

	apiServer := api.NewAPIServer(api.APIServerConfig{
		ClusterCount:          cfg.ClusterCount,
		ClusterIndex:          cfg.ClusterIndex,
		SecureCookies:         cfg.API.SecureCookies,
		StrictCookies:         cfg.API.StrictCookies,
		APIPublicBaseURL:      cfg.API.PublicBaseURL,
		AppPublicBaseURL:      cfg.App.PublicBaseURL,
		DiscordClientID:       cfg.Discord.ClientID,
		DiscordClientSecret:   cfg.Discord.ClientSecret,
		DiscordBotToken:       cfg.Discord.BotToken,
		UserLimits:            cfg.UserLimits,
		AssistantMaxRepairs:   cfg.Assistant.MaxRepairs,
		AdminUserIDs:          cfg.App.AdminUserIDs,
		HTTPClient:            httpClient,
		SharedBot:             sharedBot,
		SharedBotClientSecret: cmp.Or(cfg.SharedBot.ClientSecret, cfg.Discord.ClientSecret),
		Billing: api.BillingConfig{
			LemonSqueezyAPIKey:        cfg.Billing.LemonSqueezyAPIKey,
			LemonSqueezySigningSecret: cfg.Billing.LemonSqueezySigningSecret,
			LemonSqueezyStoreID:       cfg.Billing.LemonSqueezyStoreID,
			TestMode:                  cfg.Billing.TestMode,
			Paddle:                    cfg.Billing.Paddle,
			PaddleClient:              paddleClient,
			CheckoutProvider:          cfg.Billing.CheckoutProvider,
			MoveLinks:                 billing.NewMoveLinkSigner(cfg.Encryption.TokenEncryptionKey),
			Plans:                     cfg.Billing.Plans,
			Sale:                      cfg.Billing.Sale,
		},
	},
		pg, pg, pg, pg, pg, pg, pg, pg, pg, pg, pg, pg, pg, pg, pg,
		assetStore, sharedbot.NewAppStateManager(gateway, pg, sharedBot), engine.WebhookRunner(gateway), testrun.NewRunner(engine.Env(), gateway), planManager, pluginRegistry, tokenCrypt, commandManager,
		pg, flowAssistant, pg, pg, pg, pg, pg, pg, pg, pg,
		notifier,
	)
	address := fmt.Sprintf("%s:%d", cfg.API.Host, cfg.API.Port)
	if err := apiServer.Serve(ctx, address); err != nil {
		slog.With("error", err).Error("Failed to start API server")
		return fmt.Errorf("failed to start API server: %w", err)
	}

	return nil
}
