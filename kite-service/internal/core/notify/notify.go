package notify

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/util"
)

const sendTimeout = 10 * time.Second

// Notifier sends Kite's own messages with the bot of the Kite server: direct
// messages to users, and posts for the admins in the review channel. It does
// nothing without a bot token, and a nil Notifier does nothing either.
type Notifier struct {
	client          *api.Client
	reviewChannelID discord.ChannelID
	// appBaseURL is where the app runs, for links in the messages.
	appBaseURL string
}

func NewNotifier(botToken string, reviewChannelID string, appBaseURL string) *Notifier {
	if botToken == "" {
		return nil
	}
	n := &Notifier{client: api.NewClient("Bot " + botToken), appBaseURL: appBaseURL}
	if reviewChannelID != "" {
		id, err := discord.ParseSnowflake(reviewChannelID)
		if err != nil {
			slog.Error("Invalid review channel ID, not posting reviews", slog.String("review_channel_id", reviewChannelID))
		}
		n.reviewChannelID = discord.ChannelID(id)
	}
	return n
}

// DM sends the content to the user with the Discord ID in the background.
// Discord only delivers it if the user shares a server with the bot and
// allows direct messages from it.
func (n *Notifier) DM(discordUserID string, content string) {
	if n == nil {
		return
	}
	id, err := discord.ParseSnowflake(discordUserID)
	if err != nil {
		return
	}
	go n.send("dm", func(c *api.Client) error {
		return dm(c, discord.UserID(id), api.SendMessageData{Content: content})
	})
}

// dmNow is DM with any message, and waits for it.
func (n *Notifier) dmNow(ctx context.Context, userID discord.UserID, data api.SendMessageData) error {
	if n == nil {
		return fmt.Errorf("no Kite bot to send it with")
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return dm(n.client.WithContext(ctx), userID, data)
}

func dm(c *api.Client, userID discord.UserID, data api.SendMessageData) error {
	ch, err := c.CreatePrivateChannel(userID)
	if err != nil {
		return err
	}
	return sendMessage(c, ch.ID, data)
}

// dmFromAppBot sends the message to the user with the app's own bot. If that
// fails, because the user shares no server with the bot or doesn't allow its
// DMs, or the app runs on the Kite bot, Kite's bot sends it. It returns
// whether Kite's bot did. Each bot gets its own timeout, so pass a ctx
// without one.
func dmFromAppBot(
	ctx context.Context,
	tokenCrypt *util.SymmetricCrypt,
	fallback *Notifier,
	app *model.App,
	userID discord.UserID,
	data api.SendMessageData,
) (byKiteBot bool, err error) {
	if !app.IsShared() {
		token, err := tokenCrypt.DecryptString(app.DiscordToken)
		if err == nil {
			ctx, cancel := context.WithTimeout(ctx, sendTimeout)
			err = dm(api.NewClient("Bot "+token).WithContext(ctx), userID, data)
			cancel()
		}
		if err == nil {
			return false, nil
		}

		slog.Info(
			"Failed to DM user with the app's bot, using Kite's bot",
			slog.String("app_id", app.ID),
			slog.String("error", err.Error()),
		)
	}
	return true, fallback.dmNow(ctx, userID, data)
}

// Review posts the content in the review channel in the background, if
// there is one.
func (n *Notifier) Review(content string) {
	if n == nil || !n.reviewChannelID.IsValid() {
		return
	}
	go n.send("review", func(c *api.Client) error {
		return sendMessage(c, n.reviewChannelID, api.SendMessageData{Content: content})
	})
}

func (n *Notifier) send(kind string, f func(c *api.Client) error) {
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	if err := f(n.client.WithContext(ctx)); err != nil {
		slog.Warn("Failed to send notification", slog.String("kind", kind), slog.String("error", err.Error()))
	}
}

// sendMessage sends the message without pinging anyone, since it has names
// users chose.
func sendMessage(c *api.Client, channelID discord.ChannelID, data api.SendMessageData) error {
	data.AllowedMentions = &api.AllowedMentions{Parse: []api.AllowedMentionType{}}
	_, err := c.SendMessageComplex(channelID, data)
	return err
}
