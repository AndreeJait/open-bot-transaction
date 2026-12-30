-- name: CreateGoal :exec
INSERT INTO goals (id, workspace_id, user_id, name, target, started_on, deadline, source, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: UpdateGoal :execrows
UPDATE goals SET name = $3, target = $4, deadline = $5, alerted_on = $6 WHERE workspace_id = $1 AND id = $2;

-- name: DeleteGoal :execrows
DELETE FROM goals WHERE workspace_id = $1 AND id = $2;

-- name: LockGoal :one
SELECT id FROM goals WHERE workspace_id = $1 AND id = $2 FOR UPDATE;

-- name: GetGoal :one
SELECT * FROM goal_totals WHERE workspace_id = $1 AND id = $2;

-- name: ListGoals :many
SELECT * FROM goal_totals WHERE workspace_id = $1 ORDER BY saved >= target, deadline NULLS LAST, created_at, id;

-- name: ListUnreachedGoals :many
SELECT * FROM goal_totals WHERE saved < target ORDER BY workspace_id, deadline NULLS LAST, created_at, id;

-- name: SetGoalAlerted :exec
UPDATE goals SET alerted_on = $2 WHERE id = $1;

-- name: CreateGoalEntry :exec
INSERT INTO goal_entries (id, goal_id, user_id, amount, source, created_at) VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetGoalEntry :one
SELECT * FROM goal_entries WHERE goal_id = $1 AND id = $2;

-- name: DeleteGoalEntry :execrows
DELETE FROM goal_entries WHERE goal_id = $1 AND id = $2;

-- name: ListGoalEntries :many
SELECT * FROM goal_entries WHERE goal_id = $1 ORDER BY id DESC LIMIT $2;

-- name: LatestGoalEntryBy :one
SELECT e.* FROM goal_entries e JOIN goals g ON g.id = e.goal_id
WHERE g.workspace_id = $1 AND e.user_id = $2 AND e.source = $3 AND e.created_at >= $4 ORDER BY e.id DESC LIMIT 1;

-- name: LatestGoalBy :one
SELECT * FROM goal_totals WHERE workspace_id = $1 AND user_id = $2 AND source = $3 AND created_at >= $4 ORDER BY id DESC LIMIT 1;

-- name: ListReachableContacts :many
SELECT c.* FROM contacts c
JOIN members m ON m.user_id = c.user_id AND m.workspace_id = $1
JOIN users u ON u.id = c.user_id
WHERE c.active AND u.active AND NOT u.alerts_off AND c.chat_id <> ''
ORDER BY c.user_id, c.last_seen_at DESC NULLS LAST;
