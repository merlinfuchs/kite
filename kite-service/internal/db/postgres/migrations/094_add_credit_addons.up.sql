-- Extra credits sold on top of a plan, see billing.credit_addon in the config.
-- The entitlement holds the credits they add, so features don't need the
-- subscription.
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS credit_addon_quantity INTEGER NOT NULL DEFAULT 0;
ALTER TABLE entitlements ADD COLUMN IF NOT EXISTS extra_credits INTEGER NOT NULL DEFAULT 0;
