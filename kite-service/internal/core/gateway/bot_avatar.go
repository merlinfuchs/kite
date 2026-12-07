package gateway

import (
	"context"
	"log/slog"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"gopkg.in/guregu/null.v4"
)

const avatarWriteTimeout = 10 * time.Second

// avatarWrites limits how many avatars are written at once. When Discord drops
// every gateway, they all READY in the same minute, and right after the column
// was added every app with an avatar writes it once.
var avatarWrites = make(chan struct{}, 2)

// storeAvatar stores the avatar of the app's bot when it changed, so the
// dashboard knows it while the bot isn't running. It's compared with the app
// the gateway has, so a READY with the same avatar doesn't write.
func (g *Gateway) storeAvatar(user discord.User) {
	app := g.currentApp()
	if app.IsShared() || user.ID.String() != app.DiscordID {
		return
	}

	avatar := null.NewString(string(user.Avatar), user.Avatar != "")
	if app.DiscordAvatar == avatar {
		return
	}

	go func() {
		avatarWrites <- struct{}{}
		defer func() { <-avatarWrites }()

		ctx, cancel := context.WithTimeout(context.Background(), avatarWriteTimeout)
		defer cancel()

		if _, err := g.appStore.UpdateAppDiscordAvatar(ctx, g.appID, avatar); err != nil {
			slog.Error(
				"Failed to store bot avatar",
				slog.String("app_id", g.appID),
				slog.String("error", err.Error()),
			)
			return
		}

		// The write doesn't touch updated_at, so Update doesn't bring it.
		g.mu.Lock()
		if g.app.DiscordAvatar != avatar {
			updated := *g.app
			updated.DiscordAvatar = avatar
			g.app = &updated
		}
		g.mu.Unlock()
	}()
}
