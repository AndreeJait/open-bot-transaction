-- +goose Up

-- Polls that ask a question in a WhatsApp chat. A vote names only the poll
-- and the chosen text; options holds what each text stands for.
CREATE TABLE polls (
    id         text PRIMARY KEY,
    options    jsonb NOT NULL,
    created_at timestamptz NOT NULL
);
CREATE INDEX polls_created ON polls (created_at);

-- +goose Down
DROP TABLE polls;
