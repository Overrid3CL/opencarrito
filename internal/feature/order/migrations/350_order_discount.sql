ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS discount_total BIGINT NOT NULL DEFAULT 0;

ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_check;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_totals_check;
ALTER TABLE orders ADD CONSTRAINT orders_totals_check CHECK (
    discount_total BETWEEN 0 AND subtotal
    AND total = subtotal - discount_total + shipping_total
    AND total >= 1
);
