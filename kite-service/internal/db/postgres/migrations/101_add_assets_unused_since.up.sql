-- When the cleanup first found that no message template or flow uses the
-- asset, NULL while one does.
ALTER TABLE assets ADD COLUMN IF NOT EXISTS unused_since TIMESTAMP;

-- Whether a message template or flow used the asset by its URL, like an image
-- in an embed. Discord loads those from Kite in messages that were already
-- sent, so linked assets are never deleted. Assets from before the cleanup may
-- have been sent that way too, so they start as linked.
ALTER TABLE assets ADD COLUMN IF NOT EXISTS linked BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE assets ALTER COLUMN linked SET DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS assets_unused_since ON assets (unused_since) WHERE unused_since IS NOT NULL AND NOT linked;
