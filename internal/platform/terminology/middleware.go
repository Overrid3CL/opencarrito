package terminology

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// WithTerminology injects the terminology resolver of the active organization.
// It must be mounted after the middleware that puts the OrgMember in context
// (appmw.RequireTenant / appmw.OptionalActiveOrg); without an organization, or
// without a loader, it passes through and handlers get the defaults-only
// resolver.
//
// The industry code travels in the OrgMember (ResolveMember fills it from the
// same row that already carries the organization name), so resolving terms
// costs no query of its own.
func WithTerminology(loader StoreLoader) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			member, ok := orgctx.OrgMemberFromContext(r.Context())
			if !ok || loader == nil {
				next.ServeHTTP(w, r)
				return
			}
			res := NewResolver(loader, member.OrgID, member.IndustryCode)
			next.ServeHTTP(w, r.WithContext(WithResolver(r.Context(), res)))
		})
	}
}
