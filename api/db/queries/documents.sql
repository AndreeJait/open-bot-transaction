-- name: CreateDocument :exec
INSERT INTO documents (id, code, workspace_id, user_id, source, chat_id, status, file_path, mime, sha256, caption,
                       run_after, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: GetDocument :one
SELECT * FROM documents WHERE id = $1;

-- name: LockDocument :one
SELECT * FROM documents WHERE id = $1 FOR UPDATE;

-- name: UpdateDocument :execrows
UPDATE documents SET status = $2, provider = $3, merchant = $4, reference = $5, sender = $6, receiver = $7,
    amount = $8, fee = $9, total = $10, doc_date = $11, needs_review = $12, review_reasons = $13,
    duplicate_of = $14, raw = $15, error = $16, attempts = $17, run_after = $18, updated_at = $19
WHERE id = $1;

-- name: ClaimDocument :one
-- A document stuck in 'processing' past run_after belonged to a process that died.
UPDATE documents SET status = 'processing', attempts = attempts + 1,
    run_after = sqlc.arg(lease_until)::timestamptz, updated_at = sqlc.arg(now)::timestamptz
WHERE id = (SELECT d.id FROM documents d WHERE d.status IN ('queued', 'processing') AND d.run_after <= sqlc.arg(now)::timestamptz
            ORDER BY d.run_after FOR UPDATE SKIP LOCKED LIMIT 1)
RETURNING *;

-- name: ListDocuments :many
SELECT * FROM documents
WHERE workspace_id = $1 AND (sqlc.arg(statuses)::text[] = '{}' OR status = ANY (sqlc.arg(statuses)::text[]))
  AND (sqlc.arg(before_id)::text = '' OR id < sqlc.arg(before_id)::text)
ORDER BY id DESC LIMIT sqlc.arg(max_rows);

-- name: ListWaitingInChat :many
SELECT * FROM documents WHERE workspace_id = $1 AND source = $2 AND chat_id = $3 AND status = 'waiting' ORDER BY id;

-- name: CountDocumentsSince :one
SELECT count(*) FROM documents WHERE workspace_id = $1 AND created_at >= $2 AND status <> 'failed';

-- name: CountWaiting :one
SELECT count(*) FROM documents WHERE workspace_id = $1 AND status = 'waiting';

-- name: FindDocumentByHash :one
SELECT * FROM documents WHERE workspace_id = $1 AND sha256 = $2 AND status NOT IN ('discarded', 'failed') ORDER BY id LIMIT 1;

-- name: FindRecordedReference :one
SELECT * FROM documents WHERE workspace_id = $1 AND reference = $2 AND id <> $3 AND status IN ('waiting', 'recorded') ORDER BY id LIMIT 1;

-- name: ListItems :many
SELECT * FROM document_items WHERE document_id = $1 ORDER BY position;

-- name: DeleteItems :exec
DELETE FROM document_items WHERE document_id = $1;

-- name: AddItem :exec
INSERT INTO document_items (document_id, position, name, qty, price) VALUES ($1, $2, $3, $4, $5);
