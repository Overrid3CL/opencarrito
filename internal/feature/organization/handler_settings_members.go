package organization

import (
	"errors"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
)

func (h *Handler) ShowSettingsMembers(w http.ResponseWriter, r *http.Request) {
	member, org, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	members, err := h.svc.ListMembers(r.Context(), org.ID)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	invitations, err := h.svc.ListPendingInvitations(r.Context(), org.ID)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	props := h.settingsProps(r, org)
	memberDTOs, invitationDTOs := toMemberDTOs(members), toInvitationDTOs(invitations)
	roleDTOs := []RoleDTO{}
	if h.svc.RolesEnabled() {
		if roles, err := h.svc.ListRoles(r.Context(), org.ID); err == nil {
			roleDTOs = h.svc.toRoleDTOs(r, member, roles)
		}
	}
	labelMemberRoles(memberDTOs, invitationDTOs, roleDTOs)
	props["members"] = memberDTOs
	props["invitations"] = invitationDTOs
	props["roles"] = roleDTOs
	props["currentUserID"] = member.UserID
	_ = inertia.Render(w, r, "Settings/Members", props)
}

func (h *Handler) InviteSettingsMember(w http.ResponseWriter, r *http.Request) {
	member, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	email := r.FormValue("email")
	roleID, role := r.FormValue("role_id"), r.FormValue("role")
	if roleID == "" {
		if err := validateRole(role); err != nil {
			inertia.SetFlash(w, h.cfg, flash.Danger, "Rol inválido", "El rol debe ser 'admin' o 'member'.")
			inertia.Redirect(w, r, "/settings/members", http.StatusSeeOther)
			return
		}
	}
	if err := h.inviteMember(r, member, email, roleID, role); err != nil {
		inertia.SetFlash(w, h.cfg, flash.Danger, "No se pudo enviar la invitación", sanitizeErr(err))
	} else {
		inertia.SetFlash(w, h.cfg, flash.Success, "Invitación enviada", "Se envió un correo a "+email+".")
	}
	inertia.Redirect(w, r, "/settings/members", http.StatusSeeOther)
}

func (h *Handler) UpdateSettingsMemberRole(w http.ResponseWriter, r *http.Request) {
	member, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	targetUserID := r.FormValue("user_id")
	roleID, role := r.FormValue("role_id"), r.FormValue("role")
	if targetUserID == member.UserID {
		inertia.SetFlash(w, h.cfg, flash.Danger, "No puedes cambiar tu propio rol.")
		inertia.Redirect(w, r, "/settings/members", http.StatusSeeOther)
		return
	}
	if roleID == "" {
		if err := validateRole(role); err != nil {
			inertia.SetFlash(w, h.cfg, flash.Danger, "Rol inválido", "El rol debe ser 'admin' o 'member'.")
			inertia.Redirect(w, r, "/settings/members", http.StatusSeeOther)
			return
		}
	}
	if err := h.changeMemberRole(r, member, targetUserID, roleID, role); err != nil {
		detail := sanitizeErr(err)
		if errors.Is(err, ErrLastOwner) {
			detail = "No puedes cambiar el rol del último propietario. Nombra a otro propietario primero."
		}
		inertia.SetFlash(w, h.cfg, flash.Danger, "No se pudo actualizar el rol", detail)
	} else {
		inertia.SetFlash(w, h.cfg, flash.Success, "Rol actualizado", "El cambio fue guardado.")
	}
	inertia.Redirect(w, r, "/settings/members", http.StatusSeeOther)
}

func (h *Handler) RemoveSettingsMember(w http.ResponseWriter, r *http.Request) {
	member, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	targetUserID := r.FormValue("user_id")
	if targetUserID == member.UserID {
		inertia.SetFlash(w, h.cfg, flash.Danger, "No puedes quitarte a ti mismo del equipo.")
		inertia.Redirect(w, r, "/settings/members", http.StatusSeeOther)
		return
	}
	if err := h.svc.RemoveMember(r.Context(), member.OrgID, member.Role, targetUserID); err != nil {
		msg := "No se pudo eliminar al miembro."
		switch {
		case errors.Is(err, ErrLastOwner):
			msg = "No puedes quitar al último propietario."
		case errors.Is(err, ErrForbiddenRole):
			msg = "Solo el propietario puede quitar a propietarios o administradores."
		}
		inertia.SetFlash(w, h.cfg, flash.Danger, msg)
	} else {
		inertia.SetFlash(w, h.cfg, flash.Success, "Miembro eliminado", "El usuario fue removido del equipo.")
	}
	inertia.Redirect(w, r, "/settings/members", http.StatusSeeOther)
}

func (h *Handler) RevokeSettingsInvitation(w http.ResponseWriter, r *http.Request) {
	member, _, ok := h.requireSettingsOrg(w, r)
	if !ok {
		return
	}
	if err := h.svc.RevokeInvitation(r.Context(), r.FormValue("id"), member.OrgID); err != nil {
		inertia.SetFlash(w, h.cfg, flash.Danger, "No se pudo revocar la invitación.")
	} else {
		inertia.SetFlash(w, h.cfg, flash.Success, "Invitación revocada", "El enlace de invitación ya no es válido.")
	}
	inertia.Redirect(w, r, "/settings/members", http.StatusSeeOther)
}

func sanitizeErr(err error) string {
	switch {
	case errors.Is(err, ErrLastOwner):
		return "No puedes quitar al último propietario."
	case errors.Is(err, ErrAlreadyMember):
		return "Este usuario ya es miembro."
	case errors.Is(err, ErrForbiddenRole):
		return "Solo el propietario puede modificar a propietarios o administradores."
	case errors.Is(err, ErrPrivilegeEscalation):
		return "No puedes conceder permisos que tú no tienes."
	case errors.Is(err, ErrOwnerImmutable):
		return "El rol de propietario no se puede asignar desde aquí."
	case errors.Is(err, ErrRoleNotFound):
		return "Ese rol no existe en esta organización."
	case errors.Is(err, ErrRolesForbidden):
		return "No tienes permiso para administrar el equipo."
	default:
		return "Ocurrió un error. Intenta de nuevo."
	}
}
