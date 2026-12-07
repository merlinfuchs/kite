-- Only set for flows that wait for a message or reaction. resume_at is when
-- they time out, wait_until is when they stop accepting one, which stays when
-- resume_at is leased. wait_after_id is the newest Discord ID the flow knew
-- when it started to wait, only messages Discord created after it count.
ALTER TABLE resume_points ADD COLUMN wait_type TEXT;
ALTER TABLE resume_points ADD COLUMN wait_channel_id TEXT;
ALTER TABLE resume_points ADD COLUMN wait_user_id TEXT;
ALTER TABLE resume_points ADD COLUMN wait_message_id TEXT;
ALTER TABLE resume_points ADD COLUMN wait_until TIMESTAMP;
ALTER TABLE resume_points ADD COLUMN wait_after_id TEXT;

-- Not CONCURRENTLY, which can't run in this transaction. Building it still
-- scans the table and blocks writes to resume_points while it does.
CREATE INDEX IF NOT EXISTS resume_points_wait_channel ON resume_points (app_id, wait_channel_id) WHERE wait_channel_id IS NOT NULL;
