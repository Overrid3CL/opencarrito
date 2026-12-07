package organization

import (
	"context"
	"errors"
	"log/slog"
	"sort"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

// Garantías anti-escalada de privilegios (todas se comprueban en el servicio, no
// solo en la ruta; el actor es el OrgMember resuelto de la petición):
//
//  1. Hace falta team.manage para cualquier operación de este archivo.
//  2. Un no-owner solo concede (a un rol, a un miembro o en una invitación)
//     permisos que él mismo tiene: el conjunto del rol destino debe ser subconjunto
//     del suyo (ErrPrivilegeEscalation). Tampoco edita un rol que contiene permisos
//     que no tiene, porque no podría conservarlos al guardar.
//  3. Nadie edita ni borra el rol que él mismo tiene (ErrOwnRole) ni cambia su
//     propia membresía (ErrSelfTarget).
//  4. El rol owner es intocable (ErrOwnerImmutable) y nunca se asigna desde aquí;
//     los roles de sistema no se editan ni se borran (ErrSystemRole).
//  5. Las claves OwnerOnly nunca se guardan en un rol personalizado
//     (ErrOwnerOnlyPermission) y las claves se validan contra el registro.
//  6. Crear o asignar un rol con base 'admin' exige ser owner o admin (los roles
//     con base admin heredan la jerarquía de AC-06 sobre owners y admins), y solo
//     un owner modifica a owners o administradores (ErrForbiddenRole).

// SetRoles instala el repositorio de roles. cmd/api y los tests lo cablean; sin él
// las operaciones de roles responden ErrRoleNotFound / error de configuración.
func (s *Service) SetRoles(r RolesRepository) { s.roles = r }

// SetGrants instala la caché de permisos del proceso (la misma que leen los
// middlewares) para invalidarla al editar o borrar un rol.
func (s *Service) SetGrants(cg *permission.CachedGrants) { s.grants = cg }

var errRolesUnavailable = errors.New("roles repository not configured")

func (s *Service) rolesRepo() (RolesRepository, error) {
	if s.roles == nil {
		return nil, errRolesUnavailable
	}
	return s.roles, nil
}

func (s *Service) invalidateRole(roleID string) {
	if s.grants != nil {
		s.grants.InvalidateRole(roleID)
	}
}

// RoleMatrixView es todo lo que necesita la pantalla de un rol.
type RoleMatrixView struct {
	Role    Role
	Catalog []permission.Group
	Granted []string
	// ReadOnly es true para roles de sistema (su conjunto vive en código).
	ReadOnly bool
}

func isOwnerActor(actor orgctx.OrgMember) bool { return actor.Role == BaseRoleOwner }

func canManageRoles(actor orgctx.OrgMember) bool {
	return permission.MemberCan(actor, PermTeamManage)
}

// canGrantBase indica si el actor puede crear/asignar roles con ese rol base.
func canGrantBase(actor orgctx.OrgMember, base string) bool {
	if base != BaseRoleAdmin {
		return true
	}
	return actor.Role == BaseRoleOwner || actor.Role == BaseRoleAdmin
}

// roleGrantSet resuelve el conjunto efectivo de un rol: owner = todo, roles de
// sistema = su conjunto en código, personalizados = filas guardadas sin claves
// OwnerOnly (igual que hace el resolver de permisos).
func (s *Service) roleGrantSet(ctx context.Context, role Role) (permission.Set, error) {
	switch {
	case role.IsOwner():
		return permission.AllKnown(), nil
	case role.IsSystem:
		return permission.LegacySetForRole(role.BaseRole), nil
	}
	repo, err := s.rolesRepo()
	if err != nil {
		return nil, err
	}
	keys, err := repo.RoleGrants(ctx, role.ID)
	if err != nil {
		return nil, err
	}
	set := permission.NewSet(keys...)
	for key := range set {
		if permission.OwnerOnly(key) {
			delete(set, key)
		}
	}
	return set, nil
}

// requireCovers falla con ErrPrivilegeEscalation si el actor (no owner) no tiene
// todas las claves de grants.
func requireCovers(actor orgctx.OrgMember, grants permission.Set) error {
	if isOwnerActor(actor) {
		return nil
	}
	mine := permission.SetOf(actor)
	for key := range grants {
		if !mine.Has(key) {
			return ErrPrivilegeEscalation
		}
	}
	return nil
}

// ── Lecturas ──────────────────────────────────────────────────────────────────

// ListRoles lista los roles de la organización con su número de miembros. Quien
// puede ver el equipo (o gestionarlo) puede ver los roles; la ruta ya lo exige.
func (s *Service) ListRoles(ctx context.Context, orgID string) ([]Role, error) {
	repo, err := s.rolesRepo()
	if err != nil {
		return nil, err
	}
	return repo.ListRoles(ctx, orgID)
}

// RoleMatrix carga un rol con el catálogo y las claves que concede. El owner
// reporta TODO el registro y los roles de sistema su conjunto en código.
func (s *Service) RoleMatrix(ctx context.Context, orgID, roleID string) (RoleMatrixView, error) {
	repo, err := s.rolesRepo()
	if err != nil {
		return RoleMatrixView{}, err
	}
	role, err := repo.GetRole(ctx, orgID, strings.TrimSpace(roleID))
	if err != nil {
		return RoleMatrixView{}, err
	}
	set, err := s.roleGrantSet(ctx, role)
	if err != nil {
		return RoleMatrixView{}, err
	}
	granted := set.Keys()
	sort.Strings(granted)
	return RoleMatrixView{Role: role, Catalog: permission.Catalog(), Granted: granted, ReadOnly: role.IsSystem}, nil
}

// ── Escrituras de roles ───────────────────────────────────────────────────────

// sanitizeRoleKeys recorta, deduplica y ordena las claves. Rechaza claves no
// registradas (ErrUnknownPermission) y claves OwnerOnly (ErrOwnerOnlyPermission).
func sanitizeRoleKeys(keys []string) ([]string, error) {
	seen := make(map[string]struct{}, len(keys))
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if !permission.Known(key) {
			return nil, ErrUnknownPermission
		}
		if permission.OwnerOnly(key) {
			return nil, ErrOwnerOnlyPermission
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	sort.Strings(out)
	return out, nil
}

func validateRoleText(name, description string) (string, string, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if name == "" {
		return "", "", ErrRoleNameRequired
	}
	if len([]rune(name)) > maxRoleNameLen {
		return "", "", ErrRoleNameTooLong
	}
	if len([]rune(description)) > maxRoleDescriptionLen {
		description = string([]rune(description)[:maxRoleDescriptionLen])
	}
	return name, description, nil
}

// CreateRole crea un rol personalizado en la organización del actor.
func (s *Service) CreateRole(ctx context.Context, actor orgctx.OrgMember, in CreateRoleInput) (Role, error) {
	repo, err := s.rolesRepo()
	if err != nil {
		return Role{}, err
	}
	if !canManageRoles(actor) {
		return Role{}, ErrRolesForbidden
	}
	name, description, err := validateRoleText(in.Name, in.Description)
	if err != nil {
		return Role{}, err
	}
	base := strings.ToLower(strings.TrimSpace(in.BaseRole))
	if base == "" {
		base = BaseRoleMember
	}
	if base == BaseRoleOwner {
		return Role{}, ErrOwnerImmutable
	}
	if base != BaseRoleAdmin && base != BaseRoleMember {
		return Role{}, ErrInvalidBaseRole
	}
	if !canGrantBase(actor, base) {
		return Role{}, ErrForbiddenRole
	}
	slug := roleSlugFromName(name)
	if !validRoleSlug(slug) || isReservedRoleSlug(slug) {
		return Role{}, ErrInvalidRoleSlug
	}
	if _, err := repo.GetRoleBySlug(ctx, actor.OrgID, slug); err == nil {
		return Role{}, ErrRoleSlugTaken
	} else if !errors.Is(err, ErrRoleNotFound) {
		return Role{}, err
	}
	if n, err := repo.CountCustomRoles(ctx, actor.OrgID); err != nil {
		return Role{}, err
	} else if n >= MaxCustomRoles {
		return Role{}, ErrRoleLimitReached
	}

	explicit, err := sanitizeRoleKeys(in.Permissions)
	if err != nil {
		return Role{}, err
	}
	grants := permission.NewSet(explicit...)
	if src := strings.TrimSpace(in.CopyFromRoleID); src != "" {
		source, err := repo.GetRole(ctx, actor.OrgID, src)
		if err != nil {
			return Role{}, err
		}
		copied, err := s.roleGrantSet(ctx, source)
		if err != nil {
			return Role{}, err
		}
		for key := range copied {
			if !permission.OwnerOnly(key) {
				grants[key] = struct{}{}
			}
		}
	}
	if err := requireCovers(actor, grants); err != nil {
		return Role{}, err
	}
	keys := grants.Keys()
	created, err := repo.CreateRole(ctx, Role{
		OrganizationID: actor.OrgID, Slug: slug, Name: name, Description: description, BaseRole: base,
	}, keys)
	if err != nil {
		return Role{}, err
	}
	s.invalidateRole(created.ID)
	s.audit.Record(ctx, audit.Entry{OrgID: actor.OrgID, Action: audit.ActionRoleCreated,
		EntityType: audit.EntityRole, EntityID: created.ID,
		Metadata: map[string]any{"name": created.Name, "base_role": created.BaseRole, "permissions": keys}})
	return created, nil
}

// editableRole carga un rol y aplica las reglas comunes de edición/borrado.
func (s *Service) editableRole(ctx context.Context, actor orgctx.OrgMember, roleID string) (RolesRepository, Role, error) {
	repo, err := s.rolesRepo()
	if err != nil {
		return nil, Role{}, err
	}
	if !canManageRoles(actor) {
		return nil, Role{}, ErrRolesForbidden
	}
	role, err := repo.GetRole(ctx, actor.OrgID, strings.TrimSpace(roleID))
	if err != nil {
		return nil, Role{}, err
	}
	if role.IsOwner() {
		return nil, Role{}, ErrOwnerImmutable
	}
	if role.IsSystem {
		return nil, Role{}, ErrSystemRole
	}
	if actor.RoleID != "" && actor.RoleID == role.ID {
		return nil, Role{}, ErrOwnRole
	}
	if !canGrantBase(actor, role.BaseRole) {
		return nil, Role{}, ErrForbiddenRole
	}
	return repo, role, nil
}

// UpdateRole renombra un rol personalizado y cambia su descripción.
func (s *Service) UpdateRole(ctx context.Context, actor orgctx.OrgMember, in UpdateRoleInput) (Role, error) {
	repo, role, err := s.editableRole(ctx, actor, in.RoleID)
	if err != nil {
		return Role{}, err
	}
	name, description, err := validateRoleText(in.Name, in.Description)
	if err != nil {
		return Role{}, err
	}
	updated, err := repo.UpdateRole(ctx, actor.OrgID, role.ID, name, description)
	if err != nil {
		return Role{}, err
	}
	s.audit.Record(ctx, audit.Entry{OrgID: actor.OrgID, Action: audit.ActionRoleUpdated,
		EntityType: audit.EntityRole, EntityID: role.ID,
		Metadata: map[string]any{"from": role.Name, "to": updated.Name}})
	s.invalidateNavOfRole(ctx, actor.OrgID, role.ID)
	return updated, nil
}

// SetRolePermissions reemplaza TODA la lista de permisos de un rol personalizado.
func (s *Service) SetRolePermissions(ctx context.Context, actor orgctx.OrgMember, roleID string, keys []string) error {
	repo, role, err := s.editableRole(ctx, actor, roleID)
	if err != nil {
		return err
	}
	clean, err := sanitizeRoleKeys(keys)
	if err != nil {
		return err
	}
	next := permission.NewSet(clean...)
	current, err := s.roleGrantSet(ctx, role)
	if err != nil {
		return err
	}
	// Ni concede lo que no tiene ni edita un rol que lo excede.
	if err := requireCovers(actor, next); err != nil {
		return err
	}
	if err := requireCovers(actor, current); err != nil {
		return err
	}
	if err := repo.ReplaceRolePermissions(ctx, actor.OrgID, role.ID, clean); err != nil {
		return err
	}
	s.invalidateRole(role.ID)
	s.invalidateNavOfRole(ctx, actor.OrgID, role.ID)
	var granted, revoked []string
	for _, k := range clean {
		if !current.Has(k) {
			granted = append(granted, k)
		}
	}
	for _, k := range current.Keys() {
		if !next.Has(k) {
			revoked = append(revoked, k)
		}
	}
	s.audit.Record(ctx, audit.Entry{OrgID: actor.OrgID, Action: audit.ActionRolePermissionsChanged,
		EntityType: audit.EntityRole, EntityID: role.ID,
		Metadata: map[string]any{"name": role.Name, "granted": granted, "revoked": revoked, "total": len(clean)}})
	return nil
}

// DeleteRole borra un rol personalizado. Si tiene miembros exige reassignToRoleID,
// otro rol de la misma organización que no sea owner y que el actor pueda conceder.
func (s *Service) DeleteRole(ctx context.Context, actor orgctx.OrgMember, roleID, reassignToRoleID string) error {
	repo, role, err := s.editableRole(ctx, actor, roleID)
	if err != nil {
		return err
	}
	held, err := repo.CountMembersByRole(ctx, actor.OrgID, role.ID)
	if err != nil {
		return err
	}
	reassignToRoleID = strings.TrimSpace(reassignToRoleID)
	var moved []string
	if held > 0 {
		if reassignToRoleID == "" || reassignToRoleID == role.ID {
			return ErrRoleInUse
		}
		target, err := repo.GetRole(ctx, actor.OrgID, reassignToRoleID)
		if err != nil {
			return err
		}
		if target.IsOwner() {
			return ErrOwnerImmutable
		}
		if !canGrantBase(actor, target.BaseRole) {
			return ErrForbiddenRole
		}
		targetSet, err := s.roleGrantSet(ctx, target)
		if err != nil {
			return err
		}
		if err := requireCovers(actor, targetSet); err != nil {
			return err
		}
		moved, _ = repo.MemberUserIDsByRole(ctx, actor.OrgID, role.ID)
	} else if reassignToRoleID != "" {
		// Sin miembros, un destino sobrante solo serviría para las invitaciones:
		// se valida igual que arriba para no aceptar ids ajenos.
		target, err := repo.GetRole(ctx, actor.OrgID, reassignToRoleID)
		if err != nil {
			return err
		}
		if target.IsOwner() {
			return ErrOwnerImmutable
		}
		reassignToRoleID = ""
	}
	if err := repo.DeleteRole(ctx, actor.OrgID, role.ID, reassignToRoleID); err != nil {
		return err
	}
	s.invalidateRole(role.ID)
	if reassignToRoleID != "" {
		s.invalidateRole(reassignToRoleID)
	}
	for _, uid := range moved {
		inertia.InvalidateNavCache(uid, actor.OrgID)
	}
	s.audit.Record(ctx, audit.Entry{OrgID: actor.OrgID, Action: audit.ActionRoleDeleted,
		EntityType: audit.EntityRole, EntityID: role.ID,
		Metadata: map[string]any{"name": role.Name, "base_role": role.BaseRole, "members_moved": len(moved)}})
	return nil
}

func (s *Service) invalidateNavOfRole(ctx context.Context, orgID, roleID string) {
	if s.roles == nil {
		return
	}
	ids, err := s.roles.MemberUserIDsByRole(ctx, orgID, roleID)
	if err != nil {
		slog.Warn("roles: nav invalidation skipped", "err", err, "org", orgID, "role", roleID)
		return
	}
	for _, id := range ids {
		inertia.InvalidateNavCache(id, orgID)
	}
}

// ── Miembros e invitaciones con rol ───────────────────────────────────────────

// AssignMemberRole mueve a un miembro a otro rol de la misma organización.
//
// Reglas: ver la cabecera del archivo. Además, la guardia del último owner: el
// único owner no se degrada. El texto base (organization_members.role) se
// reescribe con el rol base del rol destino, en la misma sentencia.
func (s *Service) AssignMemberRole(ctx context.Context, actor orgctx.OrgMember, targetUserID, roleID string) error {
	repo, err := s.rolesRepo()
	if err != nil {
		return err
	}
	if !canManageRoles(actor) {
		return ErrRolesForbidden
	}
	targetUserID = strings.TrimSpace(targetUserID)
	if targetUserID == actor.UserID {
		return ErrSelfTarget
	}
	role, err := repo.GetRole(ctx, actor.OrgID, strings.TrimSpace(roleID))
	if err != nil {
		return err
	}
	if role.IsOwner() {
		return ErrOwnerImmutable
	}
	target, err := s.repo.GetMember(ctx, actor.OrgID, targetUserID)
	if err != nil {
		return err
	}
	if !isOwnerActor(actor) && (target.Role == BaseRoleOwner || target.Role == BaseRoleAdmin) {
		return ErrForbiddenRole
	}
	if !canGrantBase(actor, role.BaseRole) {
		return ErrForbiddenRole
	}
	set, err := s.roleGrantSet(ctx, role)
	if err != nil {
		return err
	}
	if err := requireCovers(actor, set); err != nil {
		return err
	}
	if target.Role == BaseRoleOwner {
		n, err := s.repo.CountOwners(ctx, actor.OrgID)
		if err != nil {
			return err
		}
		if n <= 1 {
			return ErrLastOwner
		}
	}
	if err := repo.SetMemberRole(ctx, actor.OrgID, targetUserID, role); err != nil {
		return err
	}
	s.audit.Record(ctx, audit.Entry{OrgID: actor.OrgID, Action: audit.ActionMemberRoleChanged,
		EntityType: audit.EntityMember, EntityID: targetUserID,
		Metadata: map[string]any{"email": target.Email, "from": target.Role, "to": role.Slug,
			"role_id": role.ID, "role_name": role.Name}})
	inertia.InvalidateNavCache(targetUserID, actor.OrgID)
	return nil
}

// InviteMemberWithRole invita con un rol de la organización (de sistema o
// personalizado). El string base del rol queda en la invitación, así que aceptarla
// por un camino que no conozca roles personalizados degrada al rol base.
func (s *Service) InviteMemberWithRole(ctx context.Context, actor orgctx.OrgMember, email, roleID string) (Invitation, error) {
	repo, err := s.rolesRepo()
	if err != nil {
		return Invitation{}, err
	}
	if !canManageRoles(actor) {
		return Invitation{}, ErrRolesForbidden
	}
	role, err := repo.GetRole(ctx, actor.OrgID, strings.TrimSpace(roleID))
	if err != nil {
		return Invitation{}, err
	}
	if role.IsOwner() {
		return Invitation{}, ErrOwnerImmutable
	}
	if !canGrantBase(actor, role.BaseRole) {
		return Invitation{}, ErrForbiddenRole
	}
	set, err := s.roleGrantSet(ctx, role)
	if err != nil {
		return Invitation{}, err
	}
	if err := requireCovers(actor, set); err != nil {
		return Invitation{}, err
	}
	inv, err := s.InviteMember(ctx, actor.OrgID, email, role.BaseRole, actor.UserID)
	if err != nil {
		return Invitation{}, err
	}
	if err := repo.SetInvitationRole(ctx, actor.OrgID, inv.ID, role); err != nil {
		slog.Warn("roles: invitation role link failed", "err", err, "org", actor.OrgID, "invitation", inv.ID)
	} else {
		inv.RoleID = role.ID
	}
	return inv, nil
}

// applyInvitationRole enlaza al miembro recién creado con el rol de su invitación
// cuando es personalizado. Un fallo no deshace la aceptación: el miembro ya quedó
// con el rol base correcto.
func (s *Service) applyInvitationRole(ctx context.Context, inv Invitation, userID string) {
	if s.roles == nil || inv.RoleID == "" {
		return
	}
	role, err := s.roles.GetRole(ctx, inv.OrganizationID, inv.RoleID)
	if err != nil || role.IsSystem || role.IsOwner() {
		return
	}
	if err := s.roles.SetMemberRole(ctx, inv.OrganizationID, userID, role); err != nil {
		slog.Warn("roles: invitation role not applied", "err", err, "org", inv.OrganizationID, "user", userID)
		return
	}
	inertia.InvalidateNavCache(userID, inv.OrganizationID)
}

// addInvitedMember crea la membresía de una invitación aceptada. El string base
// de la invitación decide el rol de sistema (lo enlaza el trigger de la BD); si
// la invitación apuntaba a un rol personalizado se aplica a continuación, pero
// solo a miembros nuevos: aceptar una invitación nunca cambia el rol de quien ya
// pertenecía a la organización.
func (s *Service) addInvitedMember(ctx context.Context, memberID string, inv Invitation, userID string) (Member, error) {
	_, existing := s.repo.GetMember(ctx, inv.OrganizationID, userID)
	m, err := s.repo.AddMember(ctx, memberID, inv.OrganizationID, userID, inv.Role)
	if err != nil {
		return m, err
	}
	if errors.Is(existing, ErrNotFound) {
		s.applyInvitationRole(ctx, inv, userID)
	}
	return m, nil
}
