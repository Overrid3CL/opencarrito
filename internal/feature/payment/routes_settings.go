package payment

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

const settingsPath = "/settings/payments"

// RegisterSettingsRoutes monta Configuración → Pagos. Exige payment.manage.
func RegisterSettingsRoutes(r chi.Router, h *SettingsHandler, resolver orgctx.OrgResolver, secret []byte, secure bool) {
	r.Route(settingsPath, func(r chi.Router) {
		r.Use(appmw.RequireOrgMember(resolver, secret, secure))
		r.Use(appmw.RequirePermission(PermManage))

		r.Get("/", h.Show)
		r.Post("/{gateway}/{mode}/credentials", h.SaveCredentials)
		r.Post("/{gateway}/{mode}/enable", h.Enable)
		r.Post("/{gateway}/{mode}/disable", h.Disable)
	})
}
