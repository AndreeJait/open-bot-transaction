-- name: SavePoll :exec
INSERT INTO polls (id, options, created_at) VALUES ($1, $2, $3);

-- name: GetPoll :one
SELECT options FROM polls WHERE id = $1;

-- name: DeleteOldPolls :exec
DELETE FROM polls WHERE created_at < $1;
