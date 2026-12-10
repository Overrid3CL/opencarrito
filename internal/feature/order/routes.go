package order

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes monta el listado, el detalle y las acciones en un router que ya exige organización activa.
func RegisterRoutes(r chi.Router, h *PanelHandler) {
	r.With(appmw.RequirePermission(PermView)).Get("/orders", h.Index)
	r.With(appmw.RequirePermission(PermView)).Get("/orders/{id}", h.Show)
	r.With(appmw.RequirePermission(PermManage)).Post("/orders/{id}/cancel", h.Cancel)
	r.With(appmw.RequirePermission(PermManage)).Post("/orders/{id}/fulfill", h.Fulfill)
	r.With(appmw.RequirePermission(PermManage)).Post("/orders/{id}/tracking", h.UpdateTracking)
}
