-- How many seconds after its last update each value of a variable is kept. 0
-- keeps values until they're deleted.
ALTER TABLE variables ADD COLUMN IF NOT EXISTS max_age_seconds INTEGER NOT NULL DEFAULT 0;
