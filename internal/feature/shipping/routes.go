package shipping

import (
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

// RegisterSettingsRoutes monta Configuración → Despacho. Exige store.manage, el
// mismo permiso que Configuración → Tienda.
func RegisterSettingsRoutes(r chi.Router, h *PanelHandler, resolver orgctx.OrgResolver, secret []byte, secure bool) {
	r.Route(settingsPath, func(r chi.Router) {
		r.Use(appmw.RequireOrgMember(resolver, secret, secure))
		r.Use(appmw.RequirePermission(store.PermManage))

		r.Get("/", h.Index)
		r.Post("/mode", h.SetMode)
		r.Get("/zones/new", h.New)
		r.Post("/zones", h.Create)
		r.Get("/zones/{id}/edit", h.Edit)
		r.Post("/zones/{id}", h.Update)
		r.Post("/zones/{id}/delete", h.Delete)
	})
}
