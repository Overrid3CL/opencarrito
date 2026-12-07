package organization

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

type settingsResolver struct {
	role string
}

func (s settingsResolver) ResolveMember(ctx context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: s.role}, nil
}

// settingsGate mirrors the /settings group gate: membership plus settings.manage.
func settingsGate(resolver orgctx.OrgResolver, secret []byte) func(http.Handler) http.Handler {
	member := appmw.RequireOrgMember(resolver, secret, false)
	perm := appmw.RequirePermission(PermSettingsManage)
	return func(next http.Handler) http.Handler { return member(perm(next)) }
}

func TestSettingsGeneral_AdminAllowed(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme"}}
	h := NewHandler(NewService(repo, config.Config{Session: config.SessionConfig{Secret: "test"}}, nil), config.Config{Session: config.SessionConfig{Secret: "test"}}, HandlerDeps{})
	secret := []byte("test")
	handler := settingsGate(settingsResolver{role: "admin"}, secret)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h.ShowSettingsGeneral(w, r)
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/settings/general", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, "org-1", secret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin: status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestSettingsGeneral_MemberForbidden(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme"}}
	h := NewHandler(NewService(repo, config.Config{Session: config.SessionConfig{Secret: "test"}}, nil), config.Config{Session: config.SessionConfig{Secret: "test"}}, HandlerDeps{})
	secret := []byte("test")
	handler := settingsGate(settingsResolver{role: "member"}, secret)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h.ShowSettingsGeneral(w, r)
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/settings/general", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, "org-1", secret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("member: expected 403, got %d", rec.Code)
	}
}

func TestSettingsModules_AdminAllowed(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme"}}
	h := NewHandler(NewService(repo, config.Config{Session: config.SessionConfig{Secret: "test"}}, nil), config.Config{Session: config.SessionConfig{Secret: "test"}}, HandlerDeps{})
	secret := []byte("test")
	handler := settingsGate(settingsResolver{role: "admin"}, secret)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h.ShowSettingsModules(w, r)
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/settings/modules", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, "org-1", secret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin modules: status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestSettingsModules_MemberForbidden(t *testing.T) {
	repo := &settingsMockRepo{org: Organization{ID: "org-1", Name: "Acme", Slug: "acme"}}
	h := NewHandler(NewService(repo, config.Config{Session: config.SessionConfig{Secret: "test"}}, nil), config.Config{Session: config.SessionConfig{Secret: "test"}}, HandlerDeps{})
	secret := []byte("test")
	handler := settingsGate(settingsResolver{role: "member"}, secret)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h.ShowSettingsModules(w, r)
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/settings/modules", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, "org-1", secret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("member modules: expected 403, got %d", rec.Code)
	}
}

