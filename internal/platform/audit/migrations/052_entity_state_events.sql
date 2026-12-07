CREATE TABLE IF NOT EXISTS entity_state_events (
    id TEXT PRIMARY KEY,
    org_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('unit_of_work', 'subject')),
    entity_id TEXT NOT NULL,
    from_state TEXT,
    to_state TEXT NOT NULL,
    actor_user_id TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    snapshot TEXT NOT NULL CHECK (snapshot::jsonb IS NOT NULL),
    occurred_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_entity_state_events_lookup
    ON entity_state_events(org_id, entity_type, entity_id);
