package apikey

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

// RegisterSettingsRoutes mounts Configuración → API keys on the authenticated
// router (after RequireAuth/OptionalActiveOrg). Access is the apikey.manage
// permission (owner and admin), like the rest of /settings.
func RegisterSettingsRoutes(r chi.Router, h *Handler, resolver orgctx.OrgResolver, secret []byte, secure bool) {
	r.Route(settingsPath, func(r chi.Router) {
		r.Use(appmw.RequireOrgMember(resolver, secret, secure))
		r.Use(appmw.RequirePermission(PermManage))

		r.Get("/", h.Index)
		r.Post("/", h.Create)
		r.Post("/{id}/revoke", h.Revoke)
	})
}
