package apikey

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/security"
	"github.com/go-chi/chi/v5"
)

func init() {
	_ = inertia.Init(config.Config{})
}

// roleResolver resolves every (user, org) to a member with a fixed role.
type roleResolver struct{ role string }

func (r roleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role}, nil
}

var testSecret = []byte("test-secret-test-secret-test-secret")

// settingsRouter mounts the real settings routes behind the real RequireOrgMember
// for a user whose role in the organization is `role`.
func settingsRouter(svc *Service, role string) http.Handler {
	h := NewHandler(svc, config.Config{})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: "u1"})
			ctx = security.ContextWithToken(ctx, "tok")
			// The service sees the same membership the middleware resolves.
			ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "org1", UserID: "u1", Role: role})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	RegisterSettingsRoutes(r, h, roleResolver{role: role}, testSecret, false)
	return r
}

func settingsReq(method, path string, form url.Values) *http.Request {
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	rec := httptest.NewRecorder()
	req.Header.Set("X-Inertia", "true")
	orgcookie.Set(rec, "org1", testSecret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	return req
}

func TestSettings_MemberGets403OnEveryRoute(t *testing.T) {
	svc, repo, _ := newTestService()
	created, err := svc.Create(ctxFor("org1", "u1", "owner"), CreateInput{Name: "k", Scope: ScopeRead})
	if err != nil {
		t.Fatal(err)
	}
	h := settingsRouter(svc, "member")
	cases := []struct {
		method, path string
		form         url.Values
	}{
		{http.MethodGet, "/settings/api-keys/", nil},
		{http.MethodPost, "/settings/api-keys/", url.Values{"name": {"x"}, "scope": {"read"}}},
		{http.MethodPost, "/settings/api-keys/" + created.Key.ID + "/revoke", nil},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(tc.method, tc.path, tc.form))
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: member must get 403, got %d", tc.method, tc.path, rec.Code)
		}
	}
	if len(repo.keys) != 1 || repo.keys[created.Key.ID].RevokedAt != nil {
		t.Fatalf("a forbidden member must not create or revoke keys: %+v", repo.keys)
	}
}

func TestSettings_AdminAndOwnerCanManage(t *testing.T) {
	for _, role := range []string{"owner", "admin"} {
		svc, repo, _ := newTestService()
		h := settingsRouter(svc, role)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(http.MethodGet, "/settings/api-keys/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s index: %d", role, rec.Code)
		}

		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/api-keys/", url.Values{"name": {"ERP"}, "scope": {"read_write"}}))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s create: %d %s", role, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: the response carrying the key must be no-store", role)
		}
		if len(repo.keys) != 1 {
			t.Fatalf("%s: key not created", role)
		}
		var plaintext, id string
		for kid, h := range repo.hashes {
			id = kid
			_ = h
		}
		// The full key is in the creation response exactly once.
		body := rec.Body.String()
		prefix := repo.keys[id].Prefix
		if !strings.Contains(body, prefix) {
			t.Fatalf("%s: creation response must include the key (prefix %q missing)", role, prefix)
		}
		plaintext = extractKey(body, `"key":"`+prefix)
		if !LooksLikeKey(plaintext) || HashKey(plaintext) != repo.hashes[id] {
			t.Fatalf("%s: creation response key does not match the stored hash: %q", role, plaintext)
		}

		// Listing again never shows it.
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(http.MethodGet, "/settings/api-keys/", nil))
		if strings.Contains(rec.Body.String(), plaintext) {
			t.Fatalf("%s: the key must only be shown at creation", role)
		}

		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/api-keys/"+id+"/revoke", nil))
		if rec.Code != http.StatusSeeOther && rec.Code != http.StatusFound {
			t.Fatalf("%s revoke: %d", role, rec.Code)
		}
		if repo.keys[id].RevokedAt == nil {
			t.Fatalf("%s: key not revoked", role)
		}
	}
}

// extractKey finds the full key (starting with prefix) inside an HTML/JSON body.

func isKeyChar(c byte) bool {
	return c == '_' || c == '-' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func TestSettings_CreateValidation(t *testing.T) {
	svc, repo, _ := newTestService()
	h := settingsRouter(svc, "owner")
	past := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339) // before the fixed test clock
	cases := []struct {
		name string
		form url.Values
	}{
		{"empty name", url.Values{"name": {""}, "scope": {"read"}}},
		{"bad scope", url.Values{"name": {"x"}, "scope": {"root"}}},
		{"past expiry", url.Values{"name": {"x"}, "scope": {"read"}, "expires_at": {past}}},
		{"garbage expiry", url.Values{"name": {"x"}, "scope": {"read"}, "expires_at": {"mañana"}}},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/api-keys/", tc.form))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d want 422", tc.name, rec.Code)
		}
	}
	if len(repo.keys) != 0 {
		t.Fatalf("invalid requests must not create keys: %d", len(repo.keys))
	}
}

func TestSettings_RevokeUnknownIs404(t *testing.T) {
	svc, _, _ := newTestService()
	rec := httptest.NewRecorder()
	settingsRouter(svc, "owner").ServeHTTP(rec, settingsReq(http.MethodPost, "/settings/api-keys/nope/revoke", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d want 404", rec.Code)
	}
}
func extractKey(body, marker string) string {
	i := strings.Index(body, marker)
	if i < 0 {
		return ""
	}
	i += len(`"key":"`)
	j := i
	for j < len(body) && isKeyChar(body[j]) {
		j++
	}
	return body[i:j]
}

// The api_key pseudo-role and unknown roles hold no apikey.manage permission, so
// every settings route answers 403 for them too (permission gate, not a role list).
func TestSettings_NonManagerRolesGet403(t *testing.T) {
	svc, _, _ := newTestService()
	for _, role := range []string{orgctx.RoleAPIKey, "", "viewer"} {
		h := settingsRouter(svc, role)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, settingsReq(http.MethodGet, "/settings/api-keys/", nil))
		if rec.Code != http.StatusForbidden {
			t.Errorf("role %q: want 403, got %d", role, rec.Code)
		}
	}
}

func TestRequireManager_UsesThePermission(t *testing.T) {
	cases := []struct {
		name   string
		member orgctx.OrgMember
		want   bool
	}{
		{"owner", orgctx.OrgMember{OrgID: "org1", UserID: "u1", Role: orgctx.RoleOwner}, true},
		{"admin", orgctx.OrgMember{OrgID: "org1", UserID: "u1", Role: orgctx.RoleAdmin}, true},
		{"member", orgctx.OrgMember{OrgID: "org1", UserID: "u1", Role: orgctx.RoleMember}, false},
		{"resolved perms with the key", orgctx.OrgMember{OrgID: "org1", UserID: "u1", Role: orgctx.RoleMember, Perms: map[string]struct{}{PermManage: {}}}, true},
		{"resolved perms without the key", orgctx.OrgMember{OrgID: "org1", UserID: "u1", Role: orgctx.RoleAdmin, Perms: map[string]struct{}{}}, false},
	}
	for _, tc := range cases {
		ctx := orgctx.WithOrgMember(authctx.WithUser(context.Background(), authctx.User{ID: "u1"}), tc.member)
		_, err := requireManager(ctx)
		if (err == nil) != tc.want {
			t.Errorf("%s: err=%v, want allowed=%v", tc.name, err, tc.want)
		}
	}
}
