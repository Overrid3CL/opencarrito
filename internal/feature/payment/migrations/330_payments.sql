CREATE TABLE IF NOT EXISTS payments (
    id              TEXT        PRIMARY KEY,
    org_id          TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    order_id        TEXT        NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    livemode        BOOLEAN     NOT NULL,
    attempt         INTEGER     NOT NULL CHECK (attempt >= 1),
    gateway         TEXT        NOT NULL,
    status          TEXT        NOT NULL
                    CHECK (status IN ('created', 'pending', 'paid', 'failed', 'cancelled', 'expired')),
    amount          BIGINT      NOT NULL CHECK (amount > 0),
    currency        TEXT        NOT NULL DEFAULT 'CLP' CHECK (currency = 'CLP'),
    provider_ref    TEXT,
    redirect_url    TEXT        NOT NULL DEFAULT '',
    return_url      TEXT        NOT NULL,
    failure_reason  TEXT        NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    last_checked_at TIMESTAMPTZ,
    paid_at         TIMESTAMPTZ,
    UNIQUE (order_id, attempt)
);

-- Un solo pago abierto por pedido (ADR-0007, regla 6).
CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_open
    ON payments(order_id) WHERE status IN ('created', 'pending');

CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_provider_ref
    ON payments(org_id, gateway, livemode, provider_ref) WHERE provider_ref IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_payments_to_check
    ON payments(last_checked_at NULLS FIRST) WHERE status IN ('created', 'pending');

CREATE INDEX IF NOT EXISTS idx_payments_order ON payments(org_id, order_id, attempt DESC);

CREATE TABLE IF NOT EXISTS payment_events (
    id              TEXT        PRIMARY KEY,
    org_id          TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    payment_id      TEXT        NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
    source          TEXT        NOT NULL CHECK (source IN ('create', 'webhook', 'return', 'job')),
    kind            TEXT        NOT NULL CHECK (kind IN ('created', 'transition', 'review')),
    from_status     TEXT        NOT NULL DEFAULT '',
    to_status       TEXT        NOT NULL DEFAULT '',
    provider_status TEXT        NOT NULL DEFAULT '',
    detail          JSONB       NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_payment_events_payment ON payment_events(payment_id, created_at);
