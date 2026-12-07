package audit

import (
	"context"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/clientip"
)

// Tipos de actor de un evento.
const (
	ActorUser   = "user"
	ActorAPIKey = "api_key"
	ActorSystem = "system"
)

// Actor identifica quién hizo la acción. Label es el email "congelado" (usuario)
// o el nombre de la credencial (API key) al momento del evento.
type Actor struct {
	Type  string
	ID    string
	Label string
}

type ctxKey int

const (
	actorCtxKey ctxKey = iota
	ipCtxKey
)

// WithActor fija explícitamente el actor del contexto. Lo usa, por ejemplo, el
// middleware de API keys: la petición no tiene usuario, pero sí una credencial.
// Tiene prioridad sobre el usuario autenticado del contexto.
func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorCtxKey, a)
}

// ActorFromContext devuelve el actor fijado con WithActor.
func ActorFromContext(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorCtxKey).(Actor)
	return a, ok
}

// WithIP guarda la IP del cliente en el contexto (la usa Record).
func WithIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ipCtxKey, ip)
}

// IPFromContext devuelve la IP guardada con WithIP o "".
func IPFromContext(ctx context.Context) string {
	ip, _ := ctx.Value(ipCtxKey).(string)
	return ip
}

// RequestContext es un middleware que deja la IP real del cliente
// (internal/platform/clientip) en el contexto para que Record la tome sola.
func RequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(WithIP(r.Context(), clientip.From(r))))
	})
}
