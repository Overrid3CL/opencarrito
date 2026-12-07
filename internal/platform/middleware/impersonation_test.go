package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

func impStore() *session.Store {
	return session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test-secret", TTL: time.Hour}}, session.NewMemoryBackend())
}

func cookiesFrom(rec *httptest.ResponseRecorder, req *http.Request) {
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge >= 0 {
			req.AddCookie(c)
		}
	}
}

func TestDenyImpersonation(t *testing.T) {
	sess := impStore()
	var sawImp bool
	h := RequireAuth(sess, roleResolver{})(DenyImpersonation(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawImp = authctx.IsImpersonating(r.Context())
		w.WriteHeader(http.StatusOK)
	})))

	// Normal session: allowed.
	req := httptest.NewRequest(http.MethodPost, "/account/password", nil)
	rec := httptest.NewRecorder()
	sess.Set(rec, req, "user-1")
	cookiesFrom(rec, req)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != http.StatusOK || sawImp {
		t.Fatalf("normal session should pass: code=%d imp=%v", out.Code, sawImp)
	}

	// Support session of an admin acting as user-1: blocked with 403.
	adminReq := httptest.NewRequest(http.MethodPost, "/", nil)
	rec = httptest.NewRecorder()
	sess.Set(rec, adminReq, "admin-1")
	cookiesFrom(rec, adminReq)
	adminRec, _ := sess.Get(adminReq)

	rec2 := httptest.NewRecorder()
	if _, err := sess.StartImpersonation(rec2, adminReq, adminRec, "user-1", time.Hour); err != nil {
		t.Fatal(err)
	}
	supportReq := httptest.NewRequest(http.MethodPost, "/account/password", nil)
	for _, c := range rec2.Result().Cookies() {
		if c.Name == session.CookieName() {
			supportReq.AddCookie(c)
		}
	}
	sawImp = false
	out = httptest.NewRecorder()
	h.ServeHTTP(out, supportReq)
	if out.Code != http.StatusForbidden {
		t.Fatalf("support session must be blocked, got %d", out.Code)
	}
}

func TestRequireAuth_SetsImpersonationContext(t *testing.T) {
	sess := impStore()
	var got authctx.Impersonation
	var gotUser authctx.User
	var ok bool
	h := RequireAuth(sess, roleResolver{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = authctx.ImpersonationFromContext(r.Context())
		gotUser, _ = authctx.UserFromContext(r.Context())
	}))

	adminReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	sess.Set(rec, adminReq, "admin-1")
	cookiesFrom(rec, adminReq)
	adminRec, _ := sess.Get(adminReq)
	rec2 := httptest.NewRecorder()
	_, _ = sess.StartImpersonation(rec2, adminReq, adminRec, "user-1", time.Hour)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range rec2.Result().Cookies() {
		if c.Name == session.CookieName() {
			req.AddCookie(c)
		}
	}
	h.ServeHTTP(httptest.NewRecorder(), req)
	if !ok || got.ImpersonatorID != "admin-1" || gotUser.ID != "user-1" {
		t.Fatalf("impersonation ctx: ok=%v imp=%+v user=%+v", ok, got, gotUser)
	}
	if time.Until(got.ExpiresAt) <= 0 {
		t.Fatal("expiry should be in the future")
	}
}
