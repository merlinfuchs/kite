-- name: CreateResumePoint :exec
INSERT INTO resume_points (
    id, 
    type,
    app_id, 
    command_id, 
    event_listener_id, 
    message_id, 
    message_instance_id,
    flow_source_id, 
    flow_node_id, 
    flow_state, 
    created_at, 
    expires_at,
    resume_at,
    interaction_token,
    wait_type,
    wait_channel_id,
    wait_user_id,
    wait_message_id,
    wait_until,
    wait_after_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20);

-- name: DeleteResumePoint :exec
DELETE FROM resume_points WHERE id = $1;

-- name: ResumePoint :one
-- Scoped by app since the ID comes from a user-controlled custom_id
SELECT * FROM resume_points WHERE id = $1 AND app_id = $2;

-- name: DeleteStaleResumePoints :execrows
-- Batched so a large backlog doesn't hold one long transaction.
DELETE FROM resume_points WHERE id IN (
    SELECT stale.id FROM resume_points stale
    -- Pending timers are never used before they resume, their expiry covers them.
    WHERE stale.expires_at < @now OR (stale.last_used_at < @used_before AND stale.resume_at IS NULL)
    LIMIT @batch_size
);

-- name: TouchResumePoint :exec
UPDATE resume_points SET last_used_at = @used_at WHERE id = @id AND app_id = @app_id;


-- name: CountPendingTimerResumePoints :one
SELECT COUNT(*) FROM resume_points WHERE app_id = $1 AND resume_at IS NOT NULL;

-- name: HasDueTimerResumePoints :one
SELECT EXISTS(SELECT 1 FROM resume_points WHERE resume_at <= @now);

-- name: LeaseDueTimerResumePoints :many
-- Moves resume_at to the end of the lease instead of deleting, so a timer that
-- fails to resume is retried once the lease is over.
UPDATE resume_points SET resume_at = @lease_until WHERE id IN (
    SELECT due.id FROM resume_points due
    WHERE due.resume_at <= @now AND due.app_id = ANY(@app_ids::TEXT[])
    ORDER BY due.resume_at
    LIMIT @batch_size
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: DeleteTimerResumePoint :execrows
-- Deleting is the commit point: a timer only resumes if this deleted it.
DELETE FROM resume_points WHERE id = $1 AND app_id = $2 AND resume_at IS NOT NULL;

-- name: WaitChannels :many
-- The channels flows wait in for a message or reaction, so messages and
-- reactions in other channels skip looking them up.
SELECT app_id, wait_channel_id::TEXT AS channel_id, MAX(wait_until)::TIMESTAMP AS until
FROM resume_points
WHERE wait_channel_id IS NOT NULL AND wait_until > @now
GROUP BY app_id, wait_channel_id;

-- name: WaitingResumePoints :many
-- Flows of the app that the message or reaction of the user in the channel
-- continues, oldest first. Everything is filtered here, so the limit only
-- counts waits that match. Bots only count for waits for them by ID. Messages
-- only count when Discord created them after the flow started to wait, and
-- reactions when they came in after it.
SELECT * FROM resume_points
WHERE app_id = @app_id
    AND wait_channel_id = @channel_id
    AND wait_type = @wait_type
    AND wait_until > @now
    AND (wait_user_id = @user_id::TEXT OR (wait_user_id IS NULL AND NOT @is_bot::BOOLEAN))
    AND (wait_message_id IS NULL OR wait_message_id = @message_id::TEXT)
    AND (wait_after_id IS NULL OR wait_after_id::BIGINT < CAST(@message_id::TEXT AS BIGINT))
    AND (wait_type = 'message_create' OR created_at <= @received_at::TIMESTAMP)
ORDER BY created_at
LIMIT @max_results;
