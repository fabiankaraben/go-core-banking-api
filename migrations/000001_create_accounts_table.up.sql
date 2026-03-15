CREATE TABLE IF NOT EXISTS accounts (
    id            TEXT          NOT NULL PRIMARY KEY,
    customer_ref  TEXT          NOT NULL,
    balance       NUMERIC(19,4) NOT NULL DEFAULT 0,
    currency      TEXT          NOT NULL,
    status        TEXT          NOT NULL DEFAULT 'ACTIVE',
    version       INTEGER       NOT NULL DEFAULT 1,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_accounts_customer_ref ON accounts(customer_ref);
