-- name: GetAuditLogs :many
SELECT sqlc.embed(a),
    u.id AS actor_id,
    u.username AS actor_username
FROM audits a
LEFT JOIN users u ON a.user_id = u.id
WHERE (sqlc.narg(event)::text IS NULL
OR a.event = sqlc.narg(event))
AND (sqlc.narg(source)::text IS NULL
OR a.source LIKE '%' || sqlc.narg(source) || '%')
AND (sqlc.narg(status)::int IS NULL
OR a.status = sqlc.narg(status))
AND (sqlc.narg(date_start)::timestamptz IS NULL
OR a.created_at >= sqlc.narg(date_start))
AND (sqlc.narg(date_end)::timestamptz IS NULL
OR a.created_at < sqlc.narg(date_end))
AND (sqlc.narg(user_id)::uuid IS NULL
OR a.user_id = sqlc.narg(user_id))
ORDER BY a.created_at DESC;

-- name: CreateAudit :one
INSERT INTO audits (
    id,
    event,
    source,
    status,
    metadata,
    user_id
) VALUES (
    COALESCE(sqlc.narg(id)::uuid, uuidv7()),
    $1, $2, $3, $4, $5
)
RETURNING *;
