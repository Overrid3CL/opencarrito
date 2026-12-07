-- Backfill del RBAC para las organizaciones ya existentes. Idempotente
-- (ON CONFLICT DO NOTHING / WHERE role_id IS NULL): se puede repetir sin duplicar
-- roles ni pisar asignaciones hechas después desde la UI.

-- 1. Roles de sistema, uno de cada por organización.
INSERT INTO org_roles (id, organization_id, slug, name, description, base_role, is_system)
SELECT gen_random_uuid()::text, o.id, seed.slug, seed.name, seed.description, seed.base_role, TRUE
FROM organizations o
CROSS JOIN (VALUES
    ('owner',  'Propietario',   'Acceso total, incluida la facturación y la eliminación de la organización.', 'owner'),
    ('admin',  'Administrador', 'Gestiona la organización y el equipo; no elimina la organización ni cambia el plan.', 'admin'),
    ('member', 'Miembro',       'Acceso básico: trabaja con los clientes.', 'member')
) AS seed(slug, name, description, base_role)
ON CONFLICT (organization_id, slug) DO NOTHING;

-- 2. Enlazar miembros e invitaciones con el rol de sistema equivalente a su
-- string legacy ('owner' -> owner, 'admin' -> admin, cualquier otro -> member).
UPDATE organization_members m
SET role_id = r.id
FROM org_roles r
WHERE r.organization_id = m.organization_id
  AND r.is_system
  AND r.slug = CASE m.role WHEN 'owner' THEN 'owner' WHEN 'admin' THEN 'admin' ELSE 'member' END
  AND m.role_id IS NULL;

UPDATE organization_invitations i
SET role_id = r.id
FROM org_roles r
WHERE r.organization_id = i.organization_id
  AND r.is_system
  AND r.slug = CASE i.role WHEN 'owner' THEN 'owner' WHEN 'admin' THEN 'admin' ELSE 'member' END
  AND i.role_id IS NULL;
