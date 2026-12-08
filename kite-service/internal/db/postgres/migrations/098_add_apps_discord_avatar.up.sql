-- The avatar hash of the app's bot, like users.discord_avatar, so the
-- dashboard can show it while the bot isn't running. Null when the bot has no
-- avatar, and for shared apps, which run on the Kite bot.
ALTER TABLE apps ADD COLUMN IF NOT EXISTS discord_avatar TEXT;
