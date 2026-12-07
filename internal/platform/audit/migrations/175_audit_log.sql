-- Registro de auditoría por organización (acciones administrativas visibles para
-- los admins del tenant). Distinto de auth_events (autenticación, por usuario) y de
-- entity_state_events (transiciones de estado de entidades).
CREATE TABLE IF NOT EXISTS audit_log (
    id TEXT PRIMARY KEY,
    org_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    -- Quién actuó: un usuario, una API key o el sistema. actor_id no tiene FK a
    -- propósito: el registro debe sobrevivir al borrado del usuario o de la key.
    actor_type TEXT NOT NULL DEFAULT 'user' CHECK (actor_type IN ('user', 'api_key', 'system')),
    actor_id TEXT NOT NULL DEFAULT '',
    -- Email (usuario) o nombre (API key) "congelado" al momento del evento.
    actor_label TEXT NOT NULL DEFAULT '',
    -- Admin de plataforma que actuaba como el usuario (impersonación de soporte).
    impersonator_id TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL DEFAULT '',
    entity_id TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    ip_address TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_log_org_time ON audit_log(org_id, occurred_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_audit_log_org_action ON audit_log(org_id, action, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_log_org_actor ON audit_log(org_id, actor_id, occurred_at DESC);
-- Limpieza por retención (transversal a organizaciones).
CREATE INDEX IF NOT EXISTS idx_audit_log_occurred ON audit_log(occurred_at);
