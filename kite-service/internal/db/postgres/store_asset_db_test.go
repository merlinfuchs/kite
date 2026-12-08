package postgres

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type deletedObjects struct {
	store.DisabledObjectStore
	mu    sync.Mutex
	names []string
}

func (s *deletedObjects) DeleteObject(ctx context.Context, bucket string, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.names = append(s.names, name)
	return nil
}

// Only assets nothing uses are deleted, once they've been unused long enough,
// and never ones used by their URL, which sent messages can still show.
func TestDeleteUnusedAssets(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	_, err := c.DB.Exec(ctx, `
DELETE FROM assets WHERE app_id IN ('asset_app', 'asset_other');
DELETE FROM commands WHERE app_id IN ('asset_app', 'asset_other');
DELETE FROM messages WHERE app_id IN ('asset_app', 'asset_other');
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at)
VALUES ('asset_user', 'asset@example.com', 'Test', 'asset_user', 'test', now(), now()) ON CONFLICT DO NOTHING;
INSERT INTO apps (id, name, owner_user_id, creator_user_id, discord_token, discord_id, created_at, updated_at)
VALUES ('asset_app', 'Test', 'asset_user', 'asset_user', 't', 'asset_app', now(), now()),
       ('asset_other', 'Other', 'asset_user', 'asset_user', 't', 'asset_other', now(), now()) ON CONFLICT DO NOTHING;
INSERT INTO assets (id, name, content_hash, content_type, content_size, app_id, creator_user_id, created_at, updated_at)
SELECT id, id, 'hash_' || id, 'image/png', 1, 'asset_app', 'asset_user', now(), now()
FROM unnest(ARRAY['attachment', 'embed', 'copied', 'unused', 'old']) AS id;
UPDATE assets SET linked = TRUE WHERE id = 'old';
INSERT INTO messages (id, name, data, flow_sources, app_id, creator_user_id, created_at, updated_at)
VALUES ('asset_msg', 'Test', '{"attachments": [{"asset_id": "attachment"}], "embeds": [{"image": {"url": "https://api.kite.onl/v1/assets/embed"}}]}', '{}', 'asset_app', 'asset_user', now(), now());
INSERT INTO commands (id, name, description, app_id, creator_user_id, flow_source, created_at, updated_at)
VALUES ('asset_cmd', 'test', 'Test', 'asset_other', 'asset_user', '{"nodes": [{"data": {"text": "https://api.kite.onl/v1/assets/copied"}}]}', now(), now());`)
	require.NoError(t, err)

	objects := &deletedObjects{}
	s := &AssetStore{pg: c, objectStore: objects}
	remaining := func() map[string]bool {
		rows, err := c.DB.Query(ctx, `SELECT id FROM assets WHERE app_id = 'asset_app'`)
		require.NoError(t, err)
		defer rows.Close()
		ids := map[string]bool{}
		for rows.Next() {
			var id string
			require.NoError(t, rows.Scan(&id))
			ids[id] = true
		}
		return ids
	}
	all := map[string]bool{"attachment": true, "embed": true, "copied": true, "unused": true, "old": true}

	// The first run only marks them.
	require.NoError(t, s.DeleteUnusedAssets(ctx, 7*24*time.Hour, 100))
	assert.Equal(t, all, remaining())

	_, err = c.DB.Exec(ctx, `UPDATE assets SET unused_since = now() - interval '8 days' WHERE app_id = 'asset_app' AND unused_since IS NOT NULL`)
	require.NoError(t, err)
	_, err = c.DB.Exec(ctx, `UPDATE assets SET unused_since = now() - interval '8 days' WHERE id IN ('embed', 'old')`)
	require.NoError(t, err)

	// Removing the attachment and the embed image doesn't delete them yet, and
	// the embed image is never deleted.
	_, err = c.DB.Exec(ctx, `UPDATE messages SET data = '{}' WHERE id = 'asset_msg'`)
	require.NoError(t, err)
	require.NoError(t, s.DeleteUnusedAssets(ctx, 7*24*time.Hour, 100))
	assert.Equal(t, map[string]bool{"attachment": true, "embed": true, "copied": true, "old": true}, remaining())
	assert.Equal(t, []string{"hash_unused"}, objects.names)

	_, err = c.DB.Exec(ctx, `UPDATE assets SET unused_since = now() - interval '8 days' WHERE app_id = 'asset_app' AND unused_since IS NOT NULL`)
	require.NoError(t, err)
	require.NoError(t, s.DeleteUnusedAssets(ctx, 7*24*time.Hour, 100))
	assert.Equal(t, map[string]bool{"embed": true, "copied": true, "old": true}, remaining())
}
