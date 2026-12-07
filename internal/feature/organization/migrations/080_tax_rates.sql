CREATE TABLE IF NOT EXISTS tax_rates (
    id TEXT PRIMARY KEY,
    org_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    percent NUMERIC(5, 2) NOT NULL DEFAULT 0,
    is_default BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_tax_rates_org_name ON tax_rates (org_id, lower(name));
CREATE UNIQUE INDEX IF NOT EXISTS idx_tax_rates_org_default ON tax_rates (org_id) WHERE is_default = true;

UPDATE client_locations SET tax_rate_id = NULL
WHERE tax_rate_id IS NOT NULL AND tax_rate_id != ''
  AND tax_rate_id NOT IN (SELECT id FROM tax_rates);

ALTER TABLE client_locations DROP CONSTRAINT IF EXISTS fk_client_locations_tax_rate;
ALTER TABLE client_locations ADD CONSTRAINT fk_client_locations_tax_rate
    FOREIGN KEY (tax_rate_id) REFERENCES tax_rates(id) ON DELETE SET NULL;
