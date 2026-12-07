package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

type roleResolver struct{}

func (roleResolver) Resolve(_ context.Context, userID string) (authctx.User, error) {
	role := authctx.RoleUser
	if userID == "admin-1" {
		role = authctx.RoleAdmin
	}
	return authctx.User{ID: userID, Email: "a@test.com", Role: role}, nil
}

func TestRequireRole_AllowsAdmin(t *testing.T) {
	sess := session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test-secret", TTL: time.Hour}}, session.NewMemoryBackend())
	handler := RequireAuth(sess, roleResolver{})(RequireRole(authctx.RoleAdmin)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	rec := httptest.NewRecorder()
	sess.Set(rec, req, "admin-1")
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d", rec.Code)
	}
}

func TestRequireRole_ForbidsUser(t *testing.T) {
	sess := session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test-secret", TTL: time.Hour}}, session.NewMemoryBackend())
	handler := RequireAuth(sess, roleResolver{})(RequireRole(authctx.RoleAdmin)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	rec := httptest.NewRecorder()
	sess.Set(rec, req, "user-1")
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status: got %d", rec.Code)
	}
}

func TestRequireFreshSession_RejectsStale(t *testing.T) {
	backend := session.NewMemoryBackend()
	sess := session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test-secret", TTL: time.Hour}}, backend)
	handler := RequireAuth(sess, nil)(RequireFreshSession(sess, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	req := httptest.NewRequest(http.MethodPost, "/account/password", nil)
	rec := httptest.NewRecorder()
	sess.Set(rec, req, "user-1")
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	// Age the session by touching backend directly — use memory backend internal state
	// Instead, set freshAge very small and sleep
	handler2 := RequireAuth(sess, nil)(RequireFreshSession(sess, time.Nanosecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	time.Sleep(2 * time.Millisecond)
	rec = httptest.NewRecorder()
	handler2.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound && rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected redirect or 401, got %d", rec.Code)
	}
	_ = handler
}
