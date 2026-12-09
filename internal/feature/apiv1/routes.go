// Package apiv1 is the public JSON API (/api/v1). It authenticates exclusively
// with organization API keys (internal/feature/apikey) and reuses the services of
// the product features. The contract lives in docs/openapi.yaml and
// docs/api.md; TestRoutesMatchOpenAPI keeps routes and spec in sync.
package apiv1

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/docs"
	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
)

// Prefix is the mount point of the API.
const Prefix = "/api/v1"

// RegisterRoutes mounts the API under Prefix. auth is the API-key middleware
// (apikey.Authenticator.Middleware); every route, including the spec, requires a
// valid key so that unknown paths and wrong methods are also answered as JSON.
func RegisterRoutes(r chi.Router, h *Handler, auth func(http.Handler) http.Handler) {
	r.Route(Prefix, func(r chi.Router) {
		r.Use(auth)
		r.NotFound(func(w http.ResponseWriter, req *http.Request) { httpx.WriteAPINotFound(w, req) })
		r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
			httpx.WriteAPIError(w, req, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido para este recurso.")
		})

		r.Get("/openapi.yaml", serveSpec)
		r.Get("/me", h.Me)

		r.Get("/clients", h.ListClients)
		r.Get("/clients/{id}", h.GetClient)
		r.Get("/catalog", h.GetCatalog)

		r.Group(func(r chi.Router) {
			r.Use(func(next http.Handler) http.Handler { return apikey.RequireWrite(next) })
			r.Put("/catalog", h.PutCatalog)
			r.Post("/clients", h.CreateClient)
			r.Patch("/clients/{id}", h.UpdateClient)
			r.Post("/clients/{id}/archive", h.ArchiveClient)
			r.Post("/clients/{id}/restore", h.RestoreClient)
		})
	})
}

func serveSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(docs.OpenAPI)
}
