package server

import (
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// activeOrgRecoverer devuelve la estrategia de recuperación de RequireActiveOrg.
// Solo aplica en single-tenant (MULTITENANT=false): si el usuario llega sin
// cookie de org válida (expirada o borrada) se le reasigna la organización por
// defecto, igual que hace el PostLoginHook. En multitenant devuelve nil: el
// usuario sin org va al onboarding.
func activeOrgRecoverer(cfg config.Config, org *organization.Feature) appmw.ActiveOrgRecoverer {
	if cfg.Multitenant || org == nil || org.Service == nil || org.Resolver == nil {
		return nil
	}
	secret := []byte(cfg.Session.Secret)
	secure := cfg.CookiesSecure()
	return func(w http.ResponseWriter, r *http.Request, userID string) (orgctx.OrgMember, bool) {
		def, err := org.Service.EnsureDefaultOrg(r.Context(), userID)
		if err != nil {
			slog.Error("recover default org", "err", err, "user", userID)
			return orgctx.OrgMember{}, false
		}
		member, err := org.Resolver.ResolveMember(r.Context(), userID, def.ID)
		if err != nil {
			slog.Error("resolve default org member", "err", err, "user", userID, "org", def.ID)
			return orgctx.OrgMember{}, false
		}
		orgcookie.Set(w, def.ID, secret, secure)
		return member, true
	}
}
