package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

// Whoever switches a shared app becomes its owner, without the collaborators
// and invites it had. The old owner stays as an admin while they pay for it.
func TestSwitchSharedAppToOwn(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	_, err := c.DB.Exec(ctx, `
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at) VALUES
('switch_owner', 'owner@example.com', 'Owner', 'switch_owner', 'owner', now(), now()),
('switch_collab', 'collab@example.com', 'Collab', 'switch_collab', 'collab', now(), now()),
('switch_user', 'user@example.com', 'User', 'switch_user', 'user', now(), now())
ON CONFLICT DO NOTHING;
DELETE FROM apps WHERE id = 'switch_app';
INSERT INTO apps (id, name, owner_user_id, creator_user_id, bot_type, discord_guild_id, created_at, updated_at)
VALUES ('switch_app', 'Server', 'switch_owner', 'switch_owner', 'shared', 'switch_guild', now(), now());
INSERT INTO collaborators (user_id, app_id, role, created_at, updated_at)
VALUES ('switch_collab', 'switch_app', 'admin', now(), now());
INSERT INTO collaborator_invites (app_id, discord_username, role, created_at, expires_at)
VALUES ('switch_app', 'someone', 'admin', now(), now() + interval '1 day');
DELETE FROM subscriptions WHERE id = 'switch_sub';
INSERT INTO subscriptions (id, display_name, source, status, status_formatted, created_at, updated_at, user_id)
VALUES ('switch_sub', 'Plus', 'lemonsqueezy', 'active', 'Active', now(), now(), 'switch_owner');
INSERT INTO entitlements (id, type, subscription_id, app_id, plan_id, created_at, updated_at)
VALUES ('switch_ent', 'subscription', 'switch_sub', 'switch_app', 'plus', now(), now());`)
	require.NoError(t, err)

	app, err := c.SwitchSharedAppToOwn(ctx, store.SharedAppSwitchOpts{
		ID:           "switch_app",
		OwnerUserID:  "switch_user",
		Name:         "Bot",
		DiscordID:    "switch_bot",
		DiscordToken: "t",
		UpdatedAt:    time.Now(),
	})
	require.NoError(t, err)
	assert.Equal(t, "switch_user", app.OwnerUserID)
	assert.False(t, app.IsShared())

	collaborators := func() []string {
		rows, err := c.DB.Query(ctx, `SELECT user_id || ':' || role FROM collaborators WHERE app_id = 'switch_app' ORDER BY user_id`)
		require.NoError(t, err)
		var res []string
		for rows.Next() {
			var v string
			require.NoError(t, rows.Scan(&v))
			res = append(res, v)
		}
		return res
	}
	var invites int
	require.NoError(t, c.DB.QueryRow(ctx, `SELECT count(*) FROM collaborator_invites WHERE app_id = 'switch_app'`).Scan(&invites))
	assert.Equal(t, []string{"switch_owner:admin"}, collaborators())
	assert.Zero(t, invites)

	// Switching it again changes nothing, also not the collaborators the new
	// owner added.
	_, err = c.DB.Exec(ctx, `INSERT INTO collaborators (user_id, app_id, role, created_at, updated_at)
VALUES ('switch_collab', 'switch_app', 'admin', now(), now())`)
	require.NoError(t, err)
	_, err = c.SwitchSharedAppToOwn(ctx, store.SharedAppSwitchOpts{
		ID:           "switch_app",
		OwnerUserID:  "switch_collab",
		Name:         "Bot",
		DiscordID:    "switch_bot_2",
		DiscordToken: "t",
		UpdatedAt:    time.Now(),
	})
	assert.ErrorIs(t, err, store.ErrNotFound)
	var owner string
	require.NoError(t, c.DB.QueryRow(ctx, `SELECT owner_user_id FROM apps WHERE id = 'switch_app'`).Scan(&owner))
	assert.Equal(t, "switch_user", owner)
	assert.Equal(t, []string{"switch_collab:admin", "switch_owner:admin"}, collaborators())
}

// The avatar is only written when it changed, without bumping updated_at,
// which the gateway watches. Shared apps run on the Kite bot and keep none.
func TestUpdateAppDiscordAvatar(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	_, err := c.DB.Exec(ctx, `
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at) VALUES
('avatar_owner', 'avatar@example.com', 'Owner', 'avatar_owner', 'avatar_owner', now(), now())
ON CONFLICT DO NOTHING;
DELETE FROM apps WHERE id IN ('avatar_app', 'avatar_shared');
INSERT INTO apps (id, name, owner_user_id, creator_user_id, bot_type, discord_guild_id, created_at, updated_at)
VALUES ('avatar_shared', 'Server', 'avatar_owner', 'avatar_owner', 'shared', 'avatar_guild', now(), now());`)
	require.NoError(t, err)

	createdAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	app, err := c.CreateApp(ctx, &model.App{
		ID:            "avatar_app",
		Name:          "Bot",
		OwnerUserID:   "avatar_owner",
		CreatorUserID: "avatar_owner",
		DiscordToken:  "t",
		DiscordID:     "avatar_bot",
		DiscordAvatar: null.StringFrom("first"),
		CreatedAt:     createdAt,
		UpdatedAt:     createdAt,
	})
	require.NoError(t, err)
	assert.Equal(t, null.StringFrom("first"), app.DiscordAvatar)

	changed, err := c.UpdateAppDiscordAvatar(ctx, "avatar_app", null.StringFrom("first"))
	require.NoError(t, err)
	assert.False(t, changed)

	changed, err = c.UpdateAppDiscordAvatar(ctx, "avatar_app", null.StringFrom("second"))
	require.NoError(t, err)
	assert.True(t, changed)

	app, err = c.App(ctx, "avatar_app")
	require.NoError(t, err)
	assert.Equal(t, null.StringFrom("second"), app.DiscordAvatar)
	assert.Equal(t, createdAt, app.UpdatedAt)

	// A removed avatar is null.
	changed, err = c.UpdateAppDiscordAvatar(ctx, "avatar_app", null.String{})
	require.NoError(t, err)
	assert.True(t, changed)
	app, err = c.App(ctx, "avatar_app")
	require.NoError(t, err)
	assert.False(t, app.DiscordAvatar.Valid)

	changed, err = c.UpdateAppDiscordAvatar(ctx, "avatar_shared", null.StringFrom("kite"))
	require.NoError(t, err)
	assert.False(t, changed)
	shared, err := c.App(ctx, "avatar_shared")
	require.NoError(t, err)
	assert.False(t, shared.DiscordAvatar.Valid)
}

// Apps with an active plan only count toward the total, and an app the user is
// about to own counts as well.
func TestCountAppsByUser(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	_, err := c.DB.Exec(ctx, `
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at) VALUES
('count_user', 'count@example.com', 'Count', 'count_user', 'count', now(), now()),
('count_other', 'count_other@example.com', 'Other', 'count_other', 'count_other', now(), now())
ON CONFLICT DO NOTHING;
DELETE FROM apps WHERE owner_user_id IN ('count_user', 'count_other');
INSERT INTO apps (id, name, owner_user_id, creator_user_id, bot_type, discord_guild_id, created_at, updated_at) VALUES
('count_free', 'Free', 'count_user', 'count_user', 'shared', 'count_guild_1', now(), now()),
('count_paid', 'Paid', 'count_user', 'count_user', 'shared', 'count_guild_2', now(), now()),
('count_ended', 'Ended', 'count_user', 'count_user', 'shared', 'count_guild_3', now(), now()),
('count_others', 'Others', 'count_other', 'count_other', 'shared', 'count_guild_4', now(), now());
INSERT INTO entitlements (id, type, app_id, plan_id, created_at, updated_at, ends_at) VALUES
('count_ent_paid', 'manual', 'count_paid', 'plus', now(), now(), now() + interval '1 day'),
('count_ent_ended', 'manual', 'count_ended', 'plus', now(), now(), now() - interval '1 day');`)
	require.NoError(t, err)

	counts, err := c.CountAppsByUser(ctx, "count_user", "", time.Now().UTC())
	require.NoError(t, err)
	assert.Equal(t, &model.AppCounts{Total: 3, Free: 2}, counts)

	counts, err = c.CountAppsByUser(ctx, "count_user", "count_others", time.Now().UTC())
	require.NoError(t, err)
	assert.Equal(t, &model.AppCounts{Total: 4, Free: 3}, counts)

	counts, err = c.CountAppsByUser(ctx, "count_user", "count_paid", time.Now().UTC())
	require.NoError(t, err)
	assert.Equal(t, &model.AppCounts{Total: 3, Free: 2}, counts)
}
