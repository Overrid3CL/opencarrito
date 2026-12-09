package catalog

import (
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes monta GET /catalog en un router que ya exige organización activa.
func RegisterRoutes(r chi.Router, h *Handler) {
	r.With(appmw.RequirePermission(PermView)).Get("/catalog", h.Index)
}
