CREATE TABLE IF NOT EXISTS transactions (
    id                     TEXT          NOT NULL PRIMARY KEY,
    source_account_id      TEXT          NOT NULL REFERENCES accounts(id),
    destination_account_id TEXT          NOT NULL REFERENCES accounts(id),
    amount                 NUMERIC(19,4) NOT NULL,
    currency               TEXT          NOT NULL,
    status                 TEXT          NOT NULL,
    idempotency_key        TEXT          NOT NULL UNIQUE,
    created_at             TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_transactions_source_account      ON transactions(source_account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_destination_account ON transactions(destination_account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_idempotency_key     ON transactions(idempotency_key);
