-- name: GetUsers :many
SELECT sqlc.embed(u), sqlc.embed(c) FROM users u
JOIN countries c ON u.country_id = c.id
WHERE (sqlc.narg(input)::text IS NULL 
OR u.name ILIKE '%' || sqlc.narg(input) || '%'
OR u.username ILIKE '%' || sqlc.narg(input) || '%'
OR u.email ILIKE '%' || sqlc.narg(input) || '%')
AND (sqlc.narg(user_role)::text IS NULL
OR u.user_role = sqlc.narg(user_role))
AND (sqlc.narg(is_active)::boolean IS NULL
OR u.is_active = sqlc.narg(is_active))
ORDER BY u.username ASC
LIMIT sqlc.narg(page_limit)::int
OFFSET COALESCE(sqlc.narg(page_offset)::int, 0);

-- name: CountUsers :one
SELECT COUNT(*) FROM users u
WHERE (sqlc.narg(input)::text IS NULL
OR u.name ILIKE '%' || sqlc.narg(input) || '%'
OR u.username ILIKE '%' || sqlc.narg(input) || '%'
OR u.email ILIKE '%' || sqlc.narg(input) || '%')
AND (sqlc.narg(user_role)::text IS NULL
OR u.user_role = sqlc.narg(user_role))
AND (sqlc.narg(is_active)::boolean IS NULL
OR u.is_active = sqlc.narg(is_active));

-- name: GetUserByID :one
SELECT sqlc.embed(u), sqlc.embed(c) FROM users u
JOIN countries c ON u.country_id = c.id
WHERE u.id = $1 LIMIT 1;

-- name: GetUserByUsername :one
SELECT sqlc.embed(u), sqlc.embed(c) FROM users u
JOIN countries c ON u.country_id = c.id
WHERE u.username = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT sqlc.embed(u), sqlc.embed(c) FROM users u
JOIN countries c ON u.country_id = c.id
WHERE u.email = $1 LIMIT 1;

-- name: ExistsByUsername :one
SELECT sqlc.embed(u), sqlc.embed(c) FROM users u
JOIN countries c ON u.country_id = c.id
WHERE u.username = sqlc.arg(username)
AND u.id IS DISTINCT FROM sqlc.narg(exclude_id)::uuid
LIMIT 1;

-- name: ExistsByEmail :one
SELECT sqlc.embed(u), sqlc.embed(c) FROM users u
JOIN countries c ON u.country_id = c.id
WHERE u.email = sqlc.arg(email)
AND u.id IS DISTINCT FROM sqlc.narg(exclude_id)::uuid
LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (
    id,
    name,
    username,
    email,
    password,
    country_id,
    is_active,
    is_part_of_network,
    user_role,
    language,
    interest,
    role,
    institution,
    created_by,
    activated_by,
    activated_on
) VALUES (
    COALESCE(sqlc.narg(id)::uuid, uuidv7()),
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
RETURNING *;

-- name: UpdateUser :one
UPDATE users
SET
    name = $2,
    username = $3,
    email = $4,
    password = $5,
    country_id = $6,
    is_active = $7,
    is_part_of_network = $8,
    user_role = $9,
    language = $10,
    interest = $11,
    role = $12,
    institution = $13,
    created_by = $14,
    activated_by = $15,
    activated_on = $16,

    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;
