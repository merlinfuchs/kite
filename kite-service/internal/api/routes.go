package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/access"
	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/apitoken"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/app"
	appsetup "github.com/kitecloud/kite/kite-service/internal/api/handler/app_setup"
	appstate "github.com/kitecloud/kite/kite-service/internal/api/handler/app_state"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/appsecret"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/asset"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/auth"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/billing"
	bundlehandler "github.com/kitecloud/kite/kite-service/internal/api/handler/bundle"
	bundleinstall "github.com/kitecloud/kite/kite-service/internal/api/handler/bundle_install"
	bundlereview "github.com/kitecloud/kite/kite-service/internal/api/handler/bundle_review"
	commandhandler "github.com/kitecloud/kite/kite-service/internal/api/handler/command"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/discordapi"
	eventlistener "github.com/kitecloud/kite/kite-service/internal/api/handler/event_listener"
	flowaihandler "github.com/kitecloud/kite/kite-service/internal/api/handler/flowai"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/flowtest"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/integration"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/itemversion"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/logs"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/lookup"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/message"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/oauth"
	pluginhandler "github.com/kitecloud/kite/kite-service/internal/api/handler/plugin"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/sharecode"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/stats"
	storagehandler "github.com/kitecloud/kite/kite-service/internal/api/handler/storage"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/usage"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/user"
	userbadge "github.com/kitecloud/kite/kite-service/internal/api/handler/user_badge"
	userban "github.com/kitecloud/kite/kite-service/internal/api/handler/user_ban"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/variable"
	"github.com/kitecloud/kite/kite-service/internal/api/session"
	corebilling "github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/core/command"
	"github.com/kitecloud/kite/kite-service/internal/core/flowai"
	"github.com/kitecloud/kite/kite-service/internal/core/notify"
	"github.com/kitecloud/kite/kite-service/internal/core/plan"
	"github.com/kitecloud/kite/kite-service/internal/core/sharedbot"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	kiteweb "github.com/merlinfuchs/kite/kite-web"
)

func (s *APIServer) RegisterRoutes(
	userStore store.UserStore,
	sessionStore store.SessionStore,
	shareCodeStore store.ShareCodeStore,
	appStore store.AppStore,
	logStore store.LogStore,
	usageStore store.UsageStore,
	commandStore store.CommandStore,
	variableStore store.VariableStore,
	variableValueStore store.VariableValueStore,
	messageStore store.MessageStore,
	messageInstanceStore store.MessageInstanceStore,
	eventListenerStore store.EventListenerStore,
	pluginInstanceStore store.PluginInstanceStore,
	subscriptionStore store.SubscriptionStore,
	entitlementStore store.EntitlementStore,
	assetStore store.AssetStore,
	appStateManager store.AppStateManager,
	webhookRunner eventlistener.WebhookRunner,
	flowTestRunner flowtest.Runner,
	planManager *plan.PlanManager,
	pluginRegistry *plugin.Registry,
	tokenCrypt *util.SymmetricCrypt,
	commandManager *command.CommandManager,
	assistantPromptStore store.AssistantPromptStore,
	flowAssistant *flowai.Assistant,
	appSecretStore store.AppSecretStore,
	appIntegrationStore store.AppIntegrationStore,
	statsStore store.StatsStore,
	bundleInstallStore store.BundleInstallStore,
	bundleStore store.BundleStore,
	itemVersionStore store.ItemVersionStore,
	apiTokenStore store.APITokenStore,
	oauthCodeStore store.OAuthCodeStore,
	storageStatsStore store.StorageStatsStore,
	notifier *notify.Notifier,
) {
	sessionManager := session.NewSessionManager(session.SessionManagerConfig{
		StrictCookies: s.config.StrictCookies,
		SecureCookies: s.config.SecureCookies,
	}, sessionStore, apiTokenStore)
	accessManager := access.NewAccessManager(
		appStore,
		commandStore,
		variableStore,
		messageStore,
		eventListenerStore,
		pluginInstanceStore,
		planManager,
		userStore,
		sharedbot.NewMembers(s.config.SharedBot),
	)

	cacheManager, err := handler.NewCacheManager(10000)
	if err != nil {
		panic(err)
	}

	webHandler, err := kiteweb.NewHandler()
	if err == nil {
		slog.Info("Website embedded")
		s.mux.Handle("/", webHandler)
	} else {
		// 404 handler
		slog.Info("Website not embedded, set 'embedweb' build tag to embed it.")
		s.mux.Handle("/", handler.APIHandler(func(c *handler.Context) error {
			return handler.ErrNotFound("unknown_route", "Route not found")
		}))
	}

	v1Group := handler.Group(
		s.mux, "/v1",
		handler.ClusterIndexProvider(s.config.ClusterCount, s.config.ClusterIndex),
	)

	v1Group.Get("/health", func(c *handler.Context) error {
		return c.Send(http.StatusOK, []byte("OK"))
	})

	// Public totals for the website
	statsHandler := stats.NewStatsHandler(statsStore)
	v1Group.Get("/stats", handler.Typed(statsHandler.HandleStatsGet))

	// Bundles are public, like the templates on the website. A token gets the
	// user's own ones too, so the MCP server can add them.
	bundleHandler := bundlehandler.NewBundleHandler(bundleStore, userStore, planManager)
	v1Group.AllowAPIToken().Get("/bundles", handler.Typed(bundleHandler.HandleBundleList), sessionManager.OptionalSession)
	// The user's own bundles are only visible to them.
	v1Group.AllowAPIToken().Get("/bundles/{bundleID}", handler.Typed(bundleHandler.HandleBundleGet), sessionManager.OptionalSession)

	// Auth routes
	authHandler := auth.NewAuthHandler(auth.AuthHandlerConfig{
		SecureCookies:       s.config.SecureCookies,
		AppPublicBaseURL:    s.config.AppPublicBaseURL,
		APIPublicBaseURL:    s.config.APIPublicBaseURL,
		DiscordClientID:     s.config.DiscordClientID,
		DiscordClientSecret: s.config.DiscordClientSecret,
	}, userStore, appStore, sessionManager, auth.InstallConfig{
		Bot:            s.config.SharedBot,
		ClientSecret:   s.config.SharedBotClientSecret,
		MaxAppsPerUser: s.config.UserLimits.MaxAppsPerUser,
	})

	authGroup := v1Group.Group("/auth")
	authGroup.Get("/login", authHandler.HandleAuthLogin)
	authGroup.Get("/login/callback", authHandler.HandleAuthLoginCallback)
	authGroup.Get("/install", authHandler.HandleInstall)
	authGroup.Get("/install/callback", authHandler.HandleInstallCallback)
	authGroup.Post("/logout", handler.Typed(authHandler.HandleAuthLogout))

	// User routes
	userHandler := user.NewUserHandler(userStore, s.config.AdminUserIDs, planManager)

	usersGroup := v1Group.Group("/users", sessionManager.RequireSession)
	usersGroup.Get("/{userID}", handler.Typed(userHandler.HandlerUserGet))

	// API token routes. They don't allow API tokens, like every group without
	// AllowAPIToken, so a leaked token can't make more.
	apiTokenHandler := apitoken.NewAPITokenHandler(apiTokenStore, appStore, s.config.UserLimits.MaxAPITokensPerUser)

	apiTokensGroup := usersGroup.Group("/@me/api-tokens")
	apiTokensGroup.Get("/", handler.Typed(apiTokenHandler.HandleAPITokenList))
	apiTokensGroup.AllowAPITokenWithoutScope().Get("/current", handler.Typed(apiTokenHandler.HandleAPITokenCurrentGet))
	apiTokensGroup.Post("/",
		handler.TypedWithBody(apiTokenHandler.HandleAPITokenCreate),
		handler.RateLimitByUser(10, time.Minute),
	)
	apiTokensGroup.Delete("/{tokenID}", handler.Typed(apiTokenHandler.HandleAPITokenDelete))

	// OAuth routes, so clients like Claude get tokens without users making
	// one. The consent page is on the website and approves with the session.
	oauthHandler := oauth.NewOAuthHandler(oauth.OAuthHandlerConfig{
		Issuer:                s.config.APIPublicBaseURL,
		AuthorizationEndpoint: s.config.AppPublicBaseURL + "/oauth/authorize",
		Resources:             []string{s.config.AppPublicBaseURL + "/api/mcp"},
		MaxAPITokensPerUser:   s.config.UserLimits.MaxAPITokensPerUser,
	}, oauth.NewMetadataClientFetcher(s.config.HTTPClient), apiTokenStore, oauthCodeStore, appStore)

	s.mux.Handle("GET "+oauth.MetadataPath, handler.APIHandler(oauthHandler.HandleMetadata))
	s.mux.Handle("POST "+oauth.TokenPath, handler.APIHandler(oauthHandler.HandleOAuthToken))
	oauthGroup := v1Group.Group("/oauth")
	// Getting the request fetches the client's metadata document.
	oauthGroup.Get("/authorize",
		handler.Typed(oauthHandler.HandleOAuthAuthorizeGet),
		sessionManager.RequireSession,
		handler.RateLimitByUser(30, time.Minute),
	)
	oauthGroup.Post("/authorize",
		handler.TypedWithBody(oauthHandler.HandleOAuthAuthorize),
		sessionManager.RequireSession,
		handler.RateLimitByUser(10, time.Minute),
	)

	// For the user lookup tool on the website. Discord doesn't allow showing
	// the profiles to anyone, so it needs a login.
	lookupHandler, err := lookup.NewLookupHandler(s.config.DiscordBotToken)
	if err != nil {
		panic(err)
	}
	lookupGroup := v1Group.Group("/lookup", sessionManager.RequireSession)
	lookupGroup.Get("/users/{userID}",
		handler.Typed(lookupHandler.HandleUserGet),
		handler.RateLimitByUser(20, time.Minute),
	)

	// Share code routes
	shareCodeHandler := sharecode.NewShareCodeHandler(shareCodeStore)

	// Not under an app because codes are usually imported into a different app.
	shareCodesGroup := v1Group.Group("/share-codes", sessionManager.RequireSession)
	// Low so codes can't be enumerated, importing is a rare manual action.
	shareCodesGroup.Get("/{code}",
		handler.Typed(shareCodeHandler.HandleShareCodeGet),
		handler.RateLimitByUser(10, time.Minute),
	)

	// App routes
	appHandler := app.NewAppHandler(
		appStore,
		userStore,
		s.config.UserLimits.MaxAppsPerUser,
		tokenCrypt,
		appStateManager,
	)

	appsGroup := v1Group.Group("/apps",
		sessionManager.RequireSession,
		handler.RateLimitByUser(60, time.Minute),
	)
	// API tokens can only use the routes an MCP client needs to build an
	// app's commands, event listeners and messages, which allow them with
	// AllowAPIToken. Deleting apps, changing their bot, billing,
	// collaborators and the like need a login. A token that can edit flows
	// can still do anything the bot can and read the app's secrets through
	// them, so a leaked token is about as bad as a leaked login.
	appsGroup.AllowAPIToken().Get("/", handler.Typed(appHandler.HandleAppList))
	// Creating an app checks the bot token with Discord, and Discord blocks
	// Kite's IP for all bots after too many failed requests.
	appsGroup.Post("/",
		handler.TypedWithBody(appHandler.HandleAppCreate),
		handler.RateLimitByUser(5, time.Minute),
	)

	// Apps on the Kite bot can only change things with the routes that allow
	// them, see AllowSharedApp. They only run the official templates they add.
	appGroup := appsGroup.Group("/{appID}", accessManager.AppAccess, accessManager.CustomBotOnly)
	sharedAppGroup := appGroup.AllowSharedApp()
	appGroup.AllowAPIToken().Get("/", handler.Typed(appHandler.HandleAppGet))
	sharedAppGroup.Put("/",
		handler.TypedWithBody(appHandler.HandleAppUpdate),
		handler.RateLimitByUser(2, time.Minute),
	)
	appGroup.Put("/status", handler.TypedWithBody(appHandler.HandleAppStatusUpdate))
	sharedAppGroup.Post("/switch-to-custom",
		handler.TypedWithBody(appHandler.HandleAppSwitchToCustom),
		handler.RateLimitByUser(2, time.Minute),
	)
	sharedAppGroup.Put("/credit-notices", handler.TypedWithBody(appHandler.HandleAppCreditNoticesUpdate))
	appGroup.Put("/token",
		handler.TypedWithBody(appHandler.HandleAppTokenUpdate),
		handler.RateLimitByUser(2, time.Minute),
	)
	sharedAppGroup.Delete("/", handler.Typed(appHandler.HandleAppDelete))
	appGroup.AllowAPIToken().Get("/emojis",
		handler.Typed(appHandler.HandleAppEmojisList),
		handler.CacheByUser(cacheManager, time.Minute),
	)
	appGroup.AllowAPIToken().Get("/entities", handler.Typed(appHandler.HandleAppEntityList))
	appGroup.Get("/collaborators", handler.Typed(appHandler.HandleAppCollaboratorsList))
	// Who can change an app on the Kite bot follows Manage Server in its
	// server, see the install, so they don't allow it.
	appGroup.Post("/collaborators", handler.TypedWithBody(appHandler.HandleAppCollaboratorCreate))
	appGroup.Delete("/collaborators/{userID}", handler.Typed(appHandler.HandleAppCollaboratorDelete))
	appGroup.Get("/collaborators/invites", handler.Typed(appHandler.HandleAppCollaboratorInviteList))
	appGroup.Delete("/collaborators/invites/{discordUsername}", handler.Typed(appHandler.HandleAppCollaboratorInviteDelete))
	appGroup.Post("/share-codes",
		handler.TypedWithBody(shareCodeHandler.HandleShareCodeCreate),
		handler.RateLimitByUser(10, time.Minute),
	)

	// Billing routes
	lemonSqueezyClient := corebilling.NewLemonSqueezyClient(
		s.config.Billing.LemonSqueezyAPIKey,
		s.config.Billing.LemonSqueezySigningSecret,
	)
	subscriptionManager := corebilling.NewSubscriptionManager(
		subscriptionStore, entitlementStore, planManager, lemonSqueezyClient, s.config.Billing.PaddleClient,
	)

	billingHandler := billing.NewBillingHandler(billing.BillingHandlerConfig{
		LemonSqueezyStoreID:       s.config.Billing.LemonSqueezyStoreID,
		LemonSqueezySigningSecret: s.config.Billing.LemonSqueezySigningSecret,
		TestMode:                  s.config.Billing.TestMode,
		AppPublicBaseURL:          s.config.AppPublicBaseURL,
		Sale:                      s.config.Billing.Sale,
		Paddle:                    s.config.Billing.Paddle,
		CheckoutProvider:          model.SubscriptionSource(s.config.Billing.CheckoutProvider),
		MoveLinks:                 s.config.Billing.MoveLinks,
	}, userStore, subscriptionStore, planManager, subscriptionManager, lemonSqueezyClient, s.config.Billing.PaddleClient)

	v1Group.Post("/billing/webhook", handler.Typed(billingHandler.HandleWebhook))
	v1Group.Get("/billing/plans", handler.Typed(billingHandler.HandleBillingPlanList))
	v1Group.Get("/billing/sale", handler.Typed(billingHandler.HandleBillingSaleGet))
	v1Group.Get("/billing/credit-addon", handler.Typed(billingHandler.HandleBillingCreditAddonGet))
	v1Group.Post("/billing/move-link", handler.TypedWithBody(billingHandler.HandleSubscriptionMoveLink))

	userBillingGroup := v1Group.Group("/billing", sessionManager.RequireSession)
	userBillingGroup.Post("/subscriptions/{subscriptionID}/manage", handler.Typed(billingHandler.HandleSubscriptionManage))

	appBillingGroup := sharedAppGroup.Group("/billing")
	appBillingGroup.Get("/subscriptions", handler.Typed(billingHandler.HandleAppSubscriptionList))
	appBillingGroup.Post("/checkout", handler.TypedWithBody(billingHandler.HandleAppCheckout))
	appBillingGroup.Put("/subscriptions/{subscriptionID}/plan", handler.TypedWithBody(billingHandler.HandleSubscriptionPlanUpdate))
	appBillingGroup.Post("/subscriptions/{subscriptionID}/move", handler.Typed(billingHandler.HandleSubscriptionMove))
	appBillingGroup.Post("/subscriptions/{subscriptionID}/resume", handler.Typed(billingHandler.HandleSubscriptionResume))
	appBillingGroup.Put("/subscriptions/{subscriptionID}/credit-addon", handler.TypedWithBody(billingHandler.HandleSubscriptionCreditAddonUpdate))
	appBillingGroup.Post("/subscriptions/{subscriptionID}/credit-addon/preview", handler.TypedWithBody(billingHandler.HandleSubscriptionCreditAddonPreview))
	// MCP clients read the plan's limits, like its monthly credits.
	appBillingGroup.AllowAPIToken().Get("/features", handler.Typed(billingHandler.HandleFeaturesGet))

	// Log routes
	logHandler := logs.NewLogHandler(logStore)

	logsGroup := appGroup.Group("/logs", accessManager.AppAccess).AllowAPIToken()
	logsGroup.Get("/", handler.Typed(logHandler.HandleLogEntryList))
	logsGroup.Get("/summary", handler.Typed(logHandler.HandleLogSummaryGet))

	// Flow AI routes
	flowAIHandler := flowaihandler.NewFlowAIHandler(assistantPromptStore, variableStore, appSecretStore, appIntegrationStore, bundleStore, bundleInstallStore, flowAssistant, s.config.AssistantMaxRepairs)

	// Apps on the Kite bot only run templates, so they get none of the routes
	// for building their own, see CustomBotOnly.
	flowAIGroup := appGroup.Group("/flow-ai")
	flowAIGroup.Get("/usage", handler.Typed(flowAIHandler.HandleFlowAIUsageGet))
	flowAIGroup.Post("/chat",
		handler.TypedWithBody(flowAIHandler.HandleFlowAIChat),
		// Repairs are sent right after a prompt, so a few prompts in a row
		// take many requests. The monthly limits cap the cost.
		handler.RateLimitByUser(30, time.Minute),
	)

	// Usage routes
	usageHandler := usage.NewUsageHandler(usageStore)

	usageGroup := appGroup.Group("/usage").AllowAPIToken()
	usageGroup.Get("/credits", handler.Typed(usageHandler.HandleUsageCreditsGet))
	usageGroup.Get("/by-day", handler.Typed(usageHandler.HandleUsageByDayList))
	usageGroup.Get("/by-type", handler.Typed(usageHandler.HandleUsageByTypeList))

	// Version routes are under the command, event listener and message routes.
	itemVersionHandler := itemversion.NewItemVersionHandler(itemVersionStore)

	// Command routes
	commandsHandler := commandhandler.NewCommandHandler(commandStore, commandManager)

	commandsGroup := appGroup.Group("/commands").AllowAPIToken()
	commandsGroup.Get("/", handler.Typed(commandsHandler.HandleCommandList))
	commandsGroup.Post("/", handler.TypedWithBody(commandsHandler.HandleCommandCreate))
	commandsGroup.Post("/import", handler.TypedWithBody(commandsHandler.HandleCommandsImport))
	commandsGroup.Put("/folder", handler.TypedWithBody(commandsHandler.HandleCommandsUpdateFolder))

	commandGroup := commandsGroup.Group("/{commandID}", accessManager.CommandAccess)
	commandGroup.Get("/", handler.Typed(commandsHandler.HandleCommandGet))
	commandGroup.Patch("/", handler.TypedWithBody(commandsHandler.HandleCommandUpdate))
	commandGroup.Delete("/", handler.Typed(commandsHandler.HandleCommandDelete))
	commandGroup.Put("/enabled", handler.TypedWithBody(commandsHandler.HandleCommandUpdateEnabled))
	commandGroup.Get("/versions", handler.Typed(itemVersionHandler.HandleCommandVersionList))
	commandGroup.Get("/versions/{versionID}", handler.Typed(itemVersionHandler.HandleCommandVersionGet))
	commandsGroup.Post("/deploy",
		handler.Typed(commandsHandler.HandleCommandsDeploy),
		handler.RateLimitByUser(2, time.Minute),
	)

	// Event listener routes
	eventListenerHandler := eventlistener.NewEventListenerHandler(eventListenerStore, webhookRunner)

	eventListenersGroup := appGroup.Group("/event-listeners").AllowAPIToken()
	eventListenersGroup.Get("/", handler.Typed(eventListenerHandler.HandleEventListenerList))
	eventListenersGroup.Post("/", handler.TypedWithBody(eventListenerHandler.HandleEventListenerCreate))
	eventListenersGroup.Post("/import", handler.TypedWithBody(eventListenerHandler.HandleEventListenersImport))
	eventListenersGroup.Put("/folder", handler.TypedWithBody(eventListenerHandler.HandleEventListenersUpdateFolder))

	eventListenerGroup := eventListenersGroup.Group("/{listenerID}", accessManager.EventListenerAccess)
	eventListenerGroup.Get("/", handler.Typed(eventListenerHandler.HandleEventListenerGet))
	eventListenerGroup.Patch("/", handler.TypedWithBody(eventListenerHandler.HandleEventListenerUpdate))
	eventListenerGroup.Delete("/", handler.Typed(eventListenerHandler.HandleEventListenerDelete))
	eventListenerGroup.Put("/enabled", handler.TypedWithBody(eventListenerHandler.HandleEventListenerUpdateEnabled))
	eventListenerGroup.Get("/versions", handler.Typed(itemVersionHandler.HandleEventListenerVersionList))
	eventListenerGroup.Get("/versions/{versionID}", handler.Typed(itemVersionHandler.HandleEventListenerVersionGet))
	// A new secret breaks the webhook URL wherever it's used.
	eventListenerGroup.DenyAPIToken().Post("/webhook-secret",
		handler.Typed(eventListenerHandler.HandleEventListenerWebhookSecretRegenerate),
		handler.RateLimitByUser(10, time.Minute),
	)

	// Public, and not in the apps group because the sender has no session.
	// Caddy routes the request to the cluster that runs the app by the app ID
	// that follows /webhooks/, like it does for routes of that group.
	v1Group.Post("/webhooks/{appID}/{listenerID}/{secret}", eventListenerHandler.HandleEventListenerWebhook)

	// Plugin instance routes
	pluginHandler := pluginhandler.NewPluginHandler(pluginRegistry, pluginInstanceStore)

	pluginsGroup := v1Group.Group("/plugins")
	pluginsGroup.Get("/", handler.Typed(pluginHandler.HandlePluginList))

	pluginInstancesGroup := appGroup.Group("/plugins")
	pluginInstancesGroup.Get("/", handler.Typed(pluginHandler.HandlePluginInstanceList))
	pluginInstancesGroup.Post("/", handler.TypedWithBody(pluginHandler.HandlePluginInstanceCreate))

	pluginInstanceGroup := pluginInstancesGroup.Group("/{pluginID}", accessManager.PluginInstanceAccess)
	pluginInstanceGroup.Get("/", handler.Typed(pluginHandler.HandlePluginInstanceGet))
	pluginInstanceGroup.Patch("/", handler.TypedWithBody(pluginHandler.HandlePluginInstanceUpdate))
	pluginInstanceGroup.Delete("/", handler.Typed(pluginHandler.HandlePluginInstanceDelete))
	pluginInstanceGroup.Put("/enabled", handler.TypedWithBody(pluginHandler.HandlePluginInstanceUpdateEnabled))

	// Variable routes
	variablesHandler := variable.NewVariableHandler(variableStore, variableValueStore)

	variablesGroup := appGroup.Group("/variables").AllowAPIToken()
	variablesGroup.Get("/", handler.Typed(variablesHandler.HandleVariableList))
	variablesGroup.Post("/", handler.TypedWithBody(variablesHandler.HandleVariableCreate))
	variablesGroup.Post("/import", handler.TypedWithBody(variablesHandler.HandleVariablesImport))

	variableGroup := variablesGroup.Group("/{variableID}", accessManager.VariableAccess)
	variableGroup.Get("/", handler.Typed(variablesHandler.HandleVariableGet))
	variableGroup.Patch("/", handler.TypedWithBody(variablesHandler.HandleVariableUpdate))
	variableGroup.Delete("/", handler.Typed(variablesHandler.HandleVariableDelete))

	// Stored values are data the bot collected, like balances. Tokens can't
	// change them here, so a client doesn't do it by mistake, but a flow
	// they edit can.
	// Apps on the Kite bot can change the values the templates stored.
	variableValuesGroup := variableGroup.Group("/values").AllowSharedApp()
	variableValuesGroup.Get("/", handler.Typed(variablesHandler.HandleVariableValueList))
	variableValuesGroup.DenyAPIToken().Put("/", handler.TypedWithBody(variablesHandler.HandleVariableValueSet))
	variableValuesGroup.DenyAPIToken().Delete("/", handler.Typed(variablesHandler.HandleVariableValueDelete))

	// Secret routes
	appSecretHandler := appsecret.NewAppSecretHandler(appSecretStore, tokenCrypt)

	secretsGroup := appGroup.Group("/secrets")
	secretsGroup.AllowAPIToken().Get("/", handler.Typed(appSecretHandler.HandleAppSecretList))
	secretsGroup.Post("/", handler.TypedWithBody(appSecretHandler.HandleAppSecretCreate))

	secretGroup := secretsGroup.Group("/{secretID}")
	secretGroup.Patch("/", handler.TypedWithBody(appSecretHandler.HandleAppSecretUpdate))
	secretGroup.Delete("/", handler.Typed(appSecretHandler.HandleAppSecretDelete))

	// Integration routes
	integrationHandler := integration.NewIntegrationHandler(appSecretStore, appIntegrationStore, tokenCrypt)

	integrationsGroup := appGroup.Group("/integrations")
	integrationsGroup.AllowAPIToken().Get("/", handler.Typed(integrationHandler.HandleAppIntegrationList))

	integrationGroup := integrationsGroup.Group("/{integrationID}")
	integrationGroup.Patch("/", handler.TypedWithBody(integrationHandler.HandleAppIntegrationUpdate))
	// Low as each one checks the credential at the service, which can block
	// Kite for every app after too many invalid ones, like ER:LC.
	integrationGroup.Put("/",
		handler.TypedWithBody(integrationHandler.HandleAppIntegrationConnect),
		handler.RateLimitByUser(5, time.Minute),
	)
	integrationGroup.Delete("/", handler.Typed(integrationHandler.HandleAppIntegrationRemove))

	// Message routes
	messageHandler := message.NewMessageHandler(
		messageStore,
		messageInstanceStore,
		assetStore,
		appStateManager,
	)

	messagesGroup := appGroup.Group("/messages").AllowAPIToken()
	messagesGroup.Get("/", handler.Typed(messageHandler.HandleMessageList))
	// Posting the messages of templates stays allowed for apps on the Kite bot.
	messagesGroup.Post("/", handler.TypedWithBody(messageHandler.HandleMessageCreate))
	messagesGroup.Post("/import", handler.TypedWithBody(messageHandler.HandleMessagesImport))
	messagesGroup.Put("/folder", handler.TypedWithBody(messageHandler.HandleMessagesUpdateFolder))

	messageGroup := messagesGroup.Group("/{messageID}", accessManager.MessageAccess)
	messageGroup.Get("/", handler.Typed(messageHandler.HandleMessageGet))
	messageGroup.Patch("/", handler.TypedWithBody(messageHandler.HandleMessageUpdate))
	// Apps on the Kite bot can change what the messages they wrote when adding
	// a template say, not their flows.
	messageGroup.AllowSharedApp().Put("/data", handler.TypedWithBody(messageHandler.HandleMessageDataUpdate))
	messageGroup.Delete("/", handler.Typed(messageHandler.HandleMessageDelete))
	messageGroup.Get("/versions", handler.Typed(itemVersionHandler.HandleMessageVersionList))
	messageGroup.Get("/versions/{versionID}", handler.Typed(itemVersionHandler.HandleMessageVersionGet))
	messageGroup.Get("/instances", handler.Typed(messageHandler.HandleMessageInstanceList))
	// These send, edit and delete messages in Discord, so a script can't spam
	// channels through the bot. Updating a message sent to many channels edits
	// each one, so editing and deleting allow more than sending. Tokens can
	// send messages, like adding a template does, but editing and deleting
	// them needs a login.
	messageGroup.AllowSharedApp().Post("/instances",
		handler.TypedWithBody(messageHandler.HandleMessageInstanceCreate),
		handler.RateLimitByUser(10, time.Minute),
	)
	messageGroup.DenyAPIToken().AllowSharedApp().Put("/instances/{instanceID}",
		handler.Typed(messageHandler.HandleMessageInstanceUpdate),
		handler.RateLimitByUser(30, time.Minute),
	)
	messageGroup.DenyAPIToken().AllowSharedApp().Delete("/instances/{instanceID}",
		handler.Typed(messageHandler.HandleMessageInstanceDelete),
		handler.RateLimitByUser(30, time.Minute),
	)

	// Bundle install routes
	bundleInstallHandler := bundleinstall.NewBundleInstallHandler(
		bundleInstallStore,
		bundleStore,
		commandStore,
		eventListenerStore,
		messageStore,
		variableStore,
		userStore,
		commandsHandler,
		eventListenerHandler,
		messageHandler,
		variablesHandler,
		s.config.UserLimits.MaxBundlesPerUser,
		notifier,
		appStateManager,
	)

	// Tokens can add templates and update them, but not remove them or change
	// their parameters, and not publish templates.
	bundleInstallsGroup := sharedAppGroup.Group("/bundle-installs")
	bundleInstallsGroup.AllowAPIToken().Get("/", handler.Typed(bundleInstallHandler.HandleBundleInstallList))
	bundleInstallsGroup.AllowAPIToken().Post("/", handler.TypedWithBody(bundleInstallHandler.HandleBundleInstallCreate))
	bundleInstallsGroup.AllowAPIToken().Post("/{installID}/update", handler.TypedWithBody(bundleInstallHandler.HandleBundleInstallUpdate))
	bundleInstallsGroup.Delete("/{installID}", handler.Typed(bundleInstallHandler.HandleBundleInstallDelete))
	bundleInstallsGroup.Patch("/{installID}/parameters", handler.TypedWithBody(bundleInstallHandler.HandleBundleInstallParametersUpdate))

	appGroup.Post("/bundle-exports", handler.TypedWithBody(bundleInstallHandler.HandleBundleExport))
	appGroup.Post("/bundle-imports", handler.TypedWithBody(bundleInstallHandler.HandleBundleImport))

	// Bundles are the user's, but made from the items of an app.
	appBundlesGroup := appGroup.Group("/bundles", handler.RateLimitByUser(10, time.Minute))
	appBundlesGroup.Post("/", handler.TypedWithBody(bundleInstallHandler.HandleBundleCreate))
	appBundlesGroup.Post("/{bundleID}/versions", handler.TypedWithBody(bundleInstallHandler.HandleBundleVersionCreate))
	appBundlesGroup.Post("/{bundleID}/restore", handler.TypedWithBody(bundleInstallHandler.HandleBundleRestore))

	usersGroup.AllowAPIToken().Get("/@me/bundles", handler.Typed(bundleInstallHandler.HandleUserBundleList))
	usersGroup.Get("/@me/starred-bundles", handler.Typed(bundleHandler.HandleStarredBundleList))
	userBundlesGroup := v1Group.Group("/bundles", sessionManager.RequireSession)
	userBundlesGroup.Delete("/{bundleID}", handler.Typed(bundleInstallHandler.HandleBundleDelete))
	userBundlesGroup.Patch("/{bundleID}", handler.TypedWithBody(bundleInstallHandler.HandleBundleUpdate), handler.RateLimitByUser(10, time.Minute))
	userBundlesGroup.Delete("/{bundleID}/listing", handler.Typed(bundleInstallHandler.HandleBundleListingDelete))
	// Each submission is reviewed, so a few a day are plenty.
	userBundlesGroup.Group("/{bundleID}/listing", handler.RateLimitByUser(5, 24*time.Hour)).
		Post("/", handler.TypedWithBody(bundleInstallHandler.HandleBundleListingSubmit))
	bundleStarGroup := userBundlesGroup.Group("/{bundleID}/star", handler.RateLimitByUser(60, time.Minute))
	bundleStarGroup.Put("/", handler.Typed(bundleHandler.HandleBundleStar))
	bundleStarGroup.Delete("/", handler.Typed(bundleHandler.HandleBundleUnstar))
	userBundlesGroup.Group("/{bundleID}/reports", handler.RateLimitByUser(10, 24*time.Hour)).
		Post("/", handler.TypedWithBody(bundleHandler.HandleBundleReportCreate))

	// Admin routes
	bundleReviewHandler := bundlereview.NewBundleReviewHandler(bundleStore, userStore, notifier)
	adminGroup := v1Group.Group("/admin", sessionManager.RequireSession, handler.RequireUserIn(s.config.AdminUserIDs))
	adminGroup.Get("/bundle-reviews", handler.Typed(bundleReviewHandler.HandlePendingBundleReviewList))
	adminGroup.Get("/bundle-reviews/auto-rejected", handler.Typed(bundleReviewHandler.HandleAutoRejectedBundleReviewList))
	adminGroup.Get("/bundle-reviews/{reviewID}", handler.Typed(bundleReviewHandler.HandlePendingBundleReviewGet))
	adminGroup.Post("/bundle-reviews/{reviewID}/prescreen", handler.Typed(bundleReviewHandler.HandleBundleReviewPrescreenRun))
	adminGroup.Post("/bundle-reviews/{reviewID}/reopen", handler.Typed(bundleReviewHandler.HandleBundleReviewReopen))
	adminGroup.Post("/bundle-reviews/{reviewID}/decision", handler.TypedWithBody(bundleReviewHandler.HandleBundleReviewDecide))
	adminGroup.Get("/bundle-reports", handler.Typed(bundleReviewHandler.HandleOpenBundleReportList))
	adminGroup.Post("/bundle-reports/{reportID}/dismissal", handler.Typed(bundleReviewHandler.HandleBundleReportDismiss))
	adminGroup.Post("/bundles/{bundleID}/removal", handler.TypedWithBody(bundleReviewHandler.HandleBundleRemove))
	adminGroup.Post("/bundles/{bundleID}/staff-pick", handler.Typed(bundleReviewHandler.HandleBundleStaffPick))
	adminGroup.Delete("/bundles/{bundleID}/staff-pick", handler.Typed(bundleReviewHandler.HandleBundleStaffPickDelete))

	userBanHandler := userban.NewUserBanHandler(userStore, notifier)
	adminGroup.Get("/user-bans", handler.Typed(userBanHandler.HandleUserBanList))
	adminGroup.Post("/user-bans", handler.TypedWithBody(userBanHandler.HandleUserBanCreate))
	adminGroup.Delete("/user-bans/{userID}/{feature}", handler.Typed(userBanHandler.HandleUserBanDelete))

	userBadgeHandler := userbadge.NewUserBadgeHandler(userStore)
	adminGroup.Get("/user-badges", handler.Typed(userBadgeHandler.HandleUserBadgeGrantList))
	adminGroup.Post("/user-badges", handler.TypedWithBody(userBadgeHandler.HandleUserBadgeGrantCreate))
	adminGroup.Delete("/user-badges/{userID}/{kind}", handler.Typed(userBadgeHandler.HandleUserBadgeGrantDelete))

	// Asset routes
	assetHandler := asset.NewAssetHandler(assetStore, asset.AssetHandlerConfig{
		APIPublicBaseURL:      s.config.APIPublicBaseURL,
		MaxAssetSize:          int64(s.config.UserLimits.MaxAssetSize),
		MaxAssetStoragePerApp: int64(s.config.UserLimits.MaxAssetStoragePerApp),
	})

	assetsGroup := appGroup.Group("/assets")
	// For the images of messages written when adding a template.
	assetsGroup.AllowSharedApp().Post("/", handler.Typed(assetHandler.HandleAssetCreate))
	assetsGroup.Post("/sounds", handler.Typed(assetHandler.HandleSoundCreate))
	assetsGroup.Get("/{assetID}", handler.Typed(assetHandler.HandleAssetGet))
	assetsGroup.Delete("/{assetID}", handler.Typed(assetHandler.HandleAssetDelete))
	v1Group.Get(
		"/assets/{assetID}",
		assetHandler.HandleAssetDownload,
		sessionManager.OptionalSession,
	)

	// Storage routes
	storageHandler := storagehandler.NewStorageHandler(
		storagehandler.Config{
			APIPublicBaseURL:      s.config.APIPublicBaseURL,
			MaxAssetSize:          int64(s.config.UserLimits.MaxAssetSize),
			MaxAssetStoragePerApp: int64(s.config.UserLimits.MaxAssetStoragePerApp),
		},
		assetStore,
		commandStore,
		eventListenerStore,
		messageStore,
		variableStore,
		storageStatsStore,
	)

	storageGroup := appGroup.Group("/storage")
	storageGroup.AllowAPIToken().Get("/", handler.Typed(storageHandler.HandleStorageGet))
	storageGroup.Post("/cleanup-unused-assets", handler.Typed(storageHandler.HandleStorageCleanupUnusedAssets))

	// Setup checklist of new apps
	setupHandler := appsetup.NewAppSetupHandler(appStateManager, appStore, usageStore)
	appGroup.Get("/setup", handler.Typed(setupHandler.HandleAppSetupGet))

	// State routes
	stateHandler := appstate.NewAppStateHandler(appStateManager, appStore)

	stateGroup := appGroup.Group("/state")
	stateGroup.AllowAPIToken().Get("/", handler.Typed(stateHandler.HandleStateStatusGet))
	stateGroup.AllowAPIToken().Get("/user", handler.Typed(stateHandler.HandleStateUserGet))
	stateGroup.Patch("/user",
		handler.TypedWithBody(stateHandler.HandleStateUserUpdate),
		handler.RateLimitByUser(10, time.Minute),
	)
	stateGroup.AllowAPIToken().Get("/guilds", handler.Typed(stateHandler.HandleStateGuildList))
	stateGroup.AllowAPIToken().Get("/emojis", handler.Typed(stateHandler.HandleStateEmojiList))
	stateGroup.Delete("/guilds/{guildID}",
		handler.Typed(stateHandler.HandleStateGuildLeave),
		handler.RateLimitByUser(5, time.Minute),
	)
	stateGroup.Get("/guilds/{guildID}/profile",
		handler.Typed(stateHandler.HandleStateGuildProfileGet),
		handler.RateLimitByUser(30, time.Minute),
	)
	stateGroup.AllowSharedApp().Patch("/guilds/{guildID}/profile",
		handler.TypedWithBody(stateHandler.HandleStateGuildProfileUpdate),
		handler.RateLimitByUser(10, time.Minute),
	)
	stateGroup.AllowAPIToken().Get("/guilds/{guildID}/channels", handler.Typed(stateHandler.HandleStateGuildChannelList))
	stateGroup.AllowAPIToken().Get("/guilds/{guildID}/roles", handler.Typed(stateHandler.HandleStateGuildRoleList))

	// Test runs change nothing, so API tokens only need read scopes, which
	// the handler checks. Each test can run a flow several times.
	flowTestHandler := flowtest.NewFlowTestHandler(flowTestRunner, userStore)
	flowTestRateLimit := handler.RateLimitByUser(30, time.Minute)

	commandGroup.AllowAPITokenWithoutScope().Post("/test", handler.TypedWithBody(flowTestHandler.HandleCommandTest), flowTestRateLimit)
	eventListenerGroup.AllowAPITokenWithoutScope().Post("/test", handler.TypedWithBody(flowTestHandler.HandleEventListenerTest), flowTestRateLimit)
	messageGroup.AllowAPITokenWithoutScope().Post("/test", handler.TypedWithBody(flowTestHandler.HandleMessageTest), flowTestRateLimit)

	// Sends a request with the app's secrets, so it's only for the editor.
	appGroup.Post("/test-http-request",
		handler.TypedWithBody(flowTestHandler.HandleHTTPRequestTest),
		handler.RateLimitByUser(10, time.Minute),
	)

	// Discord API routes. The handler checks the discord scope, as the access
	// a request needs depends on the endpoint it calls. Limited more than the
	// other routes of apps, which share 60 requests a minute.
	discordAPIHandler := discordapi.NewDiscordAPIHandler(appStateManager, logStore)

	appGroup.AllowAPITokenWithoutScope().Post("/discord-api",
		handler.TypedWithBody(discordAPIHandler.HandleDiscordAPIRequest),
		handler.RateLimitByUser(30, time.Minute),
	)
}
