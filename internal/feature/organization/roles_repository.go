package organization

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// RolesRepository es el acceso a datos de org_roles / org_role_permissions y del
// enlace role_id de miembros e invitaciones. Toda consulta filtra por
// organization_id: un id de rol de otra organización responde ErrRoleNotFound
// igual que uno inexistente.
//
// *postgresRepository lo implementa, y además cumple permission.GrantsReader
// (RoleGrants), que es lo que lee el resolver de permisos.
type RolesRepository interface {
	ListRoles(ctx context.Context, orgID string) ([]Role, error)
	GetRole(ctx context.Context, orgID, roleID string) (Role, error)
	GetRoleBySlug(ctx context.Context, orgID, slug string) (Role, error)
	CountCustomRoles(ctx context.Context, orgID string) (int, error)
	// CreateRole inserta el rol y sus permisos en una transacción.
	CreateRole(ctx context.Context, role Role, grants []string) (Role, error)
	UpdateRole(ctx context.Context, orgID, roleID, name, description string) (Role, error)
	ReplaceRolePermissions(ctx context.Context, orgID, roleID string, keys []string) error
	// RoleGrants lee las claves guardadas de un rol (no resuelve roles de sistema).
	RoleGrants(ctx context.Context, roleID string) ([]string, error)
	// DeleteRole borra un rol personalizado; si tiene miembros los pasa antes a
	// reassignTo (que debe ser de la misma organización). Las invitaciones
	// pendientes del rol pasan también a reassignTo o, sin destino, vuelven al
	// string base.
	DeleteRole(ctx context.Context, orgID, roleID, reassignTo string) error
	CountMembersByRole(ctx context.Context, orgID, roleID string) (int, error)
	MemberUserIDsByRole(ctx context.Context, orgID, roleID string) ([]string, error)
	// SetMemberRole escribe role (base) y role_id del miembro a la vez.
	SetMemberRole(ctx context.Context, orgID, userID string, role Role) error
	SetInvitationRole(ctx context.Context, orgID, invitationID string, role Role) error
}

const roleColumns = `r.id, r.organization_id, r.slug, r.name, r.description, r.base_role, r.is_system, r.created_at, r.updated_at`

func scanRole(s interface{ Scan(dest ...any) error }) (Role, error) {
	var r Role
	if err := s.Scan(&r.ID, &r.OrganizationID, &r.Slug, &r.Name, &r.Description, &r.BaseRole,
		&r.IsSystem, &r.CreatedAt, &r.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Role{}, ErrRoleNotFound
		}
		return Role{}, err
	}
	r.CreatedAt, r.UpdatedAt = r.CreatedAt.UTC(), r.UpdatedAt.UTC()
	return r, nil
}

func (r *postgresRepository) ListRoles(ctx context.Context, orgID string) ([]Role, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+roleColumns+`,
		        (SELECT COUNT(1) FROM organization_members m
		          WHERE m.organization_id = r.organization_id AND m.role_id = r.id)
		 FROM org_roles r
		 WHERE r.organization_id = $1
		 ORDER BY CASE r.slug WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 WHEN 'member' THEN 2 ELSE 3 END,
		          r.is_system DESC, lower(r.name)`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Role
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.OrganizationID, &role.Slug, &role.Name, &role.Description,
			&role.BaseRole, &role.IsSystem, &role.CreatedAt, &role.UpdatedAt, &role.MemberCount); err != nil {
			return nil, err
		}
		role.CreatedAt, role.UpdatedAt = role.CreatedAt.UTC(), role.UpdatedAt.UTC()
		out = append(out, role)
	}
	return out, rows.Err()
}

func (r *postgresRepository) GetRole(ctx context.Context, orgID, roleID string) (Role, error) {
	return scanRole(r.db.QueryRowContext(ctx,
		`SELECT `+roleColumns+` FROM org_roles r WHERE r.organization_id = $1 AND r.id = $2`, orgID, roleID))
}

func (r *postgresRepository) GetRoleBySlug(ctx context.Context, orgID, slug string) (Role, error) {
	return scanRole(r.db.QueryRowContext(ctx,
		`SELECT `+roleColumns+` FROM org_roles r WHERE r.organization_id = $1 AND r.slug = $2`, orgID, slug))
}

func (r *postgresRepository) CountCustomRoles(ctx context.Context, orgID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM org_roles WHERE organization_id = $1 AND NOT is_system`, orgID).Scan(&n)
	return n, err
}

func (r *postgresRepository) CreateRole(ctx context.Context, role Role, grants []string) (Role, error) {
	if role.ID == "" {
		role.ID = uuid.NewString()
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Role{}, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO org_roles (id, organization_id, slug, name, description, base_role, is_system, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, FALSE, $7, $7)`,
		role.ID, role.OrganizationID, role.Slug, role.Name, role.Description, role.BaseRole, now); err != nil {
		if isUniqueViolation(err) {
			return Role{}, ErrRoleSlugTaken
		}
		return Role{}, err
	}
	if err := replaceGrantsTx(ctx, tx, role.OrganizationID, role.ID, grants); err != nil {
		return Role{}, err
	}
	if err := tx.Commit(); err != nil {
		return Role{}, err
	}
	return r.GetRole(ctx, role.OrganizationID, role.ID)
}

func (r *postgresRepository) UpdateRole(ctx context.Context, orgID, roleID, name, description string) (Role, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE org_roles SET name = $3, description = $4, updated_at = $5
		 WHERE organization_id = $1 AND id = $2 AND NOT is_system`,
		orgID, roleID, name, description, time.Now().UTC())
	if err != nil {
		return Role{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Role{}, ErrRoleNotFound
	}
	return r.GetRole(ctx, orgID, roleID)
}

func (r *postgresRepository) ReplaceRolePermissions(ctx context.Context, orgID, roleID string, keys []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var exists bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM org_roles WHERE organization_id = $1 AND id = $2 AND NOT is_system)`,
		orgID, roleID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrRoleNotFound
	}
	if err := replaceGrantsTx(ctx, tx, orgID, roleID, keys); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE org_roles SET updated_at = $3 WHERE organization_id = $1 AND id = $2`,
		orgID, roleID, time.Now().UTC()); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceGrantsTx(ctx context.Context, tx *sql.Tx, orgID, roleID string, keys []string) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM org_role_permissions WHERE organization_id = $1 AND role_id = $2`, orgID, roleID); err != nil {
		return err
	}
	for _, key := range keys {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO org_role_permissions (organization_id, role_id, permission_key)
			 VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, orgID, roleID, key); err != nil {
			return err
		}
	}
	return nil
}

func (r *postgresRepository) RoleGrants(ctx context.Context, roleID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT p.permission_key FROM org_role_permissions p
		 JOIN org_roles r ON r.id = p.role_id AND r.organization_id = p.organization_id
		 WHERE p.role_id = $1 AND NOT r.is_system
		 ORDER BY p.permission_key`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []string{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (r *postgresRepository) DeleteRole(ctx context.Context, orgID, roleID, reassignTo string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var isSystem bool
	if err := tx.QueryRowContext(ctx,
		`SELECT is_system FROM org_roles WHERE organization_id = $1 AND id = $2 FOR UPDATE`,
		orgID, roleID).Scan(&isSystem); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRoleNotFound
		}
		return err
	}
	if isSystem {
		return ErrSystemRole
	}
	if reassignTo != "" {
		var base string
		if err := tx.QueryRowContext(ctx,
			`SELECT base_role FROM org_roles WHERE organization_id = $1 AND id = $2`,
			orgID, reassignTo).Scan(&base); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrRoleNotFound
			}
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE organization_members SET role_id = $3, role = $4
			 WHERE organization_id = $1 AND role_id = $2`, orgID, roleID, reassignTo, base); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE organization_invitations SET role_id = $3, role = $4
			 WHERE organization_id = $1 AND role_id = $2`, orgID, roleID, reassignTo, base); err != nil {
			return err
		}
	} else {
		var held int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(1) FROM organization_members WHERE organization_id = $1 AND role_id = $2`,
			orgID, roleID).Scan(&held); err != nil {
			return err
		}
		if held > 0 {
			return ErrRoleInUse
		}
		// Sin destino, las invitaciones pendientes vuelven al rol de sistema de su string base.
		if _, err := tx.ExecContext(ctx,
			`UPDATE organization_invitations i
			 SET role_id = (SELECT s.id FROM org_roles s
			                WHERE s.organization_id = i.organization_id AND s.is_system AND s.slug = i.role)
			 WHERE i.organization_id = $1 AND i.role_id = $2`, orgID, roleID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM org_roles WHERE organization_id = $1 AND id = $2`, orgID, roleID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *postgresRepository) CountMembersByRole(ctx context.Context, orgID, roleID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM organization_members WHERE organization_id = $1 AND role_id = $2`,
		orgID, roleID).Scan(&n)
	return n, err
}

func (r *postgresRepository) MemberUserIDsByRole(ctx context.Context, orgID, roleID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT user_id FROM organization_members WHERE organization_id = $1 AND role_id = $2`, orgID, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, rows.Err()
}

func (r *postgresRepository) SetMemberRole(ctx context.Context, orgID, userID string, role Role) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE organization_members SET role = $3, role_id = $4
		 WHERE organization_id = $1 AND user_id = $2
		   AND EXISTS (SELECT 1 FROM org_roles WHERE organization_id = $1 AND id = $4)`,
		orgID, userID, role.BaseRole, role.ID)
	return requireAffected(res, err)
}

func (r *postgresRepository) SetInvitationRole(ctx context.Context, orgID, invitationID string, role Role) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE organization_invitations SET role = $3, role_id = $4
		 WHERE organization_id = $1 AND id = $2
		   AND EXISTS (SELECT 1 FROM org_roles WHERE organization_id = $1 AND id = $4)`,
		orgID, invitationID, role.BaseRole, role.ID)
	return requireAffected(res, err)
}

// isUniqueViolation detecta el código 23505 de PostgreSQL sin acoplarse al driver.
func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "23505")
}
