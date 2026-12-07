CREATE TABLE IF NOT EXISTS client_locations (
    id TEXT PRIMARY KEY,
    client_id TEXT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    org_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    service_address TEXT NOT NULL DEFAULT '{}'
        CHECK (service_address::jsonb IS NOT NULL),
    tax_rate_id TEXT,
    billing_same_as_service INTEGER NOT NULL DEFAULT 1,
    billing_address TEXT NOT NULL DEFAULT '{}'
        CHECK (billing_address::jsonb IS NOT NULL),
    access_notes TEXT NOT NULL DEFAULT '',
    internal_notes TEXT NOT NULL DEFAULT '',
    custom_data TEXT NOT NULL DEFAULT '{}'
        CHECK (custom_data::jsonb IS NOT NULL),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_client_locations_client ON client_locations(client_id);
CREATE INDEX IF NOT EXISTS idx_client_locations_org ON client_locations(org_id);
