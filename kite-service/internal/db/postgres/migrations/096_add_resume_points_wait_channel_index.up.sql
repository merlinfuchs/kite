-- CONCURRENTLY can't run in a transaction, so this file must stay a single statement.
CREATE INDEX CONCURRENTLY IF NOT EXISTS resume_points_wait_channel ON resume_points (app_id, wait_channel_id) WHERE wait_channel_id IS NOT NULL;
