ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS coupon_id   TEXT REFERENCES coupons(id),
    ADD COLUMN IF NOT EXISTS coupon_code TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_orders_coupon
    ON orders(org_id, coupon_id) WHERE coupon_id IS NOT NULL;

ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_coupon_check;
ALTER TABLE orders ADD CONSTRAINT orders_coupon_check
    CHECK (discount_total = 0 OR coupon_id IS NOT NULL);
