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

func TestWaitingResumePoints(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	_, err := c.DB.Exec(ctx, `
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at)
VALUES ('wait_user', 'wait@example.com', 'Wait', 'wait_user', 'wait', now(), now()) ON CONFLICT DO NOTHING;
DELETE FROM apps WHERE id = 'wait_app';
INSERT INTO apps (id, name, owner_user_id, creator_user_id, discord_token, discord_id, created_at, updated_at)
VALUES ('wait_app', 'Wait', 'wait_user', 'wait_user', 't', 'wait_app', now(), now());`)
	require.NoError(t, err)

	now := time.Now().UTC().Truncate(time.Millisecond)
	waits := []struct {
		id      string
		typ     string
		user    string
		message string
		after   string
		created time.Time
		until   time.Time
	}{
		{id: "anyone", typ: "message_create", after: "100", created: now.Add(-3 * time.Second), until: now.Add(time.Hour)},
		{id: "user", typ: "message_create", user: "5", after: "100", created: now.Add(-2 * time.Second), until: now.Add(time.Hour)},
		{id: "other_user", typ: "message_create", user: "6", after: "100", created: now.Add(-time.Second), until: now.Add(time.Hour)},
		// Asked after the message was created.
		{id: "later_question", typ: "message_create", user: "5", after: "300", created: now, until: now.Add(time.Hour)},
		{id: "timed_out", typ: "message_create", created: now.Add(-time.Hour), until: now.Add(-time.Second)},
		{id: "reaction", typ: "message_reaction_add", user: "5", created: now.Add(-time.Second), until: now.Add(time.Hour)},
		{id: "reaction_on_message", typ: "message_reaction_add", message: "20", created: now.Add(-time.Second), until: now.Add(time.Hour)},
		{id: "reaction_on_other", typ: "message_reaction_add", message: "21", created: now.Add(-time.Second), until: now.Add(time.Hour)},
		// Started after the reaction came in.
		{id: "reaction_later", typ: "message_reaction_add", created: now.Add(time.Second), until: now.Add(time.Hour)},
	}
	for _, w := range waits {
		require.NoError(t, c.CreateResumePoint(ctx, &model.ResumePoint{
			ID:            "wait_" + w.id,
			Type:          model.ResumePointTypeWait,
			AppID:         "wait_app",
			FlowNodeID:    "node",
			CreatedAt:     w.created,
			ResumeAt:      null.TimeFrom(w.until),
			WaitType:      null.StringFrom(w.typ),
			WaitChannelID: null.StringFrom("10"),
			WaitUserID:    null.NewString(w.user, w.user != ""),
			WaitMessageID: null.NewString(w.message, w.message != ""),
			WaitAfterID:   null.NewString(w.after, w.after != ""),
			WaitUntil:     null.TimeFrom(w.until),
		}))
	}

	ids := func(reply store.WaitReply) []string {
		reply.ChannelID = "10"
		reply.ReceivedAt = now
		res, err := c.WaitingResumePoints(ctx, "wait_app", reply, now, 25)
		require.NoError(t, err)
		var ids []string
		for _, rp := range res {
			ids = append(ids, rp.ID)
		}
		return ids
	}

	assert.Equal(t, []string{"wait_anyone", "wait_user"}, ids(store.WaitReply{Type: "message_create", UserID: "5", MessageID: "200"}))
	assert.Equal(t, []string{"wait_anyone"}, ids(store.WaitReply{Type: "message_create", UserID: "7", MessageID: "200"}))
	assert.Empty(t, ids(store.WaitReply{Type: "message_create", UserID: "7", MessageID: "200", IsBot: true}))
	assert.Empty(t, ids(store.WaitReply{Type: "message_create", UserID: "5", MessageID: "50"}))
	assert.Equal(t, []string{"wait_reaction", "wait_reaction_on_message"}, ids(store.WaitReply{Type: "message_reaction_add", UserID: "5", MessageID: "20"}))

	channels, err := c.WaitChannels(ctx, now)
	require.NoError(t, err)
	var found []store.WaitChannel
	for _, ch := range channels {
		if ch.AppID == "wait_app" {
			found = append(found, ch)
		}
	}
	require.Len(t, found, 1)
	assert.Equal(t, "10", found[0].ChannelID)
	assert.True(t, found[0].Until.Equal(now.Add(time.Hour)))
}

// Waits need the DM intents, and the server intents unless they wait in the
// user's DMs.
func TestAppGatewayRequirementsWaits(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	_, err := c.DB.Exec(ctx, `
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at)
VALUES ('wait_user', 'wait@example.com', 'Wait', 'wait_user', 'wait', now(), now()) ON CONFLICT DO NOTHING;
DELETE FROM apps WHERE id = 'wait_intents_app';
INSERT INTO apps (id, name, owner_user_id, creator_user_id, discord_token, discord_id, created_at, updated_at)
VALUES ('wait_intents_app', 'Wait', 'wait_user', 'wait_user', 't', 'wait_intents_app', now(), now());
INSERT INTO commands (id, name, description, enabled, app_id, creator_user_id, flow_source, created_at, updated_at)
VALUES ('wait_cmd', 'quiz', 'Quiz', true, 'wait_intents_app', 'wait_user',
    '{"nodes": [{"id": "a", "type": "suspend_wait_message", "data": {"wait_location": "dm"}}, {"id": "b", "type": "suspend_wait_reaction", "data": {}}]}', now(), now());`)
	require.NoError(t, err)

	row, err := c.AppGatewayRequirements(ctx, "wait_intents_app")
	require.NoError(t, err)
	assert.True(t, row.WaitsForMessages)
	assert.False(t, row.WaitsInChannelsForMessages)
	assert.True(t, row.WaitsForReactions)
	assert.True(t, row.WaitsInChannelsForReactions)
}
