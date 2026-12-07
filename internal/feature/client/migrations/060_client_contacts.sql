CREATE TABLE IF NOT EXISTS client_contacts (
    id TEXT PRIMARY KEY,
    client_id TEXT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    org_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    client_location_id TEXT REFERENCES client_locations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    is_billing_contact INTEGER NOT NULL DEFAULT 0,
    custom_data TEXT NOT NULL DEFAULT '{}'
        CHECK (custom_data::jsonb IS NOT NULL),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_client_contacts_client ON client_contacts(client_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_client_contacts_one_billing
    ON client_contacts(client_id)
    WHERE is_billing_contact = 1;
