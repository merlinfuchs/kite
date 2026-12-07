DROP INDEX IF EXISTS resume_points_wait_channel;
ALTER TABLE resume_points DROP COLUMN wait_after_id;
ALTER TABLE resume_points DROP COLUMN wait_until;
ALTER TABLE resume_points DROP COLUMN wait_message_id;
ALTER TABLE resume_points DROP COLUMN wait_user_id;
ALTER TABLE resume_points DROP COLUMN wait_channel_id;
ALTER TABLE resume_points DROP COLUMN wait_type;
