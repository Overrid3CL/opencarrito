-- Enlaces públicos firmados: acceso sin cuenta a UN recurso de una organización
-- mediante un token opaco, con expiración y revocación (docs/enlaces-publicos.md).
-- Nunca se guarda el token: solo su hash SHA-256 (hex). resource_type + resource_id
-- identifican el recurso sin FK (cada tipo vive en su propia tabla); el resolver
-- registrado para el tipo valida que el recurso sea de la organización.
CREATE TABLE IF NOT EXISTS public_links (
    id            TEXT        PRIMARY KEY,
    org_id        TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    resource_type TEXT        NOT NULL,
    resource_id   TEXT        NOT NULL,
    token_hash    TEXT        NOT NULL,
    created_by    TEXT        REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    expires_at    TIMESTAMPTZ NOT NULL,
    revoked_at    TIMESTAMPTZ,
    last_used_at  TIMESTAMPTZ,
    use_count     INTEGER     NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_public_links_token_hash ON public_links(token_hash);
CREATE INDEX IF NOT EXISTS idx_public_links_resource ON public_links(org_id, resource_type, resource_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_public_links_expires ON public_links(expires_at);
