CREATE TABLE IF NOT EXISTS stores (
    org_id              TEXT        PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    public_name         TEXT        NOT NULL,
    notification_email  TEXT        NOT NULL DEFAULT '',
    currency            TEXT        NOT NULL DEFAULT 'CLP' CHECK (currency = 'CLP'),
    delivery_enabled    BOOLEAN     NOT NULL DEFAULT TRUE,
    shipping_flat_cost  BIGINT      NOT NULL DEFAULT 0
                        CHECK (shipping_flat_cost BETWEEN 0 AND 999999999999),
    pickup_enabled      BOOLEAN     NOT NULL DEFAULT FALSE,
    pickup_instructions TEXT        NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL,
    updated_at          TIMESTAMPTZ NOT NULL,
    CHECK (delivery_enabled OR pickup_enabled)
);

CREATE TABLE IF NOT EXISTS store_domains (
    id         TEXT        PRIMARY KEY,
    org_id     TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    host       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (org_id, host)
);

CREATE TABLE IF NOT EXISTS store_publishable_keys (
    id         TEXT        PRIMARY KEY,
    org_id     TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    livemode   BOOLEAN     NOT NULL,
    key        TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_store_publishable_keys_active
    ON store_publishable_keys(org_id, livemode) WHERE revoked_at IS NULL;
