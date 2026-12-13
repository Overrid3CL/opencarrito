ALTER TABLE stores
    ADD COLUMN IF NOT EXISTS shipping_mode TEXT NOT NULL DEFAULT 'flat'
    CHECK (shipping_mode IN ('flat', 'zones'));
