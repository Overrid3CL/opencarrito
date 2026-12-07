package search

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Query responde GET /search?q=. Es JSON y no una página Inertia porque la
// paleta se abre sobre la pantalla actual: una visita de Inertia la
// reemplazaría.
//
// Exige usuario y organización activa: sin ellos las fuentes no tienen alcance
// y la respuesta es 401/403 JSON. El alcance sale del contexto, nunca de la
// query.
func (h *Handler) Query(w http.ResponseWriter, r *http.Request) {
	if _, err := scope.RequireOrg(r.Context()); err != nil {
		switch {
		case errors.Is(err, scope.ErrUnauthorized):
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		case errors.Is(err, scope.ErrNoActiveOrg):
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "organization_required"})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		}
		return
	}
	writeJSON(w, http.StatusOK, h.svc.Query(r.Context(), r.URL.Query().Get("q")))
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	// Resultados por usuario y organización: no deben quedar en ninguna caché
	// intermedia ni en el back/forward del navegador.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("search: encode response", "err", err)
	}
}
