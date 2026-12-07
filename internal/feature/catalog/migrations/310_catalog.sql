CREATE TABLE IF NOT EXISTS catalog_products (
    org_id       TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    product_id   TEXT        NOT NULL,
    name         TEXT        NOT NULL,
    price        BIGINT      NOT NULL CHECK (price BETWEEN 1 AND 999999999999),
    currency     TEXT        NOT NULL DEFAULT 'CLP' CHECK (currency = 'CLP'),
    url          TEXT        NOT NULL DEFAULT '',
    image_url    TEXT        NOT NULL DEFAULT '',
    description  TEXT        NOT NULL DEFAULT '',
    max_quantity INTEGER     CHECK (max_quantity IS NULL OR max_quantity BETWEEN 1 AND 999),
    archived_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (org_id, product_id)
);

CREATE TABLE IF NOT EXISTS catalog_syncs (
    id             TEXT        PRIMARY KEY,
    org_id         TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    api_key_id     TEXT,
    created_count  INTEGER     NOT NULL,
    updated_count  INTEGER     NOT NULL,
    unchanged_count INTEGER    NOT NULL,
    archived_count INTEGER     NOT NULL,
    total_count    INTEGER     NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_catalog_syncs_org ON catalog_syncs(org_id, created_at DESC);
