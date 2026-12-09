-- name: GetSampleSources :many
SELECT * FROM sample_sources;

-- name: GetActiveSampleSources :many
SELECT * FROM sample_sources
WHERE is_active = true;

-- name: GetSampleSourcesByNameOrGroup :many
SELECT * FROM sample_sources
WHERE names ->> sqlc.arg(lang)::text ILIKE '%' || sqlc.arg(input)::text || '%'
OR groups ->> sqlc.arg(lang)::text ILIKE '%' || sqlc.arg(input)::text || '%'
ORDER BY names ->> sqlc.arg(lang)::text ASC;

-- name: GetSampleSourceByID :one
SELECT * FROM sample_sources
WHERE id = $1 LIMIT 1;

-- name: GetSampleSourceDuplicate :one
SELECT * FROM sample_sources s
WHERE s.id IS DISTINCT FROM sqlc.narg(exclude_id)::uuid
AND EXISTS (
    SELECT 1
    FROM jsonb_each_text(sqlc.arg(names)::jsonb) AS n(lang, value)
    WHERE LOWER(s.names ->> n.lang) = LOWER(n.value)
)
LIMIT 1;

-- name: CountSampleSources :one
SELECT COUNT(*) FROM sample_sources;

-- name: CreateSampleSource :one
INSERT INTO sample_sources (
    names,
    groups,
    is_active
) VALUES (
    $1, $2, $3
)
RETURNING *;

-- name: UpdateSampleSource :one
UPDATE sample_sources
SET
    names = $2,
    groups = $3,
    is_active = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteSampleSource :execrows
DELETE FROM sample_sources
WHERE id = $1;