-- name: GetPasswordResetByToken :one
SELECT * FROM password_resets
WHERE token = $1
LIMIT 1;

-- name: CreatePasswordResetToken :one
INSERT INTO password_resets (
    id,
    email,
    token,
    expires_at
) VALUES (
    COALESCE(sqlc.narg(id)::uuid, uuidv7()),
    $1, $2, $3
)
RETURNING *;

-- name: DeletePasswordResetTokensByEmail :exec
DELETE FROM password_resets
WHERE email = $1;
