-- +goose Up

-- The language of the panel and the bot for this person.
ALTER TABLE users ADD COLUMN language text NOT NULL DEFAULT 'id' CHECK (language IN ('id', 'en'));

-- +goose Down
ALTER TABLE users DROP COLUMN language;
