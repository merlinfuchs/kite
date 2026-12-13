-- Only set for flows that wait for a message or reaction. resume_at is when
-- they time out, wait_until is when they stop accepting one, which stays when
-- resume_at is leased. wait_after_id is only set for waits for a message.
-- It's the newest Discord ID the flow knew when it started to wait, only
-- messages Discord created after it count.
ALTER TABLE resume_points ADD COLUMN wait_type TEXT;
ALTER TABLE resume_points ADD COLUMN wait_channel_id TEXT;
ALTER TABLE resume_points ADD COLUMN wait_user_id TEXT;
ALTER TABLE resume_points ADD COLUMN wait_message_id TEXT;
ALTER TABLE resume_points ADD COLUMN wait_until TIMESTAMP;
ALTER TABLE resume_points ADD COLUMN wait_after_id TEXT;
