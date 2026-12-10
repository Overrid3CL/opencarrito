package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

// The middleware test binary links no feature slice, so the central registry
// stays empty. The owner base role resolves to "every REGISTERED key"
// (permission.AllKnown), so the keys the assertions below use are registered
// here or the owner rows would pass vacuously.
func init() {
	permission.Register(
		permission.Definition{Key: "settings.manage", Label: "Configurar la organización"},
		permission.Definition{Key: "catalog.view", Label: "Ver catálogo"},
		permission.Definition{Key: "store.manage", Label: "Gestionar la tienda"},
		permission.Definition{Key: "reports.export", Label: "Exportar reportes"},
	)
}

// stubGrants is a GrantsReader returning a fixed set of keys per role.
type stubGrants struct {
	byRole map[string][]string
	err    error
}

func (s *stubGrants) RoleGrants(_ context.Context, roleID string) ([]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.byRole[roleID], nil
}

// useGrants installs a resolver for the duration of a test and restores the
// process-wide default afterwards (ConfigureGrants is global state).
func useGrants(t *testing.T, reader permission.GrantsReader) {
	t.Helper()
	ConfigureGrants(permission.NewCachedGrants(reader))
	t.Cleanup(func() { ConfigureGrants(nil) })
}

func okHandler(reached *bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*reached = true
		w.WriteHeader(http.StatusOK)
	})
}

func serve(h http.Handler, method, path string, member *orgctx.OrgMember, apiKey bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	ctx := authctx.WithUser(req.Context(), authctx.User{ID: "u1"})
	if member != nil {
		ctx = orgctx.WithOrgMember(ctx, *member)
	}
	if apiKey {
		ctx = authctx.WithAPIKey(ctx, authctx.APIKey{ID: "k1"})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req.WithContext(ctx))
	return rec
}

func TestRequirePermission(t *testing.T) {
	tests := []struct {
		name       string
		member     *orgctx.OrgMember
		key        string
		wantStatus int
	}{
		{"granted key reaches the handler", &orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleMember, Perms: map[string]struct{}{"store.manage": {}}}, "store.manage", http.StatusOK},
		{"missing key is forbidden", &orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleMember, Perms: map[string]struct{}{"store.manage": {}}}, "settings.manage", http.StatusForbidden},
		{"resolved empty set beats an admin base role", &orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleAdmin, Perms: map[string]struct{}{}}, "store.manage", http.StatusForbidden},
		{"unresolved perms fall back to the system role", &orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleAdmin}, "store.manage", http.StatusOK},
		{"no org member in context is forbidden", nil, "store.manage", http.StatusForbidden},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var reached bool
			rec := serve(RequirePermission(tc.key)(okHandler(&reached)), http.MethodGet, "/settings/store", tc.member, false)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status=%d want %d", rec.Code, tc.wantStatus)
			}
			if reached != (tc.wantStatus == http.StatusOK) {
				t.Fatalf("handler reached=%v", reached)
			}
		})
	}
}

func TestRequirePermission_SystemRolesMatrix(t *testing.T) {
	ConfigureGrants(nil)
	tests := []struct {
		role string
		key  string
		want bool
	}{
		{orgctx.RoleOwner, "settings.manage", true},
		{orgctx.RoleOwner, "reports.export", true},
		{orgctx.RoleAdmin, "settings.manage", true},
		{orgctx.RoleAdmin, "catalog.view", true},
		{orgctx.RoleMember, "catalog.view", true},
		{orgctx.RoleMember, "store.manage", false},
		{orgctx.RoleMember, "settings.manage", false},
		{orgctx.RoleAPIKey, "catalog.view", false},
		{"ghost", "catalog.view", false},
	}
	for _, tc := range tests {
		t.Run(tc.role+"/"+tc.key, func(t *testing.T) {
			var reached bool
			rec := serve(RequirePermission(tc.key)(okHandler(&reached)), http.MethodPost, "/settings/store",
				&orgctx.OrgMember{OrgID: "o", Role: tc.role}, false)
			if reached != tc.want {
				t.Fatalf("reached=%v want %v (status %d)", reached, tc.want, rec.Code)
			}
			if !tc.want && rec.Code != http.StatusForbidden {
				t.Fatalf("status=%d want 403", rec.Code)
			}
		})
	}
}

func TestRequirePermission_WebForbiddenIsNotTheAPIEnvelope(t *testing.T) {
	var reached bool
	rec := serve(RequirePermission("settings.manage")(okHandler(&reached)), http.MethodGet, "/settings",
		&orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleMember}, false)
	if rec.Code != http.StatusForbidden || reached {
		t.Fatalf("status=%d reached=%v", rec.Code, reached)
	}
	if strings.Contains(rec.Body.String(), `"code":"forbidden"`) {
		t.Fatalf("web requests must not get the API envelope: %s", rec.Body.String())
	}
}

func TestRequirePermission_APIGetsJSONEnvelope(t *testing.T) {
	member := &orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleAPIKey}
	cases := []struct {
		name   string
		path   string
		apiKey bool
	}{
		{"api path", "/api/v1/catalog", false},
		{"api key principal on any path", "/settings/store", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var reached bool
			rec := serve(RequirePermission("catalog.view")(okHandler(&reached)), http.MethodPost, tc.path, member, tc.apiKey)
			if rec.Code != http.StatusForbidden || reached {
				t.Fatalf("status=%d reached=%v", rec.Code, reached)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Fatalf("content-type=%q want JSON", ct)
			}
			var body struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON: %v (%s)", err, rec.Body.String())
			}
			if body.Error.Code != "forbidden" || body.Error.Message == "" {
				t.Fatalf("unexpected envelope: %+v", body)
			}
		})
	}
}

func TestWithGrants_DefaultResolverUsesSystemRoleSets(t *testing.T) {
	ConfigureGrants(nil)
	got := withGrants(context.Background(), orgctx.OrgMember{OrgID: "o", UserID: "u1", Role: orgctx.RoleMember})
	if got.Perms == nil || !got.Can("catalog.view") || got.Can("store.manage") {
		t.Fatalf("expected the member set, got %v", got.Perms)
	}
	if got.Role != orgctx.RoleMember || got.OrgID != "o" {
		t.Fatalf("withGrants must not alter the rest of the member: %+v", got)
	}
}

func TestWithGrants_ResolvesCustomRoleThroughTheReader(t *testing.T) {
	useGrants(t, &stubGrants{byRole: map[string][]string{"role-1": {"store.manage"}}})
	got := withGrants(context.Background(), orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleMember, RoleID: "role-1"})
	if !got.Can("store.manage") || got.Can("catalog.view") {
		t.Fatalf("expected exactly the reader keys, got %v", got.Perms)
	}
}

// A custom role built on "admin" must not become a full admin when its grants
// cannot be read: it is denied, and system roles are unaffected.
func TestWithGrants_ReaderErrorDeniesCustomRole(t *testing.T) {
	useGrants(t, &stubGrants{err: errors.New("boom")})
	custom := withGrants(context.Background(), orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleAdmin, RoleID: "role-1"})
	if custom.Perms == nil || len(custom.Perms) != 0 {
		t.Fatalf("expected an empty resolved set for the custom role, got %v", custom.Perms)
	}
	if permission.MemberCan(custom, "store.manage") {
		t.Fatal("custom role inherited its base role after a failed lookup")
	}
	system := withGrants(context.Background(), orgctx.OrgMember{OrgID: "o", Role: orgctx.RoleAdmin})
	if !system.Can("store.manage") {
		t.Fatalf("system admin lost its set when the reader fails: %v", system.Perms)
	}
}

func withOrgCookie(req *http.Request, orgID string, secret []byte) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, secret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	return rec
}

func TestOptionalActiveOrg_InjectsResolvedPerms(t *testing.T) {
	ConfigureGrants(nil)
	secret := []byte("test-secret")
	resolver := stubResolver{member: orgctx.OrgMember{OrgID: "org-abc", UserID: "u1", Role: orgctx.RoleAdmin}}
	var member orgctx.OrgMember
	h := OptionalActiveOrg(resolver, secret, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		member, _ = orgctx.OrgMemberFromContext(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := withOrgCookie(req, "org-abc", secret)
	h.ServeHTTP(rec, req)
	if !member.Can("settings.manage") || member.Can("reports.export") {
		t.Fatalf("expected the admin set in context, got %v", member.Perms)
	}
}

func TestRequireOrgMember_ResolvesPermsAndGatesWithRequirePermission(t *testing.T) {
	ConfigureGrants(nil)
	secret := []byte("test-secret")
	for _, tc := range []struct {
		role string
		want int
	}{
		{orgctx.RoleAdmin, http.StatusOK},
		{orgctx.RoleMember, http.StatusForbidden},
	} {
		t.Run(tc.role, func(t *testing.T) {
			resolver := stubResolver{member: orgctx.OrgMember{OrgID: "org-abc", UserID: "u1", Role: tc.role}}
			var reached bool
			h := RequireOrgMember(resolver, secret, false)(RequirePermission("settings.manage")(okHandler(&reached)))
			req := httptest.NewRequest(http.MethodGet, "/settings", nil)
			req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
			rec := withOrgCookie(req, "org-abc", secret)
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want %d", rec.Code, tc.want)
			}
		})
	}
}
