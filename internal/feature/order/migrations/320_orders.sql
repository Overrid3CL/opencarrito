CREATE TABLE IF NOT EXISTS order_counters (
    org_id      TEXT    NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    livemode    BOOLEAN NOT NULL,
    last_number BIGINT  NOT NULL,
    PRIMARY KEY (org_id, livemode)
);

CREATE TABLE IF NOT EXISTS orders (
    id               TEXT        PRIMARY KEY,
    org_id           TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    livemode         BOOLEAN     NOT NULL,
    number           BIGINT      NOT NULL,
    token_hash       TEXT        NOT NULL UNIQUE,
    status           TEXT        NOT NULL
                     CHECK (status IN ('pending_payment', 'paid', 'expired', 'cancelled')),
    currency         TEXT        NOT NULL DEFAULT 'CLP' CHECK (currency = 'CLP'),
    subtotal         BIGINT      NOT NULL CHECK (subtotal >= 0),
    shipping_total   BIGINT      NOT NULL CHECK (shipping_total >= 0),
    total            BIGINT      NOT NULL CHECK (total = subtotal + shipping_total),
    tax_included     BIGINT      NOT NULL CHECK (tax_included >= 0),
    customer_email   TEXT        NOT NULL,
    customer_name    TEXT        NOT NULL,
    customer_phone   TEXT        NOT NULL DEFAULT '',
    customer_rut     TEXT        NOT NULL DEFAULT '',
    shipping_method  TEXT        NOT NULL CHECK (shipping_method IN ('delivery', 'pickup')),
    shipping_address JSONB,
    origin_host      TEXT        NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL,
    expires_at       TIMESTAMPTZ NOT NULL,
    paid_at          TIMESTAMPTZ,
    needs_review     BOOLEAN     NOT NULL DEFAULT FALSE,
    review_reason    TEXT        NOT NULL DEFAULT '',
    UNIQUE (org_id, livemode, number)
);

CREATE INDEX IF NOT EXISTS idx_orders_org_created ON orders(org_id, livemode, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_expiring ON orders(expires_at) WHERE status = 'pending_payment';

CREATE TABLE IF NOT EXISTS order_items (
    id         TEXT    PRIMARY KEY,
    org_id     TEXT    NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    order_id   TEXT    NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    product_id TEXT    NOT NULL,
    name       TEXT    NOT NULL,
    unit_price BIGINT  NOT NULL CHECK (unit_price >= 0),
    quantity   INTEGER NOT NULL CHECK (quantity BETWEEN 1 AND 999),
    total      BIGINT  NOT NULL CHECK (total = unit_price * quantity),
    url        TEXT    NOT NULL DEFAULT '',
    image_url  TEXT    NOT NULL DEFAULT '',
    UNIQUE (order_id, position)
);
