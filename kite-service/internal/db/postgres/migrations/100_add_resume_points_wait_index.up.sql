-- Flows that wait for a message or reaction are looked up by channel for
-- every message of an app that has some. resume_points has about 540k rows,
-- so CONCURRENTLY keeps buttons and timers from blocking while it builds. It
-- can't run in a transaction, so this file must stay a single statement.
CREATE INDEX CONCURRENTLY IF NOT EXISTS resume_points_wait_channel
    ON resume_points (app_id, wait_channel_id)
    WHERE wait_channel_id IS NOT NULL;
