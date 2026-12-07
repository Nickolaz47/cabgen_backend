-- name: GetEmailUpdateRequestByToken :one
SELECT * FROM email_update
WHERE token = $1
LIMIT 1;

-- name: CreateEmailUpdateRequest :one
INSERT INTO email_update (
    id,
    user_id,
    old_email,
    new_email,
    token,
    expires_at
) VALUES (
    COALESCE(sqlc.narg(id)::uuid, uuidv7()),
    $1, $2, $3, $4, $5
)
RETURNING *;

-- name: DeleteEmailUpdateRequestsByUserID :exec
DELETE FROM email_update
WHERE user_id = $1;
