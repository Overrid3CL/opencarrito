package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

type stubResolver struct {
	member orgctx.OrgMember
	err    error
}

func (s stubResolver) ResolveMember(ctx context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	if s.err != nil {
		return orgctx.OrgMember{}, s.err
	}
	return s.member, nil
}

func TestOptionalActiveOrg_EmptyCookie(t *testing.T) {
	secret := []byte("test-secret")
	var gotOrg bool
	h := OptionalActiveOrg(stubResolver{}, secret, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, gotOrg = orgctx.OrgMemberFromContext(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if gotOrg {
		t.Fatal("expected personal context without org member")
	}
}

func TestOptionalActiveOrg_ValidCookie(t *testing.T) {
	secret := []byte("test-secret")
	orgID := "org-abc"
	resolver := stubResolver{member: orgctx.OrgMember{OrgID: orgID, OrgName: "Acme", UserID: "u1"}}
	var member orgctx.OrgMember
	h := OptionalActiveOrg(resolver, secret, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		member, _ = orgctx.OrgMemberFromContext(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	orgcookie.Set(rec, orgID, secret, false)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	h.ServeHTTP(rec, req)
	if member.OrgID != orgID {
		t.Fatalf("expected org in context, got %+v", member)
	}
}

func TestOptionalActiveOrg_InvalidCookieClearsAndContinuesPersonal(t *testing.T) {
	secret := []byte("test-secret")
	var gotOrg bool
	h := OptionalActiveOrg(stubResolver{err: context.Canceled}, secret, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, gotOrg = orgctx.OrgMemberFromContext(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	req.AddCookie(&http.Cookie{Name: orgcookie.CookieName, Value: "bad.sig"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if gotOrg {
		t.Fatal("expected personal context after invalid cookie")
	}
	cleared := false
	for _, c := range rec.Result().Cookies() {
		if c.Name == orgcookie.CookieName && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("expected invalid org cookie to be cleared")
	}
}

type stubTenantLister struct {
	orgIDs []string
	err    error
}

func (s stubTenantLister) ListOrgIDsByUser(ctx context.Context, userID string) ([]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.orgIDs, nil
}

func TestRequireTenant_NoOrgsRedirectsToOnboarding(t *testing.T) {
	h := RequireTenant(stubTenantLister{}, stubResolver{}, []byte("secret"), false)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("should not reach handler")
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("status=%d want redirect", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if loc != onboardingPath {
		t.Fatalf("location=%q want %s", loc, onboardingPath)
	}
}

func TestRequireTenant_OnboardingPathAllowedWithoutOrgs(t *testing.T) {
	var reached bool
	h := RequireTenant(stubTenantLister{}, stubResolver{}, []byte("secret"), false)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reached = true
		}),
	)
	req := httptest.NewRequest(http.MethodGet, onboardingPath, nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !reached {
		t.Fatal("expected onboarding path to pass through")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestRequireTenant_InvitationAcceptAllowedWithoutOrgs(t *testing.T) {
	var reached bool
	h := RequireTenant(stubTenantLister{}, stubResolver{}, []byte("secret"), false)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reached = true
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/invitations/accept", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !reached {
		t.Fatal("expected invitation accept path to pass through")
	}
}

func TestRequireTenant_WithOrgsSetsCookieAndInjectsMember(t *testing.T) {
	secret := []byte("test-secret")
	orgID := "org-1"
	resolver := stubResolver{member: orgctx.OrgMember{OrgID: orgID, OrgName: "Acme", UserID: "u1"}}
	var member orgctx.OrgMember
	h := RequireTenant(stubTenantLister{orgIDs: []string{orgID}}, resolver, secret, false)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			member, _ = orgctx.OrgMemberFromContext(r.Context())
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	req = req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if member.OrgID != orgID {
		t.Fatalf("expected org in context, got %+v", member)
	}
	found := false
	for _, c := range rec.Result().Cookies() {
		if c.Name == orgcookie.CookieName && c.Value != "" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected active org cookie to be set")
	}
}
