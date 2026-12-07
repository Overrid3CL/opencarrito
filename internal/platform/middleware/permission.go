package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

// grants is the process-wide resolver installed by ConfigureGrants. It is global
// for the same reason inertia's nav readers are: the org middlewares are built
// by several routes.go files and changing their signatures would ripple through
// all of them.
var (
	grantsMu sync.RWMutex
	grants   = permission.NewCachedGrants(nil)
)

// ConfigureGrants installs the process-wide grants resolver. It is the wiring
// point for custom organization roles (RBAC step 2): cmd/api builds
// permission.NewCachedGrants(reader) with a database-backed GrantsReader and
// passes it here. Until then the default resolver has no reader and every
// membership resolves to the permission set of its system role. Passing nil
// restores that default.
func ConfigureGrants(cg *permission.CachedGrants) {
	if cg == nil {
		cg = permission.NewCachedGrants(nil)
	}
	grantsMu.Lock()
	defer grantsMu.Unlock()
	grants = cg
}

func grantsResolver() *permission.CachedGrants {
	grantsMu.RLock()
	defer grantsMu.RUnlock()
	return grants
}

// withGrants resolves the permission set of a member and attaches it to Perms.
//
// It is the single place where org middlewares enrich a resolved membership, so
// every route that puts an orgctx.OrgMember in context sees the same data. When
// the resolver fails, system roles keep their set (they never need the
// database) and a custom role keeps the last set resolved for it, or none: a
// database hiccup must not turn a restricted custom role into its base role.
func withGrants(ctx context.Context, m orgctx.OrgMember) orgctx.OrgMember {
	set, err := grantsResolver().SetFor(ctx, m.RoleID, m.Role)
	if err != nil {
		slog.Warn("permission grants fallback", "err", err, "org", m.OrgID, "user", m.UserID, "role_id", m.RoleID, "base_role", m.Role)
	}
	m.Perms = set
	return m
}

// RequirePermission gates a route on a single permission key. It must run after
// a middleware that puts an orgctx.OrgMember in context (RequireOrgMember,
// RequireTenant, OptionalActiveOrg or RequireActiveOrg); without one it answers
// 403.
//
// Denials use the existing error page for Inertia/browser requests and the JSON
// error envelope (httpx.WriteAPIForbidden) for /api/ paths and API-key requests.
// Authorization is decided by permission.MemberCan: resolved Perms when present,
// the system-role set otherwise, so the gate is never stricter than the role
// gate it replaces.
func RequirePermission(key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			member, ok := orgctx.OrgMemberFromContext(r.Context())
			if !ok || !permission.MemberCan(member, key) {
				forbidPermission(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func forbidPermission(w http.ResponseWriter, r *http.Request) {
	if isAPIRequest(r) {
		httpx.WriteAPIForbidden(w, r, "forbidden", "No tienes permiso para realizar esta acción.")
		return
	}
	inertia.RenderForbidden(w, r, "No tienes permisos para realizar esta acción.")
}

func isAPIRequest(r *http.Request) bool {
	if _, ok := authctx.APIKeyFromContext(r.Context()); ok {
		return true
	}
	return strings.HasPrefix(r.URL.Path, "/api/")
}
