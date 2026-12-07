package middleware

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
)

// RequirePlatformRole gates access by the user's GLOBAL platform role
// (authctx.User.Role), NOT their role within an organization. For tenant-scoped
// authorization (admin/owner of the active org) use RequireOrgMember instead;
// mixing them up is a foot-gun (AC-08).
func RequirePlatformRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := authctx.UserFromContext(r.Context())
			if !ok || user.Role != role {
				inertia.RenderForbidden(w, r, "No tienes permisos para acceder a esta sección.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireRole is a deprecated alias for RequirePlatformRole. Prefer the explicit
// name to avoid confusing platform roles with organization roles.
func RequireRole(role string) func(http.Handler) http.Handler {
	return RequirePlatformRole(role)
}
