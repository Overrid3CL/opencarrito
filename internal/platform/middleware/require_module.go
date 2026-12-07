package middleware

import (
	"context"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// OrgModulesReader supplies enabled optional modules for an organization.
type OrgModulesReader interface {
	EnabledModulesForOrg(ctx context.Context, orgID string) ([]string, error)
}

// RequireModule blocks the request when the active org has not enabled moduleCode.
// Must run after RequireAuth and OptionalActiveOrg (or RequireTenant).
func RequireModule(reader OrgModulesReader, moduleCode string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			member, ok := orgctx.OrgMemberFromContext(r.Context())
			if !ok {
				redirectToClients(w, r)
				return
			}
			if reader == nil {
				http.Redirect(w, r, "/settings/modules", http.StatusFound)
				return
			}
			enabled, err := reader.EnabledModulesForOrg(r.Context(), member.OrgID)
			if err != nil || !modules.IsEnabled(enabled, moduleCode) {
				http.Redirect(w, r, "/settings/modules", http.StatusFound)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
