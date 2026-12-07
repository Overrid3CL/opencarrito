package assistant

import (
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
)

// DefaultRateLimitPerMin es el presupuesto por usuario si no se configura
// ASSISTANT_RATE_LIMIT_PER_MIN: cada llamada va a un proveedor facturado.
const DefaultRateLimitPerMin = 20

// RegisterRoutes monta POST /assistant/generate en un router que ya trae
// RequireAuth y RequireActiveOrg (el alcance sale del contexto). Si el módulo
// está apagado no registra nada: la ruta responde 404 como cualquier otra
// inexistente. CSRF lo aplica la plataforma a todo POST.
func RegisterRoutes(r chi.Router, h *Handler, limiter ratelimit.Limiter, perMin int) {
	if h == nil || !h.svc.Enabled() {
		return
	}
	if perMin <= 0 {
		perMin = DefaultRateLimitPerMin
	}
	r.Route("/assistant", func(r chi.Router) {
		r.Use(requireUsePermission)
		if limiter != nil {
			r.Use(limiter.LimitBy(perMin, time.Minute, userKey, tooManyRequests))
		}
		r.Post("/generate", h.Generate)
	})
}

// requireUsePermission es appmw.RequirePermission(PermUse) con respuesta JSON:
// el endpoint lo consume fetch, que no sabe renderizar la página de error de
// Inertia. Decide igual que aquel: permission.MemberCan sobre el miembro de la
// organización activa.
func requireUsePermission(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		member, ok := orgctx.OrgMemberFromContext(r.Context())
		if !ok || !permission.MemberCan(member, PermUse) {
			writeError(w, http.StatusForbidden, "forbidden", "No tienes permiso para usar el asistente de IA.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// userKey agrupa por usuario autenticado; "" cae a la IP del cliente.
func userKey(r *http.Request) string {
	id, _ := authctx.UserID(r.Context())
	return id
}

func tooManyRequests(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusTooManyRequests, "too_many_requests",
		"Demasiadas solicitudes al asistente de IA. Espera un momento e intenta de nuevo.")
}
