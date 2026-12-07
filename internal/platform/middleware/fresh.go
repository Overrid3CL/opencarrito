package middleware

import (
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

func RequireFreshSession(store *session.Store, freshAge time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if freshAge <= 0 {
				next.ServeHTTP(w, r)
				return
			}
			rec, ok := store.Get(r)
			if !ok {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
			if time.Since(rec.CreatedAt) > freshAge {
				http.Redirect(w, r, "/login?error=stale_session&next="+r.URL.Path, http.StatusFound)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
