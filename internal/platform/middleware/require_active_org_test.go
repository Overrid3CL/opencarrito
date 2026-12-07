package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

func requestWithUser() *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/clients", nil)
	return req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: "u1"}))
}

func TestRequireActiveOrg_PassesWithOrg(t *testing.T) {
	called := false
	h := RequireActiveOrg(true, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	req := requestWithUser()
	req = req.WithContext(orgctx.WithOrgMember(req.Context(), orgctx.OrgMember{OrgID: "o1", UserID: "u1"}))
	h.ServeHTTP(httptest.NewRecorder(), req)
	if !called {
		t.Fatal("handler must run when an active org is present")
	}
}

func TestRequireActiveOrg_MultitenantRedirectsToOnboarding(t *testing.T) {
	called := false
	h := RequireActiveOrg(true, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, requestWithUser())
	if called {
		t.Fatal("handler must not run without an active org")
	}
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != onboardingPath {
		t.Fatalf("expected 303 to %s, got %d %q", onboardingPath, rec.Code, rec.Header().Get("Location"))
	}
}

func TestRequireActiveOrg_EmptyOrgIDIsNotActive(t *testing.T) {
	called := false
	h := RequireActiveOrg(true, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	req := requestWithUser()
	req = req.WithContext(orgctx.WithOrgMember(req.Context(), orgctx.OrgMember{UserID: "u1"}))
	h.ServeHTTP(httptest.NewRecorder(), req)
	if called {
		t.Fatal("an OrgMember with empty OrgID must not count as an active org")
	}
}

func TestRequireActiveOrg_SingleTenantRecovers(t *testing.T) {
	var got orgctx.OrgMember
	recoverFn := func(w http.ResponseWriter, r *http.Request, userID string) (orgctx.OrgMember, bool) {
		return orgctx.OrgMember{OrgID: "default-org", UserID: userID}, true
	}
	h := RequireActiveOrg(false, recoverFn)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = orgctx.OrgMemberFromContext(r.Context())
	}))
	h.ServeHTTP(httptest.NewRecorder(), requestWithUser())
	if got.OrgID != "default-org" {
		t.Fatalf("expected recovered default org in context, got %+v", got)
	}
}

func TestRequireActiveOrg_SingleTenantForbidsWhenRecoveryFails(t *testing.T) {
	called := false
	recoverFn := func(w http.ResponseWriter, r *http.Request, userID string) (orgctx.OrgMember, bool) {
		return orgctx.OrgMember{}, false
	}
	h := RequireActiveOrg(false, recoverFn)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, requestWithUser())
	if called || rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without calling handler, got called=%v code=%d", called, rec.Code)
	}
}
