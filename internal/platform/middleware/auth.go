package middleware

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	gonertia "github.com/romsar/gonertia/v2"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

func RequireAuth(store *session.Store, resolver authctx.Resolver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Browser sessions only (cookie). The public API (/api/v1) does not go
			// through here: it authenticates with API keys (internal/feature/apikey).
			rec, ok := store.Get(r)
			if !ok {
				if gonertia.IsInertiaRequest(r) {
					w.Header().Set("X-Inertia-Location", "/login")
					w.WriteHeader(http.StatusConflict)
					return
				}
				nextURL := url.QueryEscape(r.URL.RequestURI())
				http.Redirect(w, r, "/login?next="+nextURL, http.StatusFound)
				return
			}
			store.Touch(w, r, rec)

			user := authctx.User{ID: rec.UserID}
			if resolver != nil {
				if u, err := resolver.Resolve(r.Context(), rec.UserID); err == nil {
					user = u
				}
			}
			ctx := withSessionContext(r.Context(), user, rec)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// withSessionContext stores the resolved user and, for support sessions started
// by a platform admin, the impersonation info (read by DenyImpersonation and the
// shared Inertia props).
func withSessionContext(ctx context.Context, user authctx.User, rec session.Record) context.Context {
	ctx = authctx.WithUser(ctx, user)
	if rec.ImpersonatorID != "" {
		ctx = authctx.WithImpersonation(ctx, authctx.Impersonation{
			ImpersonatorID: rec.ImpersonatorID,
			ExpiresAt:      rec.ExpiresAt,
		})
	}
	return ctx
}

func OptionalAuth(store *session.Store, resolver authctx.Resolver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rec, ok := store.Get(r); ok {
				store.Touch(w, r, rec)
				user := authctx.User{ID: rec.UserID}
				if resolver != nil {
					if u, err := resolver.Resolve(r.Context(), rec.UserID); err == nil {
						user = u
					}
				}
				r = r.WithContext(withSessionContext(r.Context(), user, rec))
			}
			next.ServeHTTP(w, r)
		})
	}
}
