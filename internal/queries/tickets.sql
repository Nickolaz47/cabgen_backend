-- name: GetTickets :many
SELECT sqlc.embed(t),
    u.id AS admin_user_id,
    u.username AS admin_username,
    u.name AS admin_name,
    u.email AS admin_email,
    u.language AS admin_language
FROM tickets t
LEFT JOIN users u ON t.admin_id = u.id
WHERE (sqlc.narg(status)::text IS NULL
OR t.status = sqlc.narg(status))
AND (sqlc.narg(admin_id)::uuid IS NULL
OR t.admin_id = sqlc.narg(admin_id))
ORDER BY t.created_at ASC;

-- name: GetTicketByID :one
SELECT sqlc.embed(t),
    u.id AS admin_user_id,
    u.username AS admin_username,
    u.name AS admin_name,
    u.email AS admin_email,
    u.language AS admin_language
FROM tickets t
LEFT JOIN users u ON t.admin_id = u.id
WHERE t.id = $1 LIMIT 1;

-- name: GetTicketByTokenHash :one
SELECT sqlc.embed(t),
    u.id AS admin_user_id,
    u.username AS admin_username,
    u.name AS admin_name,
    u.email AS admin_email,
    u.language AS admin_language
FROM tickets t
LEFT JOIN users u ON t.admin_id = u.id
WHERE t.access_token_hash = $1 LIMIT 1;

-- name: CreateTicket :one
INSERT INTO tickets (
    id,
    name,
    email,
    institution,
    subject,
    message,
    status,
    language,
    admin_id,
    access_token_hash
) VALUES (
    COALESCE(sqlc.narg(id)::uuid, uuidv7()),
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: UpdateTicket :one
UPDATE tickets
SET
    name = $2,
    email = $3,
    institution = $4,
    subject = $5,
    message = $6,
    status = $7,
    language = $8,
    admin_id = $9,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UnassignTicketsByAdminID :exec
UPDATE tickets
SET
    admin_id = NULL,
    status = 'OPEN',
    updated_at = NOW()
WHERE admin_id = sqlc.arg(admin_id)::uuid;

-- name: DeleteTicket :execrows
DELETE FROM tickets
WHERE id = $1;

-- name: CreateTicketMessage :one
INSERT INTO ticket_messages (
    id,
    ticket_id,
    sender_type,
    admin_id,
    message
) VALUES (
    COALESCE(sqlc.narg(id)::uuid, uuidv7()),
    $1, $2, $3, $4
)
RETURNING *;

-- name: GetTicketMessagesByTicketID :many
SELECT sqlc.embed(tm),
    u.id AS admin_user_id,
    u.username AS admin_username,
    u.name AS admin_name
FROM ticket_messages tm
LEFT JOIN users u ON tm.admin_id = u.id
WHERE tm.ticket_id = $1
ORDER BY tm.created_at ASC, tm.id ASC;

-- name: GetTicketMessageByID :one
SELECT sqlc.embed(tm),
    u.id AS admin_user_id,
    u.username AS admin_username,
    u.name AS admin_name
FROM ticket_messages tm
LEFT JOIN users u ON tm.admin_id = u.id
WHERE tm.id = $1 LIMIT 1;

