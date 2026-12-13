ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS invoice JSONB;

CREATE INDEX IF NOT EXISTS idx_orders_invoice
    ON orders(org_id, livemode, created_at DESC) WHERE invoice IS NOT NULL;
