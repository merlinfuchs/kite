-- The newest Discord ID the flow knew when it started to wait. Only messages
-- Discord created after it count as the reply.
ALTER TABLE resume_points ADD COLUMN wait_after_id TEXT;
