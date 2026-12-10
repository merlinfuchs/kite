package api

import (
	"context"
	"github.com/kitecloud/kite/kite-service/internal/core/sharedbot"
	"log/slog"
	"net/http"
	"time"

	"github.com/PaddleHQ/paddle-go-sdk/v6"
	eventlistener "github.com/kitecloud/kite/kite-service/internal/api/handler/event_listener"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/flowtest"
	"github.com/kitecloud/kite/kite-service/internal/api/handler/oauth"
	"github.com/kitecloud/kite/kite-service/internal/config"
	corebilling "github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/core/command"
	"github.com/kitecloud/kite/kite-service/internal/core/flowai"
	"github.com/kitecloud/kite/kite-service/internal/core/notify"
	"github.com/kitecloud/kite/kite-service/internal/core/plan"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/rs/cors"
)

type APIServerConfig struct {
	ClusterCount        int
	ClusterIndex        int
	SecureCookies       bool
	StrictCookies       bool
	AppPublicBaseURL    string
	APIPublicBaseURL    string
	DiscordClientID     string
	DiscordClientSecret string
	// DiscordBotToken is the bot of the Kite server, which looks up users for
	// the user lookup tool.
	DiscordBotToken     string
	UserLimits          config.UserLimitsConfig
	Billing             BillingConfig
	AssistantMaxRepairs int
	// AdminUserIDs are the users who can review bundles for the marketplace.
	AdminUserIDs []string
	// HTTPClient is for requests to URLs anyone can give, like the metadata
	// documents of OAuth clients, so it should use the egress proxy.
	HTTPClient *http.Client
	// SharedBot is the Kite bot, nil without one. SharedBotClientSecret is the
	// OAuth2 secret of its application.
	SharedBot             *sharedbot.Bot
	SharedBotClientSecret string
}

type BillingConfig struct {
	LemonSqueezyAPIKey        string
	LemonSqueezySigningSecret string
	LemonSqueezyStoreID       string
	TestMode                  bool
	Paddle                    config.BillingPaddleConfig
	// PaddleClient is nil without a Paddle API key.
	PaddleClient     *paddle.SDK
	CheckoutProvider string
	// MoveLinks signs the links that move subscriptions to Paddle.
	MoveLinks *corebilling.MoveLinkSigner
	Plans     []config.BillingPlanConfig
	Sale      config.BillingSaleConfig
}

type APIServer struct {
	config APIServerConfig
	mux    *http.ServeMux
	server *http.Server
}

func NewAPIServer(
	config APIServerConfig,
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
) *APIServer {
	s := &APIServer{
		config: config,
		mux:    http.NewServeMux(),
	}
	s.RegisterRoutes(
		userStore,
		sessionStore,
		shareCodeStore,
		appStore,
		logStore,
		usageStore,
		commandStore,
		variableStore,
		variableValueStore,
		messageStore,
		messageInstanceStore,
		eventListenerStore,
		pluginInstanceStore,
		subscriptionStore,
		entitlementStore,
		assetStore,
		appStateManager,
		webhookRunner,
		flowTestRunner,
		planManager,
		pluginRegistry,
		tokenCrypt,
		commandManager,
		assistantPromptStore,
		flowAssistant,
		appSecretStore,
		appIntegrationStore,
		statsStore,
		bundleInstallStore,
		bundleStore,
		itemVersionStore,
		apiTokenStore,
		oauthCodeStore,
		storageStatsStore,
		notifier,
	)
	return s
}

func (s *APIServer) Serve(ctx context.Context, address string) error {
	appHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{s.config.AppPublicBaseURL},
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
	}).Handler(s.mux)
	// OAuth clients can run in a browser on any site, like the MCP Inspector.
	// These routes don't use cookies.
	publicHandler := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "MCP-Protocol-Version"},
	}).Handler(s.mux)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == oauth.MetadataPath || r.URL.Path == oauth.TokenPath {
			publicHandler.ServeHTTP(w, r)
			return
		}
		appHandler.ServeHTTP(w, r)
	})

	// Without these a connection that sends headers slowly, or never finishes
	// its body, occupies a goroutine indefinitely. Nothing served here streams
	// or long-polls, so every request is expected to complete promptly; the
	// values are set well above the slowest real one (an asset upload or
	// download, and command deploys that wait on the Discord API).
	s.server = &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	slog.With("address", address).Info("Starting API server")
	if err := s.server.ListenAndServe(); err != nil {
		return err
	}

	return nil
}

func (s *APIServer) Shutdown(ctx context.Context) error {
	if err := s.server.Shutdown(ctx); err != nil {
		return err
	}

	return nil
}
