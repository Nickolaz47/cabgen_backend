-- name: GetMicroorganisms :many
SELECT * FROM microorganisms
ORDER BY species ASC;

-- name: GetActiveMicroorganisms :many
SELECT * FROM microorganisms
WHERE is_active = true
ORDER BY species ASC;

-- name: GetMicroorganismsBySpecies :many
SELECT * FROM microorganisms
WHERE species ILIKE '%' || sqlc.arg(input)::text || '%'
OR variety ->> sqlc.arg(lang)::text ILIKE '%' || sqlc.arg(input)::text || '%'
ORDER BY species ASC;

-- name: GetMicroorganismByID :one
SELECT * FROM microorganisms
WHERE id = $1 LIMIT 1;

-- name: GetMicroorganismDuplicate :one
SELECT * FROM microorganisms m
WHERE LOWER(m.species) = LOWER(sqlc.arg(species)::text)
AND m.id IS DISTINCT FROM sqlc.narg(exclude_id)::uuid
AND (
    sqlc.arg(variety)::jsonb = '{}'::jsonb
    OR EXISTS (
        SELECT 1
        FROM jsonb_each_text(sqlc.arg(variety)::jsonb) AS v(lang, value)
        WHERE LOWER(m.variety ->> v.lang) = LOWER(v.value)
    )
)
LIMIT 1;

-- name: CountMicroorganisms :one
SELECT COUNT(*) FROM microorganisms;

-- name: CreateMicroorganism :one
INSERT INTO microorganisms (
    taxon,
    species,
    variety,
    is_active
) VALUES (
    $1, $2, $3, $4
)
RETURNING *;

-- name: UpdateMicroorganism :one
UPDATE microorganisms
SET 
    taxon = $2,
    species = $3,
    variety = $4,
    is_active = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteMicroorganism :execrows
DELETE FROM microorganisms
WHERE id = $1;