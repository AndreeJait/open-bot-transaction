-- name: CreateContact :exec
INSERT INTO contacts (id, channel, handle, external_id, user_id, workspace_id, label, active, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: UpdateContact :execrows
UPDATE contacts SET user_id = $2, workspace_id = $3, label = $4, active = $5, draft = $6 WHERE id = $1;

-- name: SeenContact :exec
UPDATE contacts SET external_id = $2, last_seen_at = $3, chat_id = $4 WHERE id = $1;

-- name: DeleteContact :execrows
DELETE FROM contacts WHERE id = $1;

-- name: GetContact :one
SELECT * FROM contacts WHERE id = $1;

-- name: FindContactByExternalID :one
SELECT * FROM contacts WHERE channel = $1 AND external_id = sqlc.arg(external_id)::text;

-- name: FindUnclaimedContact :one
SELECT * FROM contacts WHERE channel = $1 AND external_id IS NULL AND handle = ANY (sqlc.arg(handles)::text[]) LIMIT 1;

-- name: ListContacts :many
SELECT * FROM contacts ORDER BY created_at DESC, id;

-- name: UpsertUnknownSender :exec
INSERT INTO unknown_senders (channel, external_id, handle, name, last_seen_at) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (channel, external_id) DO UPDATE
SET handle = excluded.handle, name = excluded.name, last_seen_at = excluded.last_seen_at,
    message_count = unknown_senders.message_count + 1;

-- name: ListUnknownSenders :many
SELECT * FROM unknown_senders ORDER BY last_seen_at DESC LIMIT 100;

-- name: DeleteUnknownSender :exec
DELETE FROM unknown_senders WHERE channel = $1 AND external_id = $2;

-- name: ClaimMessage :execrows
INSERT INTO inbound_messages (channel, message_id, received_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: DeleteOldMessages :exec
DELETE FROM inbound_messages WHERE received_at < $1;
