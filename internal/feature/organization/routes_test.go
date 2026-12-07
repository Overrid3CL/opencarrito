package organization

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/go-chi/chi/v5"
)

type roleResolver struct{ role string }

func (s roleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: s.role}, nil
}

// settingsStatus sends one request to the real /settings routes as a member of
// the given system role and returns the status code. A handler panic (the
// handlers are wired with empty dependencies) counts as "reached": the only
// thing asserted here is whether the permission gate let the request through.
func settingsStatus(t *testing.T, role, method, path string) (status int) {
	t.Helper()
	return settingsStatusAs(t, roleResolver{role: role}, method, path)
}

// settingsStatusAs is settingsStatus for an arbitrary membership resolver.
func settingsStatusAs(t *testing.T, resolver orgctx.OrgResolver, method, path string) (status int) {
	t.Helper()
	cfg := config.Config{Session: config.SessionConfig{Secret: "test"}}
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme"}}
	h := NewHandler(NewService(repo, cfg, nil), cfg, HandlerDeps{})
	secret := []byte("test")

	r := chi.NewRouter()
	RegisterSettingsRoutes(r, h, resolver, secret, false)

	req := httptest.NewRequest(method, path, strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	cookies := httptest.NewRecorder()
	orgcookie.Set(cookies, "org-1", secret, false)
	for _, c := range cookies.Result().Cookies() {
		req.AddCookie(c)
	}

	rec := httptest.NewRecorder()
	defer func() {
		if recover() != nil {
			status = http.StatusInternalServerError
		}
	}()
	r.ServeHTTP(rec, req)
	return rec.Code
}

// TestSettingsRoutes_PermissionMatrix pins, per system role, which /settings
// routes answer 403. It is the regression test of the role -> permission
// migration: owner and admin reach everything except that admin cannot delete
// the organization, and member reaches nothing.
func TestSettingsRoutes_PermissionMatrix(t *testing.T) {
	routes := []struct {
		method, path string
		ownerOnly    bool
	}{
		{http.MethodGet, "/settings/", false},
		{http.MethodGet, "/settings/general", false},
		{http.MethodPost, "/settings/general", false},
		{http.MethodGet, "/settings/modules", false},
		{http.MethodPost, "/settings/modules", false},
		{http.MethodPost, "/settings/modules/flag", false},
		{http.MethodGet, "/settings/taxes", false},
		{http.MethodPost, "/settings/taxes", false},
		{http.MethodPost, "/settings/taxes/delete", false},
		{http.MethodGet, "/settings/members", false},
		{http.MethodPost, "/settings/members/invite", false},
		{http.MethodPost, "/settings/members/role", false},
		{http.MethodPost, "/settings/members/remove", false},
		{http.MethodPost, "/settings/members/revoke", false},
		{http.MethodGet, "/settings/roles", false},
		{http.MethodGet, "/settings/roles/r1", false},
		{http.MethodPost, "/settings/roles", false},
		{http.MethodPost, "/settings/roles/r1", false},
		{http.MethodPost, "/settings/roles/r1/permissions", false},
		{http.MethodPost, "/settings/roles/r1/delete", false},
		{http.MethodGet, "/settings/danger", false},
		{http.MethodPost, "/settings/danger/delete", true},
	}
	for _, rt := range routes {
		for _, role := range []string{orgctx.RoleOwner, orgctx.RoleAdmin, orgctx.RoleMember, orgctx.RoleAPIKey, ""} {
			wantForbidden := role != orgctx.RoleOwner && (role != orgctx.RoleAdmin || rt.ownerOnly)
			got := settingsStatus(t, role, rt.method, rt.path)
			if (got == http.StatusForbidden) != wantForbidden {
				t.Errorf("%s %s as %q: status %d, wantForbidden=%v", rt.method, rt.path, role, got, wantForbidden)
			}
		}
	}
}

type customRoleResolver struct{ roleID, base string }

func (s customRoleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: s.base, RoleID: s.roleID}, nil
}

type staticGrants map[string][]string

func (g staticGrants) RoleGrants(_ context.Context, roleID string) ([]string, error) {
	return g[roleID], nil
}

// A custom role that only holds the team keys manages members and roles and
// nothing else: the team section does not depend on settings.manage, and the
// rest of /settings stays closed to it.
func TestSettingsRoutes_TeamOnlyCustomRole(t *testing.T) {
	appmw.ConfigureGrants(permission.NewCachedGrants(staticGrants{
		"role-team":   {PermTeamView, PermTeamManage},
		"role-viewer": {PermTeamView},
	}))
	t.Cleanup(func() { appmw.ConfigureGrants(nil) })

	team := customRoleResolver{roleID: "role-team", base: orgctx.RoleMember}
	viewer := customRoleResolver{roleID: "role-viewer", base: orgctx.RoleMember}

	cases := []struct {
		name         string
		resolver     orgctx.OrgResolver
		method, path string
		forbidden    bool
	}{
		{"team reads members", team, http.MethodGet, "/settings/members", false},
		{"team invites", team, http.MethodPost, "/settings/members/invite", false},
		{"team reads roles", team, http.MethodGet, "/settings/roles", false},
		{"team creates roles", team, http.MethodPost, "/settings/roles", false},
		{"team cannot open general", team, http.MethodGet, "/settings/general", true},
		{"team cannot save general", team, http.MethodPost, "/settings/general", true},
		{"team cannot open taxes", team, http.MethodGet, "/settings/taxes", true},
		{"team cannot open modules", team, http.MethodGet, "/settings/modules", true},
		{"team cannot open danger", team, http.MethodGet, "/settings/danger", true},
		{"team cannot delete org", team, http.MethodPost, "/settings/danger/delete", true},
		{"team cannot open the hub", team, http.MethodGet, "/settings/", true},
		{"viewer reads members", viewer, http.MethodGet, "/settings/members", false},
		{"viewer reads roles", viewer, http.MethodGet, "/settings/roles", false},
		{"viewer cannot invite", viewer, http.MethodPost, "/settings/members/invite", true},
		{"viewer cannot create roles", viewer, http.MethodPost, "/settings/roles", true},
		{"viewer cannot open general", viewer, http.MethodGet, "/settings/general", true},
	}
	for _, tc := range cases {
		got := settingsStatusAs(t, tc.resolver, tc.method, tc.path)
		if (got == http.StatusForbidden) != tc.forbidden {
			t.Errorf("%s: %s %s status %d, wantForbidden=%v", tc.name, tc.method, tc.path, got, tc.forbidden)
		}
	}
}
