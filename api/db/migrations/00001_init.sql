-- +goose Up

-- People who can log in to the web panel. Only admins create them.
CREATE TABLE users (
    id            text PRIMARY KEY,
    name          text NOT NULL,
    email         text UNIQUE,              -- lower case
    phone         text UNIQUE,              -- digits only, with country code: 62812...
    password_hash text NOT NULL,
    is_admin      boolean NOT NULL DEFAULT false,
    active        boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL,
    CHECK (email IS NOT NULL OR phone IS NOT NULL)
);

CREATE TABLE sessions (
    token_hash text PRIMARY KEY,            -- sha256 of the cookie value
    user_id    text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL
);
CREATE INDEX sessions_user ON sessions (user_id);

-- A workspace is one ledger: a person's own money, or a shop's.
CREATE TABLE workspaces (
    id              text PRIMARY KEY,
    name            text NOT NULL,
    kind            text NOT NULL CHECK (kind IN ('personal', 'merchant')),
    timezone        text NOT NULL DEFAULT 'Asia/Jakarta',
    daily_doc_limit integer NOT NULL DEFAULT 50 CHECK (daily_doc_limit >= 0),
    created_at      timestamptz NOT NULL
);

CREATE TABLE members (
    workspace_id text NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    user_id      text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL,
    PRIMARY KEY (workspace_id, user_id)
);
CREATE INDEX members_user ON members (user_id);

-- The bot whitelist. The bot answers only these contacts.
CREATE TABLE contacts (
    id           text PRIMARY KEY,
    channel      text NOT NULL CHECK (channel IN ('whatsapp', 'telegram', 'discord')),
    handle       text NOT NULL,             -- what the admin typed, normalized: 62812..., @name or a numeric id
    external_id  text,                      -- the platform's permanent id, stored at the first message
    user_id      text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    workspace_id text NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE, -- where chat entries go
    label        text NOT NULL DEFAULT '',
    active       boolean NOT NULL DEFAULT true,
    draft        jsonb,                     -- an entry waiting for "income or expense?"
    last_seen_at timestamptz,
    created_at   timestamptz NOT NULL,
    UNIQUE (channel, handle),
    UNIQUE (channel, external_id)
);

-- Who wrote to the bot without being on the whitelist (never answered).
CREATE TABLE unknown_senders (
    channel       text NOT NULL,
    external_id   text NOT NULL,
    handle        text NOT NULL DEFAULT '',
    name          text NOT NULL DEFAULT '',
    message_count integer NOT NULL DEFAULT 1,
    last_seen_at  timestamptz NOT NULL,
    PRIMARY KEY (channel, external_id)
);

-- Message ids already handled, so a repeated webhook never records twice.
CREATE TABLE inbound_messages (
    channel     text NOT NULL,
    message_id  text NOT NULL,
    received_at timestamptz NOT NULL,
    PRIMARY KEY (channel, message_id)
);
CREATE INDEX inbound_messages_received ON inbound_messages (received_at);

-- Uploaded slips, receipts and invoices. Also the OCR work queue.
CREATE TABLE documents (
    id             text PRIMARY KEY,
    code           text NOT NULL,           -- short code for chat replies, like K7Q
    workspace_id   text NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    user_id        text NOT NULL REFERENCES users (id),
    source         text NOT NULL,           -- web, whatsapp, telegram, discord
    chat_id        text NOT NULL DEFAULT '', -- where the bot replies
    status         text NOT NULL CHECK (status IN ('queued', 'processing', 'waiting', 'recorded', 'discarded', 'failed')),
    file_path      text NOT NULL,
    mime           text NOT NULL,
    sha256         text NOT NULL,
    caption        text NOT NULL DEFAULT '',
    provider       text NOT NULL DEFAULT '',
    merchant       text NOT NULL DEFAULT '',
    reference      text NOT NULL DEFAULT '',
    sender         text NOT NULL DEFAULT '',
    receiver       text NOT NULL DEFAULT '',
    amount         bigint,                  -- whole rupiah
    fee            bigint,
    total          bigint,
    doc_date       date,
    needs_review   boolean NOT NULL DEFAULT false,
    review_reasons text[] NOT NULL DEFAULT '{}',
    duplicate_of   text REFERENCES documents (id) ON DELETE SET NULL,
    raw            jsonb,                   -- the OCR answer as received
    error          text NOT NULL DEFAULT '',
    attempts       integer NOT NULL DEFAULT 0,
    run_after      timestamptz NOT NULL,
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL
);
CREATE INDEX documents_list ON documents (workspace_id, created_at DESC, id DESC);
CREATE INDEX documents_queue ON documents (run_after) WHERE status IN ('queued', 'processing');
CREATE INDEX documents_sha ON documents (workspace_id, sha256);
CREATE INDEX documents_reference ON documents (workspace_id, reference) WHERE reference <> '';

CREATE TABLE document_items (
    document_id text NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    position    integer NOT NULL,
    name        text NOT NULL,
    qty         integer,
    price       bigint,                     -- of the whole line, not of one unit
    PRIMARY KEY (document_id, position)
);

CREATE TABLE transactions (
    id           text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    user_id      text NOT NULL REFERENCES users (id),
    kind         text NOT NULL CHECK (kind IN ('income', 'expense')),
    amount       bigint NOT NULL CHECK (amount > 0), -- whole rupiah
    category     text NOT NULL,
    description  text NOT NULL DEFAULT '',
    occurred_on  date NOT NULL,             -- in the workspace's time zone
    source       text NOT NULL,
    document_id  text UNIQUE REFERENCES documents (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL,
    updated_at   timestamptz NOT NULL
);
CREATE INDEX transactions_list ON transactions (workspace_id, occurred_on DESC, id DESC);

-- +goose Down
DROP TABLE transactions, document_items, documents, inbound_messages, unknown_senders,
    contacts, members, workspaces, sessions, users;
