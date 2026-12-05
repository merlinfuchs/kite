-- Invites now wait for the user to accept them instead of being claimed on
-- login. Invites of users that already use Kite have their user ID, so a
-- changed Discord username doesn't lose them.
ALTER TABLE collaborator_invites ADD COLUMN IF NOT EXISTS user_id TEXT REFERENCES users(id) ON DELETE CASCADE;
ALTER TABLE collaborator_invites ADD COLUMN IF NOT EXISTS invited_by_user_id TEXT REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS collaborator_invites_user_id ON collaborator_invites (user_id);
CREATE INDEX IF NOT EXISTS collaborator_invites_invited_by_user_id ON collaborator_invites (invited_by_user_id);
