package organization

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/go-chi/chi/v5"
)

// Campos de formulario del CRUD de roles. La página y el handler deben coincidir
// (roles_handler_test.go fija estos nombres).
const (
	FieldRoleName        = "name"
	FieldRoleDescription = "description"
	FieldRoleBase        = "base_role"
	FieldRoleCopyFrom    = "copy_from_role_id"
	FieldRolePermissions = "permissions"
	FieldRoleReassignTo  = "reassign_to_role_id"
)

const rolesPath = "/settings/roles"

// RoleDTO es un rol para las pantallas de Configuración.
type RoleDTO struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	BaseRole    string `json:"baseRole"`
	IsSystem    bool   `json:"isSystem"`
	MemberCount int    `json:"memberCount"`
	// Editable: el actor puede editar sus permisos, renombrarlo o borrarlo.
	Editable bool `json:"editable"`
	// Assignable: el actor puede asignarlo a miembros / invitar con él.
	Assignable bool `json:"assignable"`
}

type permissionDTO struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	OwnerOnly bool   `json:"ownerOnly"`
}

type permissionGroupDTO struct {
	Key         string          `json:"key"`
	Label       string          `json:"label"`
	Permissions []permissionDTO `json:"permissions"`
}

// RolesEnabled indica si el servicio tiene cableado el repositorio de roles.
func (s *Service) RolesEnabled() bool { return s.roles != nil }

// toRoleDTOs calcula, para el actor, qué roles puede editar y cuáles asignar.
// Es solo una ayuda para la UI: el servicio vuelve a comprobarlo todo al escribir.
func (s *Service) toRoleDTOs(r *http.Request, actor orgctx.OrgMember, roles []Role) []RoleDTO {
	out := make([]RoleDTO, 0, len(roles))
	manage := canManageRoles(actor)
	for _, role := range roles {
		dto := RoleDTO{
			ID: role.ID, Slug: role.Slug, Name: role.Name, Description: role.Description,
			BaseRole: role.BaseRole, IsSystem: role.IsSystem, MemberCount: role.MemberCount,
		}
		if manage && !role.IsOwner() && canGrantBase(actor, role.BaseRole) {
			if set, err := s.roleGrantSet(r.Context(), role); err == nil && requireCovers(actor, set) == nil {
				dto.Assignable = true
				dto.Editable = !role.IsSystem && (actor.RoleID == "" || actor.RoleID != role.ID)
			}
		}
		out = append(out, dto)
	}
	return out
}

func (h *Handler) ShowSettingsRoles(w http.ResponseWriter, r *http.Request) {
	actor, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	roles, err := h.svc.ListRoles(r.Context(), org.ID)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	props := h.settingsProps(r, org)
	props["roles"] = h.svc.toRoleDTOs(r, actor, roles)
	props["maxCustomRoles"] = MaxCustomRoles
	props["canManage"] = canManageRoles(actor)
	_ = inertia.Render(w, r, "Settings/Roles", props)
}

func (h *Handler) ShowSettingsRole(w http.ResponseWriter, r *http.Request) {
	actor, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	view, err := h.svc.RoleMatrix(r.Context(), org.ID, chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	all, err := h.svc.ListRoles(r.Context(), org.ID)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	dtos := h.svc.toRoleDTOs(r, actor, all)
	var current RoleDTO
	for _, d := range dtos {
		if d.ID == view.Role.ID {
			current = d
		}
	}
	// Claves que el actor puede marcar: las que él tiene (owner: todas las no exclusivas).
	var grantable []string
	for _, def := range permission.All() {
		if def.OwnerOnly {
			continue
		}
		if isOwnerActor(actor) || permission.MemberCan(actor, def.Key) {
			grantable = append(grantable, def.Key)
		}
	}
	props := h.settingsProps(r, org)
	props["role"] = current
	props["roles"] = dtos
	props["catalog"] = toPermissionGroupDTOs(view.Catalog)
	props["granted"] = view.Granted
	props["grantable"] = grantable
	props["readOnly"] = !current.Editable
	_ = inertia.Render(w, r, "Settings/Role", props)
}

func toPermissionGroupDTOs(groups []permission.Group) []permissionGroupDTO {
	out := make([]permissionGroupDTO, 0, len(groups))
	for _, g := range groups {
		perms := make([]permissionDTO, 0, len(g.Permissions))
		for _, p := range g.Permissions {
			perms = append(perms, permissionDTO{Key: p.Key, Label: p.Label, OwnerOnly: p.OwnerOnly})
		}
		out = append(out, permissionGroupDTO{Key: g.Key, Label: g.Label, Permissions: perms})
	}
	return out
}

func (h *Handler) CreateSettingsRole(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	_ = httpx.EnsureForm(r)
	role, err := h.svc.CreateRole(r.Context(), actor, CreateRoleInput{
		Name:           r.FormValue(FieldRoleName),
		Description:    r.FormValue(FieldRoleDescription),
		BaseRole:       r.FormValue(FieldRoleBase),
		CopyFromRoleID: r.FormValue(FieldRoleCopyFrom),
		Permissions:    formList(r, FieldRolePermissions),
	})
	if err != nil {
		h.roleError(w, r, err, "No se pudo crear el rol")
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Rol creado", "Ahora define qué puede hacer "+role.Name+".")
	inertia.Redirect(w, r, rolesPath+"/"+role.ID, http.StatusSeeOther)
}

func (h *Handler) UpdateSettingsRole(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	_ = httpx.EnsureForm(r)
	if _, err := h.svc.UpdateRole(r.Context(), actor, UpdateRoleInput{
		RoleID:      chi.URLParam(r, "id"),
		Name:        r.FormValue(FieldRoleName),
		Description: r.FormValue(FieldRoleDescription),
	}); err != nil {
		h.roleError(w, r, err, "No se pudo actualizar el rol")
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Rol actualizado", "El cambio fue guardado.")
	inertia.Back(w, r)
}

func (h *Handler) UpdateSettingsRolePermissions(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	if err := h.svc.SetRolePermissions(r.Context(), actor, chi.URLParam(r, "id"),
		formList(r, FieldRolePermissions)); err != nil {
		h.roleError(w, r, err, "No se pudieron guardar los permisos")
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Permisos guardados", "El rol ya usa los permisos indicados.")
	inertia.Back(w, r)
}

func (h *Handler) DeleteSettingsRole(w http.ResponseWriter, r *http.Request) {
	actor, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	_ = httpx.EnsureForm(r)
	if err := h.svc.DeleteRole(r.Context(), actor, chi.URLParam(r, "id"),
		r.FormValue(FieldRoleReassignTo)); err != nil {
		h.roleError(w, r, err, "No se pudo eliminar el rol")
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Rol eliminado", "El rol ya no existe en esta organización.")
	inertia.Redirect(w, r, rolesPath, http.StatusSeeOther)
}

// formList lee un campo repetido (permissions, permissions[]) de un formulario o
// de un JSON de Inertia.
func formList(r *http.Request, field string) []string {
	_ = httpx.EnsureForm(r)
	out := append([]string(nil), r.Form[field]...)
	return append(out, r.Form[field+"[]"]...)
}

func (h *Handler) roleError(w http.ResponseWriter, r *http.Request, err error, title string) {
	if errors.Is(err, ErrRolesForbidden) {
		inertia.RenderForbidden(w, r, "No tienes permisos para administrar los roles.")
		return
	}
	if field := roleErrorField(err); field != "" {
		inertia.FlashValidation(r.Context(), map[string]string{field: roleErrorMessage(err)})
	}
	inertia.SetFlash(w, h.cfg, flash.Danger, title, roleErrorMessage(err))
	inertia.Back(w, r)
}

func roleErrorField(err error) string {
	switch {
	case errors.Is(err, ErrRoleNameRequired), errors.Is(err, ErrRoleNameTooLong),
		errors.Is(err, ErrRoleSlugTaken), errors.Is(err, ErrInvalidRoleSlug):
		return FieldRoleName
	case errors.Is(err, ErrInvalidBaseRole):
		return FieldRoleBase
	case errors.Is(err, ErrRoleInUse):
		return FieldRoleReassignTo
	}
	return ""
}

func roleErrorMessage(err error) string {
	switch {
	case errors.Is(err, ErrRoleNameRequired):
		return "Escribe un nombre para el rol."
	case errors.Is(err, ErrRoleNameTooLong):
		return "El nombre del rol es demasiado largo."
	case errors.Is(err, ErrRoleSlugTaken):
		return "Ya existe un rol con ese nombre en esta organización."
	case errors.Is(err, ErrInvalidRoleSlug):
		return "Ese nombre no genera un identificador válido. Usa letras o números."
	case errors.Is(err, ErrInvalidBaseRole):
		return "El rol base debe ser administrador o miembro."
	case errors.Is(err, ErrOwnerImmutable):
		return "El rol de propietario no se puede crear, editar ni asignar desde aquí."
	case errors.Is(err, ErrSystemRole):
		return "Los roles del sistema no se pueden editar ni eliminar."
	case errors.Is(err, ErrRoleInUse):
		return "El rol todavía tiene miembros: elige a qué rol pasan antes de eliminarlo."
	case errors.Is(err, ErrUnknownPermission):
		return "Uno de los permisos enviados no existe. Recarga la página e intenta de nuevo."
	case errors.Is(err, ErrOwnerOnlyPermission):
		return "Ese permiso es exclusivo del propietario y no se puede asignar a un rol."
	case errors.Is(err, ErrRoleNotFound):
		return "Ese rol no existe en esta organización."
	case errors.Is(err, ErrRoleLimitReached):
		return "Alcanzaste el máximo de roles personalizados de la organización."
	case errors.Is(err, ErrPrivilegeEscalation):
		return "No puedes conceder permisos que tú no tienes."
	case errors.Is(err, ErrOwnRole):
		return "No puedes modificar el rol que tú mismo tienes."
	case errors.Is(err, ErrForbiddenRole):
		return "Solo el propietario o un administrador puede gestionar roles de administrador."
	default:
		return "Ocurrió un error. Intenta de nuevo."
	}
}

// ── Miembros: puentes entre el formulario (role_id o role legacy) y el servicio ──

// systemRoleIDFor traduce el string legacy ('admin'|'member') al id del rol de
// sistema equivalente de la organización.
func (h *Handler) systemRoleIDFor(r *http.Request, orgID, legacy string) string {
	role, err := h.svc.roles.GetRoleBySlug(r.Context(), orgID, systemSlugForBase(strings.TrimSpace(legacy)))
	if err != nil || !role.IsSystem {
		return ""
	}
	return role.ID
}

func (h *Handler) inviteMember(r *http.Request, actor orgctx.OrgMember, email, roleID, legacyRole string) error {
	if !h.svc.RolesEnabled() {
		_, err := h.svc.InviteMember(r.Context(), actor.OrgID, email, legacyRole, actor.UserID)
		return err
	}
	if roleID == "" {
		roleID = h.systemRoleIDFor(r, actor.OrgID, legacyRole)
		if roleID == "" {
			_, err := h.svc.InviteMember(r.Context(), actor.OrgID, email, legacyRole, actor.UserID)
			return err
		}
	}
	_, err := h.svc.InviteMemberWithRole(r.Context(), actor, email, roleID)
	return err
}

func (h *Handler) changeMemberRole(r *http.Request, actor orgctx.OrgMember, targetUserID, roleID, legacyRole string) error {
	if !h.svc.RolesEnabled() {
		return h.svc.UpdateMemberRole(r.Context(), actor.OrgID, actor.Role, targetUserID, legacyRole)
	}
	if roleID == "" {
		roleID = h.systemRoleIDFor(r, actor.OrgID, legacyRole)
		if roleID == "" {
			return h.svc.UpdateMemberRole(r.Context(), actor.OrgID, actor.Role, targetUserID, legacyRole)
		}
	}
	return h.svc.AssignMemberRole(r.Context(), actor, targetUserID, roleID)
}

// labelMemberRoles rellena el nombre visible del rol de cada miembro e
// invitación; sin rol enlazado cae al nombre del rol de sistema de su string base.
func labelMemberRoles(members []MemberDTO, invitations []InvitationDTO, roles []RoleDTO) {
	byID := make(map[string]RoleDTO, len(roles))
	for _, r := range roles {
		byID[r.ID] = r
	}
	fallback := func(base string) string {
		switch base {
		case BaseRoleOwner:
			return "Propietario"
		case BaseRoleAdmin:
			return "Administrador"
		default:
			return "Miembro"
		}
	}
	for i := range members {
		if r, ok := byID[members[i].RoleID]; ok {
			members[i].RoleName = r.Name
		} else {
			members[i].RoleName = fallback(members[i].Role)
		}
	}
	for i := range invitations {
		if r, ok := byID[invitations[i].RoleID]; ok {
			invitations[i].RoleName = r.Name
		} else {
			invitations[i].RoleName = fallback(invitations[i].Role)
		}
	}
}
