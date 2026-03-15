CREATE TABLE IF NOT EXISTS outbox_messages (
    id           TEXT        NOT NULL PRIMARY KEY,
    exchange     TEXT        NOT NULL,
    routing_key  TEXT        NOT NULL,
    payload      BYTEA       NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    retry_count  INTEGER     NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_outbox_messages_pending
    ON outbox_messages(created_at)
    WHERE processed_at IS NULL;
