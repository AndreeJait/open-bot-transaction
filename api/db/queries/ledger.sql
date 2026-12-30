-- name: CreateTransaction :exec
INSERT INTO transactions (id, workspace_id, user_id, kind, amount, category, description, occurred_on, source,
                          document_id, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: GetTransaction :one
SELECT * FROM transactions WHERE workspace_id = $1 AND id = $2;

-- name: UpdateTransaction :execrows
UPDATE transactions SET kind = $3, amount = $4, category = $5, description = $6, occurred_on = $7, updated_at = $8
WHERE workspace_id = $1 AND id = $2;

-- name: DeleteTransaction :execrows
DELETE FROM transactions WHERE workspace_id = $1 AND id = $2;

-- name: LatestTransactionBy :one
SELECT * FROM transactions WHERE workspace_id = $1 AND user_id = $2 AND source = $3 AND created_at >= $4 ORDER BY id DESC LIMIT 1;

-- name: ListTransactions :many
SELECT * FROM transactions
WHERE workspace_id = $1
  AND occurred_on BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
  AND (sqlc.arg(kind)::text = '' OR kind = sqlc.arg(kind)::text)
  AND (sqlc.arg(category)::text = '' OR category = sqlc.arg(category)::text)
  AND (sqlc.arg(search)::text = '' OR strpos(lower(description), lower(sqlc.arg(search)::text)) > 0)
  AND (occurred_on, id) < (sqlc.arg(after_date)::date, sqlc.arg(after_id)::text)
ORDER BY occurred_on DESC, id DESC LIMIT sqlc.arg(max_rows);

-- name: SumByDay :many
SELECT occurred_on, kind, sum(amount)::bigint AS amount, count(*) AS count FROM transactions
WHERE workspace_id = $1 AND occurred_on BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
GROUP BY occurred_on, kind ORDER BY occurred_on;

-- name: SumByCategory :many
SELECT category, kind, sum(amount)::bigint AS amount, count(*) AS count FROM transactions
WHERE workspace_id = $1 AND occurred_on BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
GROUP BY category, kind ORDER BY 3 DESC, 1;

-- name: SumItems :many
SELECT max(i.name)::text AS name, t.kind, sum(COALESCE(i.qty, 1))::bigint AS qty,
       COALESCE(sum(i.price), 0)::bigint AS amount, count(DISTINCT t.id) AS count
FROM transactions t JOIN document_items i ON i.document_id = t.document_id
WHERE t.workspace_id = $1 AND t.occurred_on BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
GROUP BY lower(i.name), t.kind ORDER BY 4 DESC, 3 DESC LIMIT 20;
