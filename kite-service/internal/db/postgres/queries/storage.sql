-- name: GetEntityLastRunsByApp :many
SELECT
    COALESCE(command_id, '')::text AS command_id,
    COALESCE(event_listener_id, '')::text AS event_listener_id,
    COALESCE(message_id, '')::text AS message_id,
    MAX(created_at)::timestamp AS last_used_at
FROM usage_records
WHERE app_id = $1
  AND (command_id IS NOT NULL OR event_listener_id IS NOT NULL OR message_id IS NOT NULL)
GROUP BY command_id, event_listener_id, message_id;

-- name: GetMessageStorageStatsByApp :many
SELECT
    m.id,
    COUNT(mi.id)::bigint AS instance_count,
    COALESCE(SUM(octet_length(mi.flow_sources::text)), 0)::bigint AS instances_bytes,
    MAX(mi.last_used_at)::timestamp AS last_instance_used_at
FROM messages m
LEFT JOIN message_instances mi ON mi.message_id = m.id
WHERE m.app_id = $1
GROUP BY m.id;

-- name: GetVariableStorageStatsByApp :many
SELECT
    v.id,
    COUNT(vv.id)::bigint AS value_count,
    COALESCE(SUM(octet_length(vv.value::text)), 0)::bigint AS values_bytes,
    MAX(vv.updated_at)::timestamp AS last_updated_at
FROM variables v
LEFT JOIN variable_values vv ON vv.variable_id = v.id
WHERE v.app_id = $1
GROUP BY v.id;
