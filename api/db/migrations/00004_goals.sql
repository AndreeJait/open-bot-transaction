-- +goose Up

-- Something a book saves for, like a trip to Japan.
CREATE TABLE goals (
    id           text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    user_id      text NOT NULL REFERENCES users (id),
    name         text NOT NULL,
    target       bigint NOT NULL CHECK (target > 0), -- whole rupiah
    started_on   date NOT NULL,
    deadline     date CHECK (deadline > started_on),
    source       text NOT NULL,
    alerted_on   date,                      -- when the bot last warned about it
    created_at   timestamptz NOT NULL
);
CREATE UNIQUE INDEX goals_name ON goals (workspace_id, lower(name));

-- Money set aside (positive) or taken back (negative). It is not income or
-- expense: the money is still the owner's.
CREATE TABLE goal_entries (
    id         text PRIMARY KEY,
    goal_id    text NOT NULL REFERENCES goals (id) ON DELETE CASCADE,
    user_id    text NOT NULL REFERENCES users (id),
    amount     bigint NOT NULL CHECK (amount <> 0),
    source     text NOT NULL,
    created_at timestamptz NOT NULL
);
CREATE INDEX goal_entries_goal ON goal_entries (goal_id, id DESC);

CREATE VIEW goal_totals AS
SELECT g.id, g.workspace_id, g.user_id, g.name, g.target, g.started_on, g.deadline, g.source, g.alerted_on, g.created_at,
       COALESCE((SELECT sum(e.amount) FROM goal_entries e WHERE e.goal_id = g.id), 0)::bigint AS saved,
       COALESCE((SELECT max(e.created_at) FROM goal_entries e WHERE e.goal_id = g.id AND e.amount > 0), g.created_at)::timestamptz AS last_saved_at
FROM goals g;

-- Whether the bot may write to this person first, to warn about a goal.
ALTER TABLE users ADD COLUMN alerts_off boolean NOT NULL DEFAULT false;

-- Where to reach a contact. In a private WhatsApp or Telegram chat that is
-- the sender's id; Discord's becomes known with the next message.
ALTER TABLE contacts ADD COLUMN chat_id text NOT NULL DEFAULT '';
UPDATE contacts SET chat_id = external_id
WHERE last_seen_at IS NOT NULL AND channel IN ('whatsapp', 'telegram') AND external_id NOT LIKE 'lid:%';

-- +goose Down
ALTER TABLE contacts DROP COLUMN chat_id;
ALTER TABLE users DROP COLUMN alerts_off;
DROP VIEW goal_totals;
DROP TABLE goal_entries, goals;
