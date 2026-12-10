CREATE TABLE IF NOT EXISTS gateway_configs (
    org_id          TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    gateway         TEXT        NOT NULL,
    livemode        BOOLEAN     NOT NULL,
    enabled         BOOLEAN     NOT NULL DEFAULT FALSE,
    credentials_enc BYTEA,
    hint            TEXT        NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (org_id, gateway, livemode)
);
