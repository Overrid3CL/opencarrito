CREATE TABLE IF NOT EXISTS webhook_endpoints (
    org_id     TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    livemode   BOOLEAN     NOT NULL,
    url        TEXT        NOT NULL,
    enabled    BOOLEAN     NOT NULL DEFAULT FALSE,
    secret_enc BYTEA       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (org_id, livemode)
);
