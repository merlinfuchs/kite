-- name: GetAllApps :many
SELECT * FROM apps;

-- name: GetApp :one
SELECT * FROM apps WHERE id = $1;

-- name: GetAppCredentials :one
SELECT discord_id, discord_token FROM apps WHERE id = $1;

-- name: GetAppDiscordUserInstallCount :one
SELECT discord_user_install_count FROM apps WHERE id = $1;

-- name: GetAppsByOwner :many
SELECT * FROM apps WHERE owner_user_id = $1 ORDER BY created_at DESC;

-- name: GetAppsByCollaborator :many
SELECT a.* FROM apps a
LEFT JOIN collaborators c ON a.id = c.app_id
WHERE a.owner_user_id = @user_id OR c.user_id = @user_id
ORDER BY a.created_at DESC;

-- Free apps are the ones without an active entitlement, which are all for paid
-- plans. with_app_id counts an app the user is about to own as well.
-- name: CountAppsByOwner :one
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE NOT EXISTS (
        SELECT 1 FROM entitlements e
        WHERE e.app_id = a.id AND (e.ends_at IS NULL OR e.ends_at > @now)
    )) AS free
FROM apps a
WHERE a.owner_user_id = @owner_user_id OR a.id = @with_app_id;

-- name: CreateApp :one
INSERT INTO apps (
    id,
    name,
    description,
    owner_user_id,
    creator_user_id,
    discord_token,
    discord_id,
    discord_verify_key,
    discord_avatar,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
) RETURNING *;

-- name: UpdateApp :one
UPDATE apps SET
    name = $2,
    description = $3,
    discord_token = $4,
    discord_status = $5,
    enabled = $6,
    disabled_reason = $7,
    updated_at = $8
WHERE id = $1 RETURNING *;

-- Idempotent: disabling an already-disabled app is a no-op rather than a write
-- that bumps updated_at, which several polls use as their cursor.
-- name: DisableApp :execrows
UPDATE apps SET
    enabled = FALSE,
    disabled_reason = $2,
    updated_at = $3
WHERE id = $1 AND enabled;

-- Stops the apps of a user Kite banned. Apps stopped for other reasons are
-- left alone, so unbanning doesn't start them.
-- name: DisableAppsOfOwner :exec
UPDATE apps SET
    enabled = FALSE,
    disabled_reason = @disabled_reason,
    updated_at = @updated_at
WHERE owner_user_id = @owner_user_id AND enabled;

-- Starts the apps of the user that are still stopped for the reason, so it
-- can't undo the user stopping them. A failed commands deploy is tried again,
-- like when the user starts the app.
-- name: EnableAppsOfOwnerDisabledWithReason :exec
UPDATE apps SET
    enabled = TRUE,
    disabled_reason = NULL,
    updated_at = @updated_at,
    commands_deploy_at = CASE
        WHEN commands_deploy_error IS NOT NULL THEN COALESCE(commands_deploy_at, @updated_at)
        ELSE commands_deploy_at
    END
WHERE owner_user_id = @owner_user_id AND NOT enabled AND disabled_reason = @disabled_reason;

-- name: DeleteApp :exec
DELETE FROM apps WHERE id = $1;

-- name: GetSharedAppIDs :many
SELECT id FROM apps WHERE bot_type = 'shared';

-- name: GetEnabledSharedApps :many
SELECT * FROM apps WHERE bot_type = 'shared' AND enabled;

-- name: GetSharedAppByGuild :one
SELECT * FROM apps WHERE bot_type = 'shared' AND discord_guild_id = $1;

-- name: CreateSharedApp :one
INSERT INTO apps (
    id,
    name,
    owner_user_id,
    creator_user_id,
    bot_type,
    discord_guild_id,
    ref,
    created_at,
    updated_at
) VALUES (
    @id, @name, @owner_user_id, @owner_user_id, 'shared', @discord_guild_id, @ref, @created_at, @created_at
) RETURNING *;

-- Starts the shared app of the server again if it was stopped for the reason,
-- like the Kite bot being removed from the server, so it can't undo the user
-- stopping it.
-- name: EnableSharedAppDisabledWithReason :execrows
UPDATE apps SET
    enabled = TRUE,
    disabled_reason = NULL,
    updated_at = @updated_at
WHERE bot_type = 'shared' AND discord_guild_id = @discord_guild_id AND NOT enabled AND disabled_reason = @disabled_reason;

-- A shared app moves to the user's own bot and keeps everything else. The
-- commands are sent again with the new bot. Its commands and event listeners
-- count as changed, so the engine of its cluster loads them, which skipped
-- them while the app was shared. Whoever switches it becomes its owner, and
-- the collaborators and invites from while it was shared are removed. Users
-- paying for a subscription of the app stay or become admins, so they can
-- still manage it. The other statements run even when the app isn't shared
-- anymore, so they only touch the app that shared locks.
-- name: SwitchSharedAppToOwn :one
WITH shared AS (
    SELECT apps.id FROM apps WHERE apps.id = @app_id AND apps.bot_type = 'shared' FOR UPDATE
), payers AS (
    SELECT DISTINCT subscriptions.user_id FROM subscriptions
    JOIN entitlements ON entitlements.subscription_id = subscriptions.id
    WHERE entitlements.app_id IN (SELECT id FROM shared)
        AND subscriptions.status <> 'expired'
        AND subscriptions.user_id <> @owner_user_id
), removed_collaborators AS (
    DELETE FROM collaborators WHERE collaborators.app_id IN (SELECT id FROM shared)
        AND collaborators.user_id NOT IN (SELECT user_id FROM payers)
), added_payers AS (
    INSERT INTO collaborators (user_id, app_id, role, created_at, updated_at)
    SELECT payers.user_id, shared.id, 'admin', @updated_at, @updated_at FROM payers, shared
    ON CONFLICT DO NOTHING
), removed_collaborator_invites AS (
    DELETE FROM collaborator_invites WHERE collaborator_invites.app_id IN (SELECT id FROM shared)
), touched_commands AS (
    UPDATE commands SET updated_at = @updated_at WHERE commands.app_id IN (SELECT id FROM shared)
), touched_event_listeners AS (
    UPDATE event_listeners SET updated_at = @updated_at WHERE event_listeners.app_id IN (SELECT id FROM shared)
)
UPDATE apps SET
    bot_type = 'own',
    owner_user_id = @owner_user_id,
    discord_guild_id = NULL,
    discord_id = @discord_id,
    discord_token = @discord_token,
    discord_verify_key = @discord_verify_key,
    discord_avatar = sqlc.narg(discord_avatar),
    name = @name,
    description = @description,
    enabled = TRUE,
    disabled_reason = NULL,
    commands_deployed_hash = NULL,
    commands_deploy_at = @updated_at,
    updated_at = @updated_at
WHERE apps.id IN (SELECT id FROM shared)
RETURNING *;

-- The name of a shared app is the name of its server.
-- name: RenameSharedApp :execrows
UPDATE apps SET
    name = @name,
    updated_at = @updated_at
WHERE bot_type = 'shared' AND discord_guild_id = @discord_guild_id AND name <> @name;

-- name: GetEnabledAppIDs :many
SELECT id FROM apps WHERE enabled = TRUE;

-- name: GetEnabledAppsUpdatedSince :many
SELECT * FROM apps WHERE enabled = TRUE AND updated_at > $1;

-- name: GetDisabledAppIDsUpdatedSince :many
SELECT id FROM apps WHERE enabled = FALSE AND updated_at > $1;

-- Pausing and unpausing are idempotent, and bump updated_at so the gateway
-- picks them up.
-- name: PauseAppForCredits :execrows
UPDATE apps SET credits_paused_at = @paused_at, updated_at = @paused_at
WHERE id = @id AND credits_paused_at IS NULL;

-- A failed commands deploy is tried again, like when the user starts the app.
-- name: UnpauseAppForCredits :execrows
UPDATE apps SET
    credits_paused_at = NULL,
    updated_at = @updated_at,
    commands_deploy_at = CASE
        WHEN commands_deploy_error IS NOT NULL THEN COALESCE(commands_deploy_at, @updated_at)
        ELSE commands_deploy_at
    END
WHERE id = @id AND credits_paused_at IS NOT NULL;

-- name: GetCreditsPausedAppIDs :many
SELECT id FROM apps WHERE credits_paused_at IS NOT NULL;

-- name: UpdateAppCreditNotices :one
UPDATE apps SET
    credit_notices_enabled = @credit_notices_enabled,
    updated_at = @updated_at
WHERE id = @id RETURNING *;

-- Apps whose gateway intent requirements may have changed.
--
-- Deletes are deliberately not covered: a deleted listener or plugin instance
-- leaves no row for updated_at to match. That only ever narrows the required
-- intents, so missing it means running with more intents than necessary until
-- the next reconnect -- wasteful, but never dropping events. Additions and
-- updates, which widen the requirements, are caught reliably.
--
-- Flows that play audio or count the members in a voice channel need the voice
-- states intent, and flows that read the status of members the presences
-- intent. Only commands, listeners and sent messages whose flows have the
-- block or placeholder are reported, so editing other flows doesn't recompute
-- intents.
--
-- Commands are filtered on enabled so the partial commands_enabled_updated_at
-- index applies. Disabling a command that plays audio isn't noticed, which is
-- fine for the same reason as removals.
-- name: GetAppIDsWithGatewayRequirementsChangedSince :many
SELECT el.app_id FROM event_listeners el
WHERE el.updated_at > $1
    AND (el.source = 'discord'
        OR el.flow_source::text LIKE ANY (ARRAY['%"action_voice_audio_play"%', '%voice_member_count%', '%"suspend_wait_%'])
        OR el.flow_source::text ~ '(user\.status|\.activity|\.custom_status|(arg|picked|pickedAll)\([^)]*\)\.status)\M')
UNION
SELECT pi.app_id FROM plugin_instances pi WHERE pi.updated_at > $1
UNION
SELECT c.app_id FROM commands c
WHERE c.enabled AND c.updated_at > $1
    AND (c.flow_source::text LIKE ANY (ARRAY['%"action_voice_audio_play"%', '%voice_member_count%', '%"suspend_wait_%'])
        OR c.flow_source::text ~ '(user\.status|\.activity|\.custom_status|(arg|picked|pickedAll)\([^)]*\)\.status)\M')
UNION
SELECT m.app_id FROM message_instances mi JOIN messages m ON m.id = mi.message_id
WHERE mi.updated_at > $1
    AND (mi.flow_sources::text LIKE ANY (ARRAY['%"action_voice_audio_play"%', '%voice_member_count%', '%"suspend_wait_%'])
        OR mi.flow_sources::text ~ '(user\.status|\.activity|\.custom_status|(arg|picked|pickedAll)\([^)]*\)\.status)\M');

-- Everything the gateway needs to decide which intents to identify with.
-- Plugin resources come back as "plugin_id:resource_id" so this stays a single
-- round trip; the caller resolves them to event types via the plugin registry.
--
-- has_message_instances keeps GUILD_MESSAGES on for apps that rely on
-- MESSAGE_DELETE to clean up message_instances rows. It can be dropped once
-- that cleanup no longer depends on the gateway.
--
-- uses_voice turns GUILD_VOICE_STATES on for apps with flows that play audio,
-- which needs the bot's own voice state updates to join voice channels, or
-- that count the members in a voice channel, which the cache only knows with
-- voice states.
--
-- uses_presences turns GUILD_PRESENCES on for apps with flows that read the
-- status, activity or custom status of members. Discord sends a lot of
-- presence updates, so other apps don't get them.
--
-- wait_blocks are the wait blocks of the app's flows as "type:location", like
-- "suspend_wait_message:dm". A wait turns on the DM intents for its event, as
-- a wait in "a channel" is in a DM when the flow runs in one, and the server
-- intents unless it waits in the user's DMs.
-- name: GetAppGatewayRequirements :one
SELECT
    coalesce(
        (SELECT array_agg(DISTINCT el.type)
         FROM event_listeners el
         WHERE el.app_id = $1 AND el.enabled = TRUE AND el.source = 'discord'),
        '{}'
    )::text[] AS event_listener_types,
    coalesce(
        (SELECT array_agg(DISTINCT pi.plugin_id || ':' || rid)
         FROM plugin_instances pi, unnest(pi.enabled_resource_ids) AS rid
         WHERE pi.app_id = $1 AND pi.enabled = TRUE),
        '{}'
    )::text[] AS plugin_resources,
    EXISTS (
        SELECT 1 FROM messages m
        JOIN message_instances mi ON mi.message_id = m.id
        WHERE m.app_id = $1
    ) AS has_message_instances,
    EXISTS (
        SELECT 1 FROM commands c
        WHERE c.app_id = $1 AND c.enabled
            AND c.flow_source::text LIKE ANY (ARRAY['%"action_voice_audio_play"%', '%voice_member_count%'])
        UNION ALL
        SELECT 1 FROM event_listeners el
        WHERE el.app_id = $1 AND el.enabled
            AND el.flow_source::text LIKE ANY (ARRAY['%"action_voice_audio_play"%', '%voice_member_count%'])
        UNION ALL
        SELECT 1 FROM messages m
        JOIN message_instances mi ON mi.message_id = m.id
        WHERE m.app_id = $1
            AND mi.flow_sources::text LIKE ANY (ARRAY['%"action_voice_audio_play"%', '%voice_member_count%'])
    ) AS uses_voice,
    EXISTS (
        SELECT 1 FROM commands c
        WHERE c.app_id = $1 AND c.enabled
            AND c.flow_source::text ~ '(user\.status|\.activity|\.custom_status|(arg|picked|pickedAll)\([^)]*\)\.status)\M'
        UNION ALL
        SELECT 1 FROM event_listeners el
        WHERE el.app_id = $1 AND el.enabled
            AND el.flow_source::text ~ '(user\.status|\.activity|\.custom_status|(arg|picked|pickedAll)\([^)]*\)\.status)\M'
        UNION ALL
        SELECT 1 FROM messages m
        JOIN message_instances mi ON mi.message_id = m.id
        WHERE m.app_id = $1
            AND mi.flow_sources::text ~ '(user\.status|\.activity|\.custom_status|(arg|picked|pickedAll)\([^)]*\)\.status)\M'
    ) AS uses_presences,
    coalesce((
        SELECT array_agg(DISTINCT (w.node->>'type') || ':' || coalesce(w.node->'data'->>'wait_location', 'channel'))
        FROM (
            SELECT jsonb_path_query(c.flow_source, '$.nodes[*] ? (@.type starts with "suspend_wait_")') AS node
            FROM commands c
            WHERE c.app_id = $1 AND c.enabled
                AND c.flow_source::text LIKE '%"suspend_wait_%'
            UNION ALL
            SELECT jsonb_path_query(el.flow_source, '$.nodes[*] ? (@.type starts with "suspend_wait_")')
            FROM event_listeners el
            WHERE el.app_id = $1 AND el.enabled
                AND el.flow_source::text LIKE '%"suspend_wait_%'
            UNION ALL
            SELECT jsonb_path_query(mi.flow_sources, '$.*.nodes[*] ? (@.type starts with "suspend_wait_")')
            FROM messages m
            JOIN message_instances mi ON mi.message_id = m.id
            WHERE m.app_id = $1
                AND mi.flow_sources::text LIKE '%"suspend_wait_%'
        ) w
    ), '{}')::TEXT[] AS wait_blocks;

-- name: HasAppFlows :one
-- Messages only count once they're posted with flows, otherwise they can't run.
SELECT EXISTS(
    SELECT 1 FROM commands WHERE commands.app_id = $1 AND commands.enabled
    UNION ALL
    SELECT 1 FROM event_listeners WHERE event_listeners.app_id = $1 AND event_listeners.enabled
    UNION ALL
    SELECT 1 FROM messages
    JOIN message_instances ON message_instances.message_id = messages.id
    WHERE messages.app_id = $1
        AND message_instances.flow_sources NOT IN ('{}'::JSONB, 'null'::JSONB)
);

-- name: GetAppEntities :many
SELECT 
    id,
    'command' AS type,
    name,
    enabled
FROM commands
WHERE commands.app_id = $1
UNION ALL
SELECT 
    id,
    'event_listener' AS type,
    type as name,
    enabled
FROM event_listeners
WHERE event_listeners.app_id = $1
UNION ALL
SELECT 
    id,
    'message' AS type,
    name,
    TRUE AS enabled
FROM messages
WHERE messages.app_id = $1
UNION ALL
SELECT 
    id,
    'variable' AS type,
    name,
    TRUE AS enabled
FROM variables
WHERE variables.app_id = $1;
-- Changes to commands and plugins queue a deploy by themselves, see migration
-- 056. This is for deploying again without a change, like after a new token.
-- Forcing clears the hash, so the commands are sent even if they look unchanged.
-- name: QueueAppCommandsDeploy :exec
UPDATE apps SET
    commands_deploy_at = (now() AT TIME ZONE 'UTC') + INTERVAL '3 seconds',
    commands_deployed_hash = CASE WHEN sqlc.arg(force)::BOOLEAN THEN NULL ELSE commands_deployed_hash END
WHERE id = sqlc.arg(id);

-- Newest changes first, so a user waiting for one isn't stuck behind a backlog.
-- name: GetAppIDsWithDueCommandsDeploy :many
SELECT id FROM apps
WHERE enabled AND commands_deploy_at <= now() AT TIME ZONE 'UTC'
ORDER BY commands_deploy_at DESC
LIMIT $1;

-- deploy_at is the commands_deploy_at the deploy started from. Every change
-- sets it to a later time, so if it changed, the commands changed meanwhile and
-- stay queued, keeping the hash, which may have been cleared to force the next
-- deploy.
-- name: FinishAppCommandsDeploy :exec
UPDATE apps SET
    commands_deploy_at = CASE WHEN commands_deploy_at = sqlc.arg(deploy_at) THEN NULL ELSE commands_deploy_at END,
    commands_deployed_hash = CASE
        WHEN commands_deploy_at = sqlc.arg(deploy_at) THEN COALESCE(sqlc.narg(deployed_hash), commands_deployed_hash)
        ELSE commands_deployed_hash
    END,
    commands_deploy_error = sqlc.narg(error)
WHERE id = sqlc.arg(id);

-- Tries again in a few minutes, when Discord or the network failed.
-- name: DelayAppCommandsDeploy :exec
UPDATE apps SET
    commands_deploy_at = GREATEST(commands_deploy_at, (now() AT TIME ZONE 'UTC') + INTERVAL '5 minutes'),
    commands_deploy_error = sqlc.arg(error)
WHERE id = sqlc.arg(id);

-- Doesn't touch updated_at, which the gateway watches for app changes.
-- name: UpdateAppDiscordCounts :exec
UPDATE apps SET
    discord_guild_count = $2,
    discord_user_install_count = $3,
    discord_counts_updated_at = now() AT TIME ZONE 'UTC'
WHERE id = $1;

-- Doesn't touch updated_at either.
-- name: UpdateAppDiscordVerifyKey :exec
UPDATE apps SET discord_verify_key = $2 WHERE id = $1;

-- Doesn't touch updated_at either, and only writes when the avatar changed.
-- Shared apps run on the Kite bot, whose avatar isn't theirs.
-- name: UpdateAppDiscordAvatar :execrows
UPDATE apps SET discord_avatar = sqlc.narg(discord_avatar)
WHERE id = @id AND bot_type = 'own' AND discord_avatar IS DISTINCT FROM sqlc.narg(discord_avatar);
