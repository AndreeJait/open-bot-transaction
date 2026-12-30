-- name: CreateUser :exec
INSERT INTO users (id, name, email, phone, password_hash, is_admin, active, created_at, language)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: UpdateUser :execrows
UPDATE users SET name = $2, email = $3, phone = $4, password_hash = $5, is_admin = $6, active = $7, language = $8 WHERE id = $1;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: FindUserByLogin :one
SELECT * FROM users WHERE email = sqlc.arg(login)::text OR phone = sqlc.arg(login)::text LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY created_at, id;

-- name: CountActiveAdmins :one
SELECT count(*) FROM users WHERE is_admin AND active;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES ($1, $2, $3, $4);

-- name: GetSessionUser :one
SELECT u.* FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > sqlc.arg(now)::timestamptz AND u.active;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= $1;

-- name: CreateWorkspace :exec
INSERT INTO workspaces (id, name, kind, timezone, daily_doc_limit, created_at, color) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: UpdateWorkspace :execrows
UPDATE workspaces SET name = $2, kind = $3, timezone = $4, daily_doc_limit = $5, color = $6 WHERE id = $1;

-- name: GetWorkspace :one
SELECT * FROM workspaces WHERE id = $1;

-- name: LockWorkspace :one
SELECT * FROM workspaces WHERE id = $1 FOR UPDATE;

-- name: ListWorkspaces :many
SELECT * FROM workspaces ORDER BY created_at, id;

-- name: ListUserWorkspaces :many
SELECT w.* FROM workspaces w JOIN members m ON m.workspace_id = w.id WHERE m.user_id = $1 ORDER BY w.created_at, w.id;

-- name: IsMember :one
SELECT EXISTS (SELECT 1 FROM members WHERE workspace_id = $1 AND user_id = $2);

-- name: ListMembers :many
SELECT workspace_id, user_id FROM members ORDER BY created_at;

-- name: AddMember :exec
INSERT INTO members (workspace_id, user_id, created_at) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: RemoveMember :exec
DELETE FROM members WHERE workspace_id = $1 AND user_id = $2;

-- name: CountContactsOf :one
SELECT count(*) FROM contacts WHERE workspace_id = $1 AND user_id = $2;

-- name: SetAlertsOff :execrows
UPDATE users SET alerts_off = $2 WHERE id = $1;
