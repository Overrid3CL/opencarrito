package orgctx

import "context"

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
	// RoleAPIKey is the pseudo-role of an OrgMember injected for a request
	// authenticated with an API key (never stored in organization_members).
	// Authorization for such requests is decided by the key's scope, not by role.
	RoleAPIKey = "api_key"
)

// OrgMember is the active-organization identity placed in context by RequireOrgMember.
type OrgMember struct {
	OrgID   string
	OrgName string
	OrgSlug string
	// IndustryCode is the organization's industry (organizations.industry_code,
	// see internal/platform/industry). ResolveMember fills it from the same row
	// as OrgName; terminology.WithTerminology reads it to pick the vocabulary.
	// Empty (API-key principals, hand-built members) resolves like the default.
	IndustryCode string
	UserID       string
	Role    string // base role: owner|admin|member (or the api_key pseudo-role)
	// RoleID references a CUSTOM organization role (org_roles.id). It is empty
	// for members holding one of the system roles (owner, admin, member), whose
	// permission sets come from permission.LegacySetForRole, and for API keys.
	// ResolveMember fills it; permission.CachedGrants.SetFor reads it.
	RoleID string
	// Perms are the permission keys granted to the member, resolved by the org
	// middlewares right after ResolveMember. It is nil when never resolved
	// (tests that build a member by hand, API-key principals); callers must go
	// through permission.MemberCan, which falls back to the system-role set.
	//
	// The type is a plain map and not permission.Set on purpose: the permission
	// package imports orgctx, so the dependency cannot go the other way. Both
	// types are map[string]struct{}, so they are assignable without conversion.
	Perms map[string]struct{}
}

// Can reports whether the member was granted a permission key by the resolved
// Perms. It is nil-safe: unresolved Perms grant nothing here. Authorization
// code should use permission.MemberCan, which also handles the unresolved case.
func (m OrgMember) Can(key string) bool {
	if m.Perms == nil {
		return false
	}
	_, ok := m.Perms[key]
	return ok
}

type ctxKey int

const orgMemberKey ctxKey = iota

func WithOrgMember(ctx context.Context, m OrgMember) context.Context {
	return context.WithValue(ctx, orgMemberKey, m)
}

func OrgMemberFromContext(ctx context.Context) (OrgMember, bool) {
	m, ok := ctx.Value(orgMemberKey).(OrgMember)
	return m, ok
}

// OrgResolver looks up the member record for (userID, orgID).
type OrgResolver interface {
	ResolveMember(ctx context.Context, userID, orgID string) (OrgMember, error)
}
