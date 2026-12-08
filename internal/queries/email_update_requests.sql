-- name: GetEmailUpdateRequestByToken :one
SELECT * FROM email_update_requests
WHERE token = $1
LIMIT 1;

-- name: CreateEmailUpdateRequest :one
INSERT INTO email_update_requests (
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
DELETE FROM email_update_requests
WHERE user_id = $1;
