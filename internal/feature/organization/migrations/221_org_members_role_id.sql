-- Enlace de miembros e invitaciones con el rol de la organización.
--
-- role_id es NULLABLE a perpetuidad: organization_members.role (string) sigue
-- siendo la fuente de verdad de compatibilidad y el resolver cae al conjunto del
-- rol base cuando role_id es NULL. La FK compuesta impide apuntar a un rol de
-- OTRA organización (con role_id NULL no se evalúa).
ALTER TABLE organization_members ADD COLUMN IF NOT EXISTS role_id TEXT;
ALTER TABLE organization_invitations ADD COLUMN IF NOT EXISTS role_id TEXT;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_org_members_role') THEN
        ALTER TABLE organization_members
            ADD CONSTRAINT fk_org_members_role FOREIGN KEY (role_id, organization_id)
            REFERENCES org_roles(id, organization_id);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_org_invitations_role') THEN
        ALTER TABLE organization_invitations
            ADD CONSTRAINT fk_org_invitations_role FOREIGN KEY (role_id, organization_id)
            REFERENCES org_roles(id, organization_id);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_org_members_role ON organization_members(role_id);
CREATE INDEX IF NOT EXISTS idx_org_invitations_role ON organization_invitations(role_id);
