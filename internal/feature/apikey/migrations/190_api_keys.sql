-- API keys de la API pública (/api/v1), una por credencial, siempre de una organización.
-- Nunca se guarda la clave: solo su hash SHA-256 (hex) y un prefijo visible para
-- identificarla en la UI. scope: 'read' (solo GET) o 'read_write'.
CREATE TABLE IF NOT EXISTS api_keys (
    id           TEXT        PRIMARY KEY,
    org_id       TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name         TEXT        NOT NULL,
    prefix       TEXT        NOT NULL,
    key_hash     TEXT        NOT NULL,
    scope        TEXT        NOT NULL CHECK (scope IN ('read', 'read_write')),
    created_by   TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at   TIMESTAMPTZ NOT NULL,
    last_used_at TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ,
    revoked_at   TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_api_keys_key_hash ON api_keys(key_hash);
CREATE INDEX IF NOT EXISTS idx_api_keys_org ON api_keys(org_id, created_at DESC);
