-- Mantiene el RBAC consistente en TODOS los caminos de escritura (registro,
-- onboarding, CLI, seed, single-tenant, SQL directo) sin que cada uno tenga que
-- acordarse:
--
--  1. AFTER INSERT en organizations: siembra los 3 roles de sistema.
--  2. BEFORE INSERT en organization_members: si no trae role_id, lo toma del rol
--     de sistema que corresponde al string role.
--  3. BEFORE UPDATE OF role en organization_members: si el string cambia y role_id
--     no se tocó, lo reapunta al rol de sistema del nuevo string. Una asignación de
--     rol personalizado escribe role y role_id juntos, así que no se pisa.

CREATE OR REPLACE FUNCTION org_roles_seed_system() RETURNS trigger AS $$
BEGIN
    INSERT INTO org_roles (id, organization_id, slug, name, description, base_role, is_system)
    VALUES
        (gen_random_uuid()::text, NEW.id, 'owner',  'Propietario',   'Acceso total, incluida la facturación y la eliminación de la organización.', 'owner',  TRUE),
        (gen_random_uuid()::text, NEW.id, 'admin',  'Administrador', 'Gestiona la organización y el equipo; no elimina la organización ni cambia el plan.', 'admin', TRUE),
        (gen_random_uuid()::text, NEW.id, 'member', 'Miembro',       'Acceso básico: trabaja con los clientes.', 'member', TRUE)
    ON CONFLICT (organization_id, slug) DO NOTHING;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_organizations_seed_roles ON organizations;
CREATE TRIGGER trg_organizations_seed_roles
    AFTER INSERT ON organizations
    FOR EACH ROW EXECUTE FUNCTION org_roles_seed_system();

CREATE OR REPLACE FUNCTION org_members_default_role_id() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.role_id IS NULL THEN
            SELECT id INTO NEW.role_id FROM org_roles
            WHERE organization_id = NEW.organization_id AND is_system AND slug = NEW.role;
        END IF;
    ELSIF NEW.role IS DISTINCT FROM OLD.role AND NEW.role_id IS NOT DISTINCT FROM OLD.role_id THEN
        NEW.role_id := NULL;
        SELECT id INTO NEW.role_id FROM org_roles
        WHERE organization_id = NEW.organization_id AND is_system AND slug = NEW.role;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_org_members_default_role_id ON organization_members;
CREATE TRIGGER trg_org_members_default_role_id
    BEFORE INSERT OR UPDATE OF role ON organization_members
    FOR EACH ROW EXECUTE FUNCTION org_members_default_role_id();
