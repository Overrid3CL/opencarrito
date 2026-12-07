package auditlog

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

// RegisterSettingsRoutes monta /settings/audit (permiso audit.view: owner y admin de la
// organización activa, igual que el resto de /settings). Debe ir tras RequireAuth y
// OptionalActiveOrg (o RequireTenant).
func RegisterSettingsRoutes(r chi.Router, h *Handler, resolver orgctx.OrgResolver, secret []byte, secure bool) {
	r.Route("/settings/audit", func(r chi.Router) {
		r.Use(appmw.RequireOrgMember(resolver, secret, secure))
		r.Use(appmw.RequirePermission(PermView))

		r.Get("/", h.Show)
		r.Get("/export.csv", h.ExportCSV)
	})
}
