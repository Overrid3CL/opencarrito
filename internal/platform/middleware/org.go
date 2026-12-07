package middleware

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/go-chi/chi/v5"
)

const onboardingPath = "/onboarding/organization"

// TenantLister returns organization IDs the authenticated user belongs to.
type TenantLister interface {
	ListOrgIDsByUser(ctx context.Context, userID string) ([]string, error)
}

func tenantPathAllowed(path string) bool {
	switch path {
	case onboardingPath, "/invitations/accept", "/logout":
		return true
	default:
		return false
	}
}

// RequireTenant blocks authenticated users without an organization until they
// complete onboarding. Users with orgs but no active-org cookie get the first org
// selected automatically. Must run after RequireAuth and before OptionalActiveOrg.
func RequireTenant(lister TenantLister, resolver orgctx.OrgResolver, secret []byte, secure bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if tenantPathAllowed(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			user, ok := authctx.UserFromContext(r.Context())
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			orgIDs, err := lister.ListOrgIDsByUser(r.Context(), user.ID)
			if err != nil {
				slog.Error("require tenant list orgs", "err", err, "user", user.ID, "path", r.URL.Path)
				inertia.RenderServerErrorErr(w, r, err)
				return
			}
			if len(orgIDs) == 0 {
				http.Redirect(w, r, onboardingPath, http.StatusFound)
				return
			}
			orgID := orgcookie.Get(r, secret)
			if orgID != "" {
				if member, err := resolver.ResolveMember(r.Context(), user.ID, orgID); err == nil {
					ctx := orgctx.WithOrgMember(r.Context(), withGrants(r.Context(), member))
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
				orgcookie.Clear(w, secure)
			}
			orgID = orgIDs[0]
			orgcookie.Set(w, orgID, secret, secure)
			member, err := resolver.ResolveMember(r.Context(), user.ID, orgID)
			if err != nil {
				http.Redirect(w, r, onboardingPath, http.StatusFound)
				return
			}
			ctx := orgctx.WithOrgMember(r.Context(), withGrants(r.Context(), member))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalActiveOrg reads the active-org cookie and, when set, validates membership
// and injects orgctx.OrgMember. Empty or invalid cookie leaves the context without OrgMember
// (use RequireActiveOrg after it on routes that serve tenant data).
// Invalid cookies are cleared. Must run after RequireAuth.
func OptionalActiveOrg(resolver orgctx.OrgResolver, secret []byte, secure bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(orgcookie.CookieName)
			if err != nil || c.Value == "" {
				next.ServeHTTP(w, r)
				return
			}
			orgID := orgcookie.Get(r, secret)
			if orgID == "" {
				orgcookie.Clear(w, secure)
				next.ServeHTTP(w, r)
				return
			}
			user, ok := authctx.UserFromContext(r.Context())
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			member, err := resolver.ResolveMember(r.Context(), user.ID, orgID)
			if err != nil {
				orgcookie.Clear(w, secure)
				next.ServeHTTP(w, r)
				return
			}
			ctx := orgctx.WithOrgMember(r.Context(), withGrants(r.Context(), member))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ActiveOrgRecoverer intenta restaurar la organización activa de un usuario
// autenticado que llegó sin ella (p. ej. cookie de org expirada en modo
// single-tenant). Devuelve el OrgMember ya validado o false si no puede.
type ActiveOrgRecoverer func(w http.ResponseWriter, r *http.Request, userID string) (orgctx.OrgMember, bool)

// RequireActiveOrg garantiza que el handler siguiente solo se ejecute con una
// organización activa (membresía ya validada) en el contexto. Es la barrera que
// impide que un feature con datos de tenant consulte sin filtro de organización.
//
// Sin organización activa:
//   - multitenant: redirige al onboarding (el usuario crea o elige un workspace).
//   - single-tenant (multitenant=false): llama a recoverFn (si no es nil) para
//     restaurar la organización por defecto; si no puede, responde 403.
//
// Debe ejecutarse después de RequireAuth y de OptionalActiveOrg/RequireTenant.
// No aplicar a rutas de onboarding, invitaciones ni logout.
func RequireActiveOrg(multitenant bool, recoverFn ActiveOrgRecoverer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if m, ok := orgctx.OrgMemberFromContext(r.Context()); ok && m.OrgID != "" {
				next.ServeHTTP(w, r)
				return
			}
			if multitenant {
				http.Redirect(w, r, onboardingPath, http.StatusSeeOther)
				return
			}
			if user, ok := authctx.UserFromContext(r.Context()); ok && recoverFn != nil {
				if m, ok := recoverFn(w, r, user.ID); ok && m.OrgID != "" {
					next.ServeHTTP(w, r.WithContext(orgctx.WithOrgMember(r.Context(), withGrants(r.Context(), m))))
					return
				}
			}
			forbid(w, r)
		})
	}
}

// RequireOrgMember resolves the active organization from the URL param "orgID"
// (falling back to the active-org cookie) and verifies the caller is a member.
// If allowedRoles is non-empty, the member's base role must be one of them.
// Prefer leaving it empty and gating routes with RequirePermission: permissions,
// not roles, are the authorization unit (see internal/platform/permission).
// Must run after RequireAuth so authctx.User is already in context.
func RequireOrgMember(resolver orgctx.OrgResolver, secret []byte, secure bool, allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := authctx.UserFromContext(r.Context())
			if !ok {
				forbid(w, r)
				return
			}
			orgID := chi.URLParam(r, "orgID")
			if orgID == "" {
				orgID = orgcookie.Get(r, secret)
			}
			if orgID == "" {
				redirectToClients(w, r)
				return
			}
			member, err := resolver.ResolveMember(r.Context(), user.ID, orgID)
			if err != nil {
				redirectToClients(w, r)
				return
			}
			if len(allowedRoles) > 0 && !roleAllowed(member.Role, allowedRoles) {
				forbid(w, r)
				return
			}
			ctx := orgctx.WithOrgMember(r.Context(), withGrants(r.Context(), member))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func roleAllowed(role string, allowed []string) bool {
	for _, a := range allowed {
		if a == role {
			return true
		}
	}
	return false
}

func forbid(w http.ResponseWriter, r *http.Request) {
	inertia.RenderForbidden(w, r, "No tienes permisos para acceder a este recurso de la organización.")
}

func redirectToClients(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/clients", http.StatusFound)
}
