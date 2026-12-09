package store

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

const settingsPath = "/settings/store"

// RegisterSettingsRoutes monta Configuración → Tienda. Exige store.manage.
func RegisterSettingsRoutes(r chi.Router, h *Handler, resolver orgctx.OrgResolver, secret []byte, secure bool) {
	r.Route(settingsPath, func(r chi.Router) {
		r.Use(appmw.RequireOrgMember(resolver, secret, secure))
		r.Use(appmw.RequirePermission(PermManage))

		r.Get("/", h.Show)
		r.Post("/", h.Update)
		r.Post("/domains", h.AddDomain)
		r.Post("/domains/{id}/delete", h.RemoveDomain)
		r.Post("/keys/{mode}/rotate", h.RotateKey)
	})
}
