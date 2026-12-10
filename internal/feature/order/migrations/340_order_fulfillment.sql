ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS fulfillment_status TEXT NOT NULL DEFAULT 'unfulfilled'
        CHECK (fulfillment_status IN ('unfulfilled', 'fulfilled')),
    ADD COLUMN IF NOT EXISTS fulfilled_at     TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS tracking_carrier TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS tracking_number  TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS tracking_url     TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS cancelled_at     TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancel_reason    TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_orders_to_fulfill
    ON orders(org_id, livemode, created_at DESC)
    WHERE status = 'paid' AND fulfillment_status = 'unfulfilled';
