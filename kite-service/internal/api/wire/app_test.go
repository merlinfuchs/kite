package wire

import (
	"testing"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/stretchr/testify/assert"
	"gopkg.in/guregu/null.v4"
)

func TestAppAvatarURL(t *testing.T) {
	const botID = "1234567890123456789"

	tests := []struct {
		name string
		app  *model.App
		want string
	}{
		{
			name: "stored avatar",
			app:  &model.App{BotType: model.AppBotTypeOwn, DiscordID: botID, DiscordAvatar: null.StringFrom("abc")},
			want: "https://cdn.discordapp.com/avatars/" + botID + "/abc.png",
		},
		{
			name: "animated avatar",
			app:  &model.App{BotType: model.AppBotTypeOwn, DiscordID: botID, DiscordAvatar: null.StringFrom("a_abc")},
			want: "https://cdn.discordapp.com/avatars/" + botID + "/a_abc.gif",
		},
		{
			// (1234567890123456789 >> 22) % 6 is 1.
			name: "no avatar is the default of the user ID",
			app:  &model.App{BotType: model.AppBotTypeOwn, DiscordID: botID},
			want: "https://cdn.discordapp.com/embed/avatars/1.png",
		},
		{
			name: "other default",
			app:  &model.App{BotType: model.AppBotTypeOwn, DiscordID: "1234567890127651093"},
			want: "https://cdn.discordapp.com/embed/avatars/2.png",
		},
		{
			name: "shared app",
			app:  &model.App{BotType: model.AppBotTypeShared},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, appAvatarURL(tt.app))
		})
	}
}
