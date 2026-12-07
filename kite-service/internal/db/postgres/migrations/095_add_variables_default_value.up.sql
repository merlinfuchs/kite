-- Optional fallback value returned when no stored value exists for a scope.
ALTER TABLE variables ADD COLUMN IF NOT EXISTS default_value TEXT;
