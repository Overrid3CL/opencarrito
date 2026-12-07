package publiclink

import (
	"net/http"
	"time"

	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	plink "github.com/Overrid3CL/opencarrito/internal/platform/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts the management endpoints on a router that already has
// RequireAuth, the active organization and the subscription gate (the group of
// the tenant routes). Every route needs publiclink.manage; mutations also pass
// CSRF and, in read-only subscription mode, are refused by the gate.
func RegisterRoutes(r chi.Router, h *Handler) {
	manage := appmw.RequirePermission(PermManage)
	r.Route("/public-links", func(r chi.Router) {
		r.Use(manage)
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Post("/{id}/revoke", h.Revoke)
	})
}

// RegisterPublicRoutes mounts GET /p/{token}. It must be mounted OUTSIDE every
// session, organization and subscription group: the visitor has no account and
// the organization is resolved from the link. It carries its own per-IP rate
// limit (plink.RateLimitPerMin). It is GET only, so CSRF does not apply.
func RegisterPublicRoutes(r chi.Router, h *Handler, limiter ratelimit.Limiter) {
	r.Group(func(r chi.Router) {
		r.Use(limiter.Limit(plink.RateLimitPerMin, time.Minute))
		r.Get(plink.PathPrefix+"/{token}", http.HandlerFunc(h.Show))
	})
}
