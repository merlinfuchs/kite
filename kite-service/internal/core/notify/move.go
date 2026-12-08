package notify

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/internal/core/billing"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/util"
)

// SubscriptionMoveNotice asks whoever pays for an app's plan through Lemon
// Squeezy to move it to Paddle, before Lemon Squeezy shuts down. It's about
// their own subscription, so it's sent even with credit notices off.
type SubscriptionMoveNotice struct {
	App *model.App
	// Payer pays for the plan, who isn't always the app's owner.
	Payer         *model.User
	Target        *billing.MoveTarget
	NextPaymentAt time.Time
	// URL opens the checkout of the move, see billing.MoveLink.
	URL string
	// Reminder is for those who got the notice before and haven't moved yet.
	Reminder bool
}

func (n SubscriptionMoveNotice) message() api.SendMessageData {
	headline := fmt.Sprintf("**Please move the Kite %s subscription for %s by December 31.**", n.Target.Plan.Title, escape(n.App.Name))
	shutdown := "Lemon Squeezy, which bills you now, shuts down on March 31, 2027. The button moves your subscription to Paddle, and we cancel the Lemon Squeezy one for you."
	if n.Reminder {
		headline = fmt.Sprintf("**Reminder: your Kite %s subscription for %s still needs to move by December 31.**", n.Target.Plan.Title, escape(n.App.Name))
		shutdown = "Lemon Squeezy, which bills you now, shuts down on March 31, 2027. It can't renew your plan after that. The button moves your subscription to Paddle, and we cancel the Lemon Squeezy one for you."
	}

	return api.SendMessageData{
		Content: fmt.Sprintf(
			"%s\n"+
				"Moving costs nothing, and you keep your plan. Your next payment of $%.2f a %s stays on %s.\n"+
				"-# %s\n"+
				"-# You get this because you pay for this bot's plan on Kite. The button opens %s, no login needed.",
			headline, n.Target.Amount(), n.Target.Interval(), n.NextPaymentAt.Format("January 2, 2006"), shutdown, n.host(),
		),
		Components: discord.Components(&discord.ActionRowComponent{
			&discord.ButtonComponent{
				Label: "Move to Paddle",
				Style: discord.LinkButtonStyle(discord.URL(n.URL)),
			},
		}),
	}
}

// host is the website of the link, like kite.onl.
func (n SubscriptionMoveNotice) host() string {
	u, err := url.Parse(n.URL)
	if err != nil {
		return "our website"
	}
	return u.Host
}

// SendSubscriptionMove sends the notice with the app's own bot, or Kite's bot
// if that fails. It waits for Discord, so the caller knows who didn't get it.
func SendSubscriptionMove(
	ctx context.Context,
	tokenCrypt *util.SymmetricCrypt,
	kiteBot *Notifier,
	notice SubscriptionMoveNotice,
) error {
	payerID, err := discord.ParseSnowflake(notice.Payer.DiscordID)
	if err != nil {
		return fmt.Errorf("invalid Discord ID of payer: %w", err)
	}

	byKiteBot, err := dmFromAppBot(ctx, tokenCrypt, kiteBot, notice.App, discord.UserID(payerID), notice.message())
	if err == nil {
		slog.Info("Sent subscription move notice", slog.String("app_id", notice.App.ID), slog.Bool("by_kite_bot", byKiteBot))
	}
	return err
}
