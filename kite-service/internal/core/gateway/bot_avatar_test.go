package gateway

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

type fakeAvatarAppStore struct {
	store.AppStore
	mu     sync.Mutex
	writes []null.String
}

func (s *fakeAvatarAppStore) UpdateAppDiscordAvatar(ctx context.Context, appID string, avatar null.String) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes = append(s.writes, avatar)
	return true, nil
}

func (s *fakeAvatarAppStore) written() []null.String {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]null.String(nil), s.writes...)
}

const avatarBotID = discord.UserID(1234567890123456789)

func newAvatarGateway(app *model.App) (*Gateway, *fakeAvatarAppStore) {
	apps := &fakeAvatarAppStore{}
	return &Gateway{appID: app.ID, app: app, appStore: apps}, apps
}

// The avatar is written when it differs from the app's, and the app then has
// it, so the next READY with the same avatar doesn't write again.
func TestStoreAvatarWritesOnlyChanges(t *testing.T) {
	g, apps := newAvatarGateway(&model.App{
		ID:            "app",
		BotType:       model.AppBotTypeOwn,
		DiscordID:     avatarBotID.String(),
		DiscordAvatar: null.StringFrom("old"),
	})

	g.storeAvatar(discord.User{ID: avatarBotID, Avatar: "old"})
	g.storeAvatar(discord.User{ID: avatarBotID, Avatar: "new"})
	require.Eventually(t, func() bool {
		return g.currentApp().DiscordAvatar == null.StringFrom("new")
	}, time.Second, 5*time.Millisecond)

	g.storeAvatar(discord.User{ID: avatarBotID, Avatar: "new"})
	// A removed avatar is stored as null.
	g.storeAvatar(discord.User{ID: avatarBotID})
	require.Eventually(t, func() bool {
		return !g.currentApp().DiscordAvatar.Valid
	}, time.Second, 5*time.Millisecond)

	assert.Equal(t, []null.String{null.StringFrom("new"), {}}, apps.written())
}

func TestStoreAvatarSkipsOtherUsersAndSharedApps(t *testing.T) {
	g, apps := newAvatarGateway(&model.App{
		ID:        "app",
		BotType:   model.AppBotTypeOwn,
		DiscordID: avatarBotID.String(),
	})
	g.storeAvatar(discord.User{ID: avatarBotID + 1, Avatar: "other"})

	shared, sharedApps := newAvatarGateway(&model.App{
		ID:      "shared",
		BotType: model.AppBotTypeShared,
	})
	shared.storeAvatar(discord.User{ID: avatarBotID, Avatar: "kite"})

	time.Sleep(20 * time.Millisecond)
	assert.Empty(t, apps.written())
	assert.Empty(t, sharedApps.written())
}
