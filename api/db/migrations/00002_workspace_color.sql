-- +goose Up

-- Each book has the color of a rupiah banknote, in the panel and in the bot.
ALTER TABLE workspaces ADD COLUMN color text NOT NULL DEFAULT 'biru'
    CHECK (color IN ('biru', 'ungu', 'cokelat', 'zaitun'));
UPDATE workspaces SET color = 'ungu' WHERE kind = 'personal';

-- +goose Down
ALTER TABLE workspaces DROP COLUMN color;
