-- name: GetOrigins :many
SELECT * FROM origins;

-- name: GetActiveOrigins :many
SELECT * FROM origins
WHERE is_active = true;

-- name: GetOriginsByName :many
SELECT * FROM origins
WHERE names ->> sqlc.arg(lang)::text ILIKE '%' || sqlc.arg(name)::text || '%'
ORDER BY names ->> sqlc.arg(lang)::text ASC;

-- name: GetOriginByID :one
SELECT * FROM origins
WHERE id = $1 LIMIT 1;

-- name: GetOriginDuplicate :one
SELECT * FROM origins o
WHERE o.id IS DISTINCT FROM sqlc.narg(exclude_id)::uuid
AND EXISTS (
    SELECT 1
    FROM jsonb_each_text(sqlc.arg(names)::jsonb) AS n(lang, value)
    WHERE LOWER(o.names ->> n.lang) = LOWER(n.value)
)
LIMIT 1;

-- name: CountOrigins :one
SELECT COUNT(*) FROM origins;

-- name: CreateOrigin :one
INSERT INTO origins (
    names,
    is_active
) VALUES (
    $1, $2
)
RETURNING *;

-- name: UpdateOrigin :one
UPDATE origins
SET
    names = $2,
    is_active = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteOrigin :execrows
DELETE FROM origins
WHERE id = $1;