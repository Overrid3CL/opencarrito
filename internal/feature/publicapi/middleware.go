package publicapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
)

const (
	msgMissingKey       = "Falta la cabecera X-Opencarrito-Key."
	msgInvalidKey       = "La clave publicable no es válida."
	msgOriginNotAllowed = "Este dominio no está autorizado para esta tienda. Agrégalo en Configuración → Tienda."
	msgRateLimited      = "Demasiadas peticiones. Intenta de nuevo en un momento."
	msgMethodNotAllowed = "El método no está permitido."
)

type resolvedKeyContextKey struct{}

func (f *Feature) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimSpace(r.Header.Get(KeyHeader))
		if raw == "" {
			httpx.WriteAPIError(w, r, http.StatusUnauthorized, "missing_key", msgMissingKey)
			return
		}
		info, err := f.stores.ResolveKey(r.Context(), raw)
		switch {
		case err == nil:
		case errors.Is(err, store.ErrInvalidKey):
			httpx.WriteAPIError(w, r, http.StatusUnauthorized, "invalid_key", msgInvalidKey)
			return
		default:
			slog.Error("public api key", "err", err, "path", r.URL.Path)
			httpx.WriteAPIInternalError(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), resolvedKeyContextKey{}, info)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (f *Feature) authorizeOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, ok := r.Context().Value(resolvedKeyContextKey{}).(store.KeyInfo)
		if !ok {
			httpx.WriteAPIInternalError(w, r)
			return
		}
		origin := r.Header.Get("Origin")
		var host string
		if origin != "" {
			normalized, err := store.NormalizeHost(origin)
			if err != nil {
				httpx.WriteAPIError(w, r, http.StatusForbidden, "origin_not_allowed", msgOriginNotAllowed)
				return
			}
			allowed, err := f.stores.HostAllowed(r.Context(), info.OrgID, normalized, info.Livemode)
			if err != nil {
				slog.Error("public api origin", "err", err, "path", r.URL.Path)
				httpx.WriteAPIInternalError(w, r)
				return
			}
			if !allowed {
				httpx.WriteAPIError(w, r, http.StatusForbidden, "origin_not_allowed", msgOriginNotAllowed)
				return
			}
			host = normalized
		}
		p := Principal{OrgID: info.OrgID, Livemode: info.Livemode, OriginHost: host}
		next.ServeHTTP(w, r.WithContext(withPrincipal(r.Context(), p)))
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Opencarrito-Key")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func tooManyRequests(w http.ResponseWriter, r *http.Request) {
	if w.Header().Get("Retry-After") == "" {
		w.Header().Set("Retry-After", "60")
	}
	httpx.WriteAPIError(w, r, http.StatusTooManyRequests, "rate_limited", msgRateLimited)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	httpx.WriteAPINotFound(w, r)
}

func methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	httpx.WriteAPIError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", msgMethodNotAllowed)
}
