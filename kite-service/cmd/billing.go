package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/config"
	"github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/core/notify"
	"github.com/kitecloud/kite/kite-service/internal/core/plan"
	"github.com/kitecloud/kite/kite-service/internal/db/postgres"
	"github.com/kitecloud/kite/kite-service/internal/logging"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"github.com/urfave/cli/v2"
)

var billingCMD = cli.Command{
	Name:  "billing",
	Usage: "Billing commands",
	Subcommands: []*cli.Command{
		{
			Name: "reconcile",
			Usage: "Bring stored subscriptions back in line with LemonSqueezy and Paddle. " +
				"LemonSqueezy cannot replay webhooks, so this is how missed changes are recovered.",
			Action: billingReconcileCMD,
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:  "dry_run",
					Usage: "Report what would change without writing anything.",
				},
				&cli.DurationFlag{
					Name:  "delay",
					Usage: "Wait this long between API calls to stay inside the rate limits.",
					Value: billing.ReconcileDelay,
				},
			},
		},
		{
			Name: "move-dms",
			Usage: "DM everyone who pays through Lemon Squeezy a link that moves their subscription to Paddle " +
				"without logging in, from the bot of the app it's for. Running it again sends them again.",
			Action: billingMoveDMsCMD,
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:  "dry_run",
					Usage: "List who would get a DM, and their links, without sending anything.",
				},
				&cli.StringSliceFlag{
					Name:  "subscription",
					Usage: "Only DM about these subscriptions, by their Kite ID. Can be repeated.",
				},
				&cli.BoolFlag{
					Name:  "reminder",
					Usage: "Send the reminder for those who got a DM before and haven't moved yet.",
				},
				&cli.DurationFlag{
					Name:  "delay",
					Usage: "Wait this long between DMs.",
					Value: time.Second,
				},
			},
		},
	},
}

func billingReconcileCMD(c *cli.Context) error {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	logging.SetupLogger(cfg.Logging)

	pg, err := postgres.New(postgres.BuildConnectionDSN(cfg.Database.Postgres), 1)
	if err != nil {
		return fmt.Errorf("failed to create postgres client: %w", err)
	}

	planManager := plan.NewPlanManager(pg, pg, pg, pg, plan.PlansFromConfig(cfg.Billing.Plans), plan.PlanManagerConfig{
		CreditAddon: plan.CreditAddonFromConfig(cfg.Billing.CreditAddon),
	})

	paddleClient, err := billing.NewPaddleClient(cfg.Billing.Paddle)
	if err != nil {
		return fmt.Errorf("failed to create paddle client: %w", err)
	}

	subscriptionManager := billing.NewSubscriptionManager(pg, pg, planManager, billing.NewReconcileLemonSqueezyClient(
		cfg.Billing.LemonSqueezyAPIKey,
		cfg.Billing.LemonSqueezySigningSecret,
	), paddleClient)

	dryRun := c.Bool("dry_run")
	if dryRun {
		slog.Info("Running in dry run mode, nothing will be written")
	}

	_, err = subscriptionManager.Reconcile(context.Background(), dryRun, c.Duration("delay"))
	if err != nil {
		return fmt.Errorf("failed to reconcile subscriptions: %w", err)
	}

	return nil
}

func billingMoveDMsCMD(c *cli.Context) error {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	logging.SetupLogger(cfg.Logging)

	if cfg.Billing.CheckoutProvider != string(model.SubscriptionSourcePaddle) {
		return fmt.Errorf("checkouts don't go to Paddle, so subscriptions can't move")
	}

	pg, err := postgres.New(postgres.BuildConnectionDSN(cfg.Database.Postgres), 1)
	if err != nil {
		return fmt.Errorf("failed to create postgres client: %w", err)
	}

	tokenCrypt, err := util.NewSymmetricCrypt(cfg.Encryption.TokenEncryptionKey)
	if err != nil {
		return fmt.Errorf("failed to create token crypt: %w", err)
	}
	signer := billing.NewMoveLinkSigner(cfg.Encryption.TokenEncryptionKey)
	planManager := plan.NewPlanManager(pg, pg, pg, pg, plan.PlansFromConfig(cfg.Billing.Plans), plan.PlanManagerConfig{
		CreditAddon: plan.CreditAddonFromConfig(cfg.Billing.CreditAddon),
	})

	ctx := context.Background()
	now := time.Now()
	only := c.StringSlice("subscription")
	dryRun := c.Bool("dry_run")

	subscriptions, err := pg.AllSubscriptions(ctx)
	if err != nil {
		return fmt.Errorf("failed to get subscriptions: %w", err)
	}

	kiteBot := notify.NewNotifier(cfg.Discord.BotToken, "", cfg.App.PublicBaseURL)

	var sent, wouldSend, failed, skipped int
	for _, sub := range subscriptions {
		if sub.Source != model.SubscriptionSourceLemonSqueezy || (len(only) > 0 && !slices.Contains(only, sub.ID)) {
			continue
		}
		log := slog.With(slog.String("subscription_id", sub.ID), slog.String("user_id", sub.UserID))

		target := billing.Movable(planManager.PlanBySubscription(sub), sub, now)
		if target != nil && target.Overdue {
			// The DM says the next payment stays on its date, which passed.
			log.Warn("Skipping overdue subscription", slog.String("status", sub.Status))
			skipped++
			continue
		}
		if target == nil {
			// Cancelled ones don't move, and aren't worth a warning.
			if sub.Status == model.SubscriptionStatusActive {
				log.Warn("Skipping subscription that can't move", slog.Any("paid_until", sub.PaidUntil()))
				skipped++
			}
			continue
		}

		app, payer, err := moveNoticeRecipient(ctx, pg, sub)
		if err != nil {
			log.Error("Failed to get app or payer of subscription", slog.String("error", err.Error()))
			failed++
			continue
		}
		if app == nil {
			log.Warn("Skipping subscription without an app")
			skipped++
			continue
		}

		token := signer.Sign(billing.MoveLink{SubscriptionID: sub.ID, AppID: app.ID, ExpiresAt: now.Add(billing.MoveLinkTTL)})
		notice := notify.SubscriptionMoveNotice{
			App:           app,
			Payer:         payer,
			Target:        target,
			NextPaymentAt: sub.PaidUntil().Time,
			URL:           fmt.Sprintf("%s/billing/move?token=%s", cfg.App.PublicBaseURL, token),
			Reminder:      c.Bool("reminder"),
		}
		log = log.With(slog.String("app_id", app.ID), slog.String("discord_user", payer.DiscordUsername))

		if dryRun {
			log.Info("Would send DM", slog.String("url", notice.URL))
			wouldSend++
			continue
		}

		if err := notify.SendSubscriptionMove(ctx, tokenCrypt, kiteBot, notice); err != nil {
			log.Error("Failed to send DM", slog.String("error", err.Error()))
			failed++
		} else {
			sent++
		}
		time.Sleep(c.Duration("delay"))
	}

	slog.Info("Done", slog.Int("would_send", wouldSend), slog.Int("sent", sent), slog.Int("failed", failed), slog.Int("skipped", skipped))
	return nil
}

// moveNoticeRecipient is the app the subscription is for, nil if it's for
// none, and the user who pays for it.
func moveNoticeRecipient(ctx context.Context, pg *postgres.Client, sub *model.Subscription) (*model.App, *model.User, error) {
	appIDs, err := pg.SubscriptionAppIDs(ctx, sub.ID)
	if err != nil || len(appIDs) == 0 {
		return nil, nil, err
	}
	app, err := pg.App(ctx, appIDs[0])
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get app %s: %w", appIDs[0], err)
	}
	payer, err := pg.User(ctx, sub.UserID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get user %s: %w", sub.UserID, err)
	}
	return app, payer, nil
}
