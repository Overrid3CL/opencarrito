CREATE TABLE IF NOT EXISTS coupons (
    id           TEXT        PRIMARY KEY,
    org_id       TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    code         TEXT        NOT NULL CHECK (code ~ '^[A-Z0-9_-]{3,40}$'),
    kind         TEXT        NOT NULL CHECK (kind IN ('percent', 'fixed')),
    value        BIGINT      NOT NULL CHECK (value BETWEEN 1 AND 999999999999),
    min_subtotal BIGINT      NOT NULL DEFAULT 0
                 CHECK (min_subtotal BETWEEN 0 AND 999999999999),
    max_uses     INTEGER     CHECK (max_uses >= 1),
    starts_at    TIMESTAMPTZ,
    ends_at      TIMESTAMPTZ,
    enabled      BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL,
    UNIQUE (org_id, code),
    CHECK (kind <> 'percent' OR value <= 100),
    CHECK (starts_at IS NULL OR ends_at IS NULL OR starts_at < ends_at)
);
