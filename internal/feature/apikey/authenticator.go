package apikey

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
)

// AuthOptions configures the API authentication middleware.
type AuthOptions struct {
	// Limiter backs the rate limits (nil = in-memory).
	Limiter ratelimit.Limiter
	// PerKeyPerMin is the request budget per API key per minute (<=0: 120).
	PerKeyPerMin int
	// PerIPPerMin throttles requests per client IP before the key lookup so
	// that key guessing cannot be used to hammer the database (<=0: 10x
	// PerKeyPerMin; it only needs to stop floods, not normal clients).
	PerIPPerMin int
}

// Authenticator is the /api/v1 authentication middleware set.
type Authenticator struct {
	svc    *Service
	ipLim  func(http.Handler) http.Handler
	keyLim func(http.Handler) http.Handler
}

// NewAuthenticator builds the middleware. Create it once: every limiter gets its
// own counter scope.
func NewAuthenticator(svc *Service, opts AuthOptions) *Authenticator {
	if opts.Limiter == nil {
		opts.Limiter = ratelimit.NewMemory()
	}
	if opts.PerKeyPerMin <= 0 {
		opts.PerKeyPerMin = 120
	}
	if opts.PerIPPerMin <= 0 {
		opts.PerIPPerMin = opts.PerKeyPerMin * 10
	}
	a := &Authenticator{svc: svc}
	a.ipLim = opts.Limiter.LimitBy(opts.PerIPPerMin, time.Minute, nil, tooManyRequests)
	a.keyLim = opts.Limiter.LimitBy(opts.PerKeyPerMin, time.Minute, func(r *http.Request) string {
		if k, ok := authctx.APIKeyFromContext(r.Context()); ok {
			return k.ID
		}
		return ""
	}, tooManyRequests)
	return a
}

func tooManyRequests(w http.ResponseWriter, r *http.Request) {
	if w.Header().Get("Retry-After") == "" {
		w.Header().Set("Retry-After", "60")
	}
	httpx.WriteAPIError(w, r, http.StatusTooManyRequests, "rate_limited",
		"Superaste el límite de peticiones. Reintenta cuando indique la cabecera Retry-After.")
}

// Middleware chains: per-IP flood guard -> key authentication -> per-key rate limit.
func (a *Authenticator) Middleware(next http.Handler) http.Handler {
	authed := a.authenticate(a.keyLim(next))
	return a.ipLim(authed)
}

func (a *Authenticator) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := bearerToken(r)
		if !ok {
			unauthorized(w, r, "missing_api_key", "Falta la cabecera Authorization: Bearer <api key>.")
			return
		}
		p, err := a.svc.Authenticate(r.Context(), raw)
		switch {
		case err == nil:
		case errors.Is(err, ErrKeyExpired):
			unauthorized(w, r, "api_key_expired", "La API key expiró.")
			return
		case errors.Is(err, ErrKeyRevoked):
			unauthorized(w, r, "api_key_revoked", "La API key fue revocada.")
			return
		case errors.Is(err, ErrInvalidKey):
			unauthorized(w, r, "invalid_api_key", "API key inválida.")
			return
		default:
			slog.Error("api key authenticate", "err", err, "path", r.URL.Path)
			httpx.WriteAPIInternalError(w, r)
			return
		}
		next.ServeHTTP(w, r.WithContext(withPrincipal(r.Context(), p)))
	})
}

func unauthorized(w http.ResponseWriter, r *http.Request, code, msg string) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
	httpx.WriteAPIError(w, r, http.StatusUnauthorized, code, msg)
}

// bearerToken extracts the credential of "Authorization: Bearer <token>".
func bearerToken(r *http.Request) (string, bool) {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	const scheme = "bearer "
	if len(h) <= len(scheme) || !strings.EqualFold(h[:len(scheme)], scheme) {
		return "", false
	}
	tok := strings.TrimSpace(h[len(scheme):])
	return tok, tok != ""
}

type principalKey struct{}

// withPrincipal injects the key's identity so downstream code works unchanged:
//   - authctx.User carries the key's CREATOR (services and FKs such as
//     clients.created_by need a real user id);
//   - orgctx.OrgMember carries the key's organization with the pseudo-role
//     orgctx.RoleAPIKey, so scope.RequireOrg succeeds and role-based web
//     permissions can never be mistaken for an owner/admin;
//   - authctx.APIKey tells audit/authorization code that the actor is the key.
func withPrincipal(ctx context.Context, p Principal) context.Context {
	ctx = authctx.WithUser(ctx, authctx.User{ID: p.ActorUserID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{
		OrgID: p.OrgID, OrgName: p.OrgName, OrgSlug: p.OrgSlug, UserID: p.ActorUserID, Role: orgctx.RoleAPIKey,
	})
	ctx = authctx.WithAPIKey(ctx, authctx.APIKey{ID: p.KeyID, Name: p.Name, Prefix: p.Prefix, Scope: p.Scope})
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalFromContext returns the authenticated API principal.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// RequireWrite rejects requests whose key has the read-only scope (403).
func RequireWrite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := PrincipalFromContext(r.Context())
		if !ok {
			unauthorized(w, r, "missing_api_key", "Falta la cabecera Authorization: Bearer <api key>.")
			return
		}
		if !p.CanWrite() {
			httpx.WriteAPIForbidden(w, r, "insufficient_scope",
				"Esta API key es de solo lectura (scope \"read\"); este endpoint requiere \"read_write\".")
			return
		}
		next.ServeHTTP(w, r)
	})
}
