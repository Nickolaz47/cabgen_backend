-- name: GetSequencers :many
SELECT * FROM sequencers
ORDER BY brand ASC, model ASC;

-- name: GetActiveSequencers :many
SELECT * FROM sequencers
WHERE is_active = true
ORDER BY brand ASC, model ASC;

-- name: GetSequencersByBrandOrModel :many
SELECT * FROM sequencers
WHERE brand ILIKE '%' || sqlc.arg(search)::text || '%'
   OR model ILIKE '%' || sqlc.arg(search)::text || '%'
ORDER BY brand ASC, model ASC;

-- name: GetSequencerByID :one
SELECT * FROM sequencers
WHERE id = $1 LIMIT 1;

-- name: GetSequencerDuplicate :one
SELECT * FROM sequencers s
WHERE LOWER(model) = LOWER(sqlc.arg(model))
AND s.id IS DISTINCT FROM sqlc.narg(exclude_id)::uuid
LIMIT 1;

-- name: CountSequencers :one
SELECT COUNT(*) FROM sequencers;

-- name: CreateSequencer :one
INSERT INTO sequencers (
    brand, 
    model,
    is_active
) VALUES (
    $1, $2, $3
)
RETURNING *;

-- name: UpdateSequencer :one
UPDATE sequencers
SET
    brand = $2,
    model = $3,
    is_active = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteSequencer :execrows
DELETE FROM sequencers
WHERE id = $1;