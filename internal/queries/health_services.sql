-- name: GetHealthServices :many
SELECT sqlc.embed(h), sqlc.embed(c) FROM health_services h
JOIN countries c ON h.country_id = c.id
ORDER BY h.name ASC;

-- name: GetActiveHealthServices :many
SELECT sqlc.embed(h), sqlc.embed(c) FROM health_services h
JOIN countries c ON h.country_id = c.id
WHERE h.is_active = true
ORDER BY h.name ASC;

-- name: GetHealthServicesByName :many
SELECT sqlc.embed(h), sqlc.embed(c) FROM health_services h
JOIN countries c ON h.country_id = c.id
WHERE h.name ILIKE '%' || sqlc.arg(input)::text || '%'
ORDER BY h.name ASC;

-- name: GetHealthServiceByID :one
SELECT sqlc.embed(h), sqlc.embed(c) FROM health_services h
JOIN countries c ON h.country_id = c.id
WHERE h.id = $1 LIMIT 1;

-- name: GetHealthServiceDuplicate :one
SELECT sqlc.embed(h), sqlc.embed(c) FROM health_services h
JOIN countries c ON h.country_id = c.id
WHERE LOWER(h.name) = LOWER(sqlc.arg(name))
AND h.id IS DISTINCT FROM sqlc.narg(exclude_id)::uuid
LIMIT 1;

-- name: CountHealthServices :one
SELECT COUNT(*) FROM health_services;

-- name: CreateHealthService :one
INSERT INTO health_services (
    name,
    type,
    country_id,
    city,
    contactant,
    contact_email,
    contact_phone,
    is_active
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;

-- name: UpdateHealthService :one
UPDATE health_services
SET
    name = $2,
    type = $3,
    country_id = $4,
    city = $5,
    contactant = $6,
    contact_email = $7,
    contact_phone = $8,
    is_active = $9,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteHealthService :execrows
DELETE FROM health_services
WHERE id = $1;
