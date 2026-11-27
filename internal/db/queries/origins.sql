-- name: GetOrigins :many
SELECT * FROM origins;

-- name: GetActiveOrigins :many
SELECT * FROM origins
WHERE is_active = true;

-- name: GetOriginByName :many
SELECT * FROM origins
WHERE names ->> sqlc.arg(lang)::text ILIKE '%' || sqlc.arg(name)::text || '%'
ORDER BY names ->> sqlc.arg(lang)::text ASC;

-- name: GetOriginByID :one
SELECT * FROM origins
WHERE id = $1 LIMIT 1;

-- name: GetOriginDuplicate :one
SELECT * FROM origins
WHERE id != sqlc.arg(exclude_id)
AND (
    LOWER(names ->> 'pt') = LOWER(sqlc.arg(pt)::text)
    OR LOWER(names ->> 'en') = LOWER(sqlc.arg(en)::text)
    OR LOWER(names ->> 'es') = LOWER(sqlc.arg(es)::text)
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

-- name: DeleteOrigin :exec
DELETE FROM origins
WHERE id = $1;