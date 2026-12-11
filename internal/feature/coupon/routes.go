package coupon

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes monta el panel de cupones en un router que ya exige organización activa.
func RegisterRoutes(r chi.Router, h *PanelHandler) {
	r.Group(func(r chi.Router) {
		r.Use(appmw.RequirePermission(PermManage))
		r.Get("/coupons", h.Index)
		r.Get("/coupons/new", h.New)
		r.Post("/coupons", h.Create)
		r.Get("/coupons/{id}/edit", h.Edit)
		r.Post("/coupons/{id}", h.Update)
		r.Post("/coupons/{id}/enable", h.Enable)
		r.Post("/coupons/{id}/disable", h.Disable)
	})
}
