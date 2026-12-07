package search

import (
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
)

// DefaultRateLimitPerMin es el presupuesto por usuario del endpoint. La paleta
// dispara una petición por pausa al teclear (debounce de 250 ms), así que un
// uso intenso ronda las 60-80 por minuto; por encima es un script.
const DefaultRateLimitPerMin = 120

// RegisterRoutes monta GET /search en un router que ya trae RequireAuth y
// RequireActiveOrg: el alcance sale del contexto, no de la query. Limita por
// usuario (por IP si no hay usuario) y responde 429 en JSON.
func RegisterRoutes(r chi.Router, h *Handler, limiter ratelimit.Limiter, perMin int) {
	if h == nil {
		return
	}
	if perMin <= 0 {
		perMin = DefaultRateLimitPerMin
	}
	r.Group(func(r chi.Router) {
		if limiter != nil {
			r.Use(limiter.LimitBy(perMin, time.Minute, userKey, tooManyRequests))
		}
		r.Get("/search", h.Query)
	})
}

// userKey agrupa por usuario autenticado. Devolver "" hace que el limitador
// caiga a la IP del cliente.
func userKey(r *http.Request) string {
	id, _ := authctx.UserID(r.Context())
	return id
}

func tooManyRequests(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_requests"})
}
