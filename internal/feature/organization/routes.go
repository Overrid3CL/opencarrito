package organization

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

// RegisterOnboardingRoutes mounts mandatory tenant onboarding (multitenant only).
func RegisterOnboardingRoutes(r chi.Router, h *Handler) {
	r.Get("/onboarding/organization", h.ShowOnboardingOrganization)
	r.Post("/onboarding/organization", h.CreateOnboardingOrganization)
}

// RegisterPublicRoutes mounts routes that don't require auth (invitation accept page)
// plus the POST which does require auth. Call this from the router setup.
func RegisterPublicRoutes(r chi.Router, h *Handler) {
	r.Get("/invitations/accept", h.ShowAcceptInvitation)
}

// RegisterAuthenticatedInviteRoute mounts the POST /invitations/accept under RequireAuth.
func RegisterAuthenticatedInviteRoute(r chi.Router, h *Handler) {
	r.Post("/invitations/accept", h.AcceptInvitation)
}

// RegisterSettingsRoutes mounts tenant settings for the active organization.
// Must run after RequireAuth and OptionalActiveOrg (or RequireTenant).
//
// The group gates on MEMBERSHIP only; each route then asks for the permission
// key of its own section, never for the base role. General, modules, taxes and
// the danger zone need settings.manage (held by owner and admin). Members,
// invitations and roles need team.view / team.manage and nothing else, so a
// custom role can manage the team without touching the organization settings.
// Deleting the organization needs the owner-only settings.delete_org.
func RegisterSettingsRoutes(r chi.Router, h *Handler, resolver orgctx.OrgResolver, secret []byte, secure bool) {
	settingsManage := appmw.RequirePermission(PermSettingsManage)
	teamView := appmw.RequirePermission(PermTeamView)
	teamManage := appmw.RequirePermission(PermTeamManage)

	r.Route("/settings", func(r chi.Router) {
		r.Use(appmw.RequireOrgMember(resolver, secret, secure))

		r.Group(func(r chi.Router) {
			r.Use(settingsManage)
			r.Get("/", h.ShowSettingsIndex)
			r.Get("/general", h.ShowSettingsGeneral)
			r.Post("/general", h.UpdateSettingsGeneral)
			r.Get("/modules", h.ShowSettingsModules)
			r.Post("/modules", h.UpdateSettingsModule)
			r.Post("/modules/flag", h.UpdateSettingsModuleFlag)
			r.Get("/taxes", h.ShowSettingsTaxes)
			r.Post("/taxes", h.UpdateSettingsTax)
			r.Post("/taxes/delete", h.DeleteSettingsTax)
			r.Get("/danger", h.ShowSettingsDanger)
			r.With(appmw.RequirePermission(PermDeleteOrg)).
				Post("/danger/delete", h.DeleteSettingsOrg)
		})

		r.With(teamView).Get("/members", h.ShowSettingsMembers)
		r.With(teamManage).Post("/members/invite", h.InviteSettingsMember)
		r.With(teamManage).Post("/members/role", h.UpdateSettingsMemberRole)
		r.With(teamManage).Post("/members/remove", h.RemoveSettingsMember)
		r.With(teamManage).Post("/members/revoke", h.RevokeSettingsInvitation)
		// Roles de la organización: leer con team.view, escribir con team.manage
		// (el servicio añade las garantías anti-escalada, ver roles_service.go).
		r.With(teamView).Get("/roles", h.ShowSettingsRoles)
		r.With(teamView).Get("/roles/{id}", h.ShowSettingsRole)
		r.With(teamManage).Post("/roles", h.CreateSettingsRole)
		r.With(teamManage).Post("/roles/{id}", h.UpdateSettingsRole)
		r.With(teamManage).Post("/roles/{id}/permissions", h.UpdateSettingsRolePermissions)
		r.With(teamManage).Post("/roles/{id}/delete", h.DeleteSettingsRole)
	})
}
