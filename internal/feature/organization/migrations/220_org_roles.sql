-- RBAC por organización (paso 2): roles de sistema y roles personalizados.
--
-- org_roles: un rol pertenece SIEMPRE a una organización; (organization_id, slug)
-- es único. Cada organización tiene 3 roles de SISTEMA (owner, admin, member),
-- sembrados por la migración 222 (organizaciones existentes) y por el trigger de
-- la 223 (organizaciones nuevas). Los roles de sistema NO guardan filas en
-- org_role_permissions: su conjunto se resuelve en código
-- (internal/platform/permission/legacy.go), de modo que una clave nueva queda
-- decidida en un solo sitio y la tabla nunca se desactualiza.
--
-- base_role es el PUENTE con organization_members.role ('owner'|'admin'|'member'),
-- del que dependen la jerarquía (solo un owner toca a owners/admins), la guardia
-- del último owner y admin_emails. Un rol personalizado solo puede apoyarse en
-- 'admin' o 'member' (lo valida el servicio); 'owner' es exclusivo del rol de sistema.
CREATE TABLE IF NOT EXISTS org_roles (
    id              TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    slug            TEXT NOT NULL,
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    base_role       TEXT NOT NULL CHECK (base_role IN ('owner','admin','member')),
    is_system       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (organization_id, slug),
    -- Destino de las FK compuestas: garantiza que quien referencia un rol
    -- pertenece a su misma organización.
    UNIQUE (id, organization_id)
);

CREATE INDEX IF NOT EXISTS idx_org_roles_org ON org_roles(organization_id);

-- Permisos concedidos a un rol personalizado, una fila por clave. Lleva su propio
-- organization_id (redundante con el del rol, pero verificado por la FK compuesta)
-- para cumplir el guard de esquema multi-tenant y poder filtrar por organización.
CREATE TABLE IF NOT EXISTS org_role_permissions (
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    role_id         TEXT NOT NULL,
    permission_key  TEXT NOT NULL,
    PRIMARY KEY (role_id, permission_key),
    FOREIGN KEY (role_id, organization_id) REFERENCES org_roles(id, organization_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_org_role_permissions_org ON org_role_permissions(organization_id);
