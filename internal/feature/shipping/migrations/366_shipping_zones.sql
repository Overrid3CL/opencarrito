CREATE TABLE IF NOT EXISTS shipping_zones (
    id         TEXT        PRIMARY KEY,
    org_id     TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (org_id, name)
);

CREATE TABLE IF NOT EXISTS shipping_zone_areas (
    org_id      TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    zone_id     TEXT NOT NULL REFERENCES shipping_zones(id) ON DELETE CASCADE,
    region      TEXT NOT NULL,
    comuna_code TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (org_id, region, comuna_code)
);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_areas_zone ON shipping_zone_areas(zone_id);

CREATE TABLE IF NOT EXISTS shipping_zone_rates (
    id               TEXT   PRIMARY KEY,
    org_id           TEXT   NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    zone_id          TEXT   NOT NULL REFERENCES shipping_zones(id) ON DELETE CASCADE,
    max_weight_grams BIGINT CHECK (max_weight_grams BETWEEN 0 AND 100000000000),
    price            BIGINT NOT NULL CHECK (price BETWEEN 0 AND 999999999999)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_shipping_zone_rates_tier
    ON shipping_zone_rates(zone_id, COALESCE(max_weight_grams, -1));
