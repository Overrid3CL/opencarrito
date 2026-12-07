CREATE TABLE IF NOT EXISTS clients (
    id TEXT PRIMARY KEY,
    org_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    client_type TEXT NOT NULL CHECK (client_type IN ('persona_natural', 'empresa')),
    name TEXT NOT NULL,
    legal_name TEXT NOT NULL DEFAULT '',
    tax_id TEXT NOT NULL DEFAULT '',
    primary_address TEXT NOT NULL DEFAULT '{}'
        CHECK (primary_address::jsonb IS NOT NULL),
    internal_notes TEXT NOT NULL DEFAULT '',
    source_id TEXT REFERENCES client_lead_sources(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
    primary_contact_name TEXT NOT NULL DEFAULT '',
    primary_contact_phone TEXT NOT NULL DEFAULT '',
    primary_contact_email TEXT NOT NULL DEFAULT '',
    primary_contact_role TEXT NOT NULL DEFAULT '',
    custom_data TEXT NOT NULL DEFAULT '{}'
        CHECK (custom_data::jsonb IS NOT NULL),
    created_by TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_clients_org_id ON clients(org_id);
CREATE INDEX IF NOT EXISTS idx_clients_org_status ON clients(org_id, status);
CREATE INDEX IF NOT EXISTS idx_clients_org_name ON clients(org_id, lower(name));
CREATE INDEX IF NOT EXISTS idx_clients_org_tax_id ON clients(org_id, tax_id);
CREATE INDEX IF NOT EXISTS idx_clients_org_primary_email ON clients(org_id, lower(primary_contact_email));
