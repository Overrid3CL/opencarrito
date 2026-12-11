package webhook

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

// RegisterSettingsRoutes monta Configuración → Webhooks. Exige webhook.manage.
func RegisterSettingsRoutes(r chi.Router, h *SettingsHandler, resolver orgctx.OrgResolver, secret []byte, secure bool) {
	r.Route(settingsPath, func(r chi.Router) {
		r.Use(appmw.RequireOrgMember(resolver, secret, secure))
		r.Use(appmw.RequirePermission(PermManage))

		r.Get("/", h.Show)
		r.Post("/{mode}", h.Save)
		r.Post("/{mode}/secret", h.RotateSecret)
		r.Post("/{mode}/test", h.SendTest)
		r.Post("/deliveries/{id}/retry", h.RetryDelivery)
	})
}
