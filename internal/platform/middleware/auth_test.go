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

type authResolver struct{}

func (authResolver) Resolve(_ context.Context, userID string) (authctx.User, error) {
	return authctx.User{ID: userID, Email: "a@test.com"}, nil
}

func testStore(t *testing.T) *session.Store {
	t.Helper()
	return session.NewStore(config.Config{Session: config.SessionConfig{Secret: "test-secret", TTL: time.Hour}}, session.NewMemoryBackend())
}

func TestRequireAuth_RedirectsWithoutSession(t *testing.T) {
	sess := testStore(t)
	handler := RequireAuth(sess, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status: got %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); !stringsHasPrefix(loc, "/login") {
		t.Fatalf("location: got %q", loc)
	}
}

func TestRequireAuth_AllowsWithSession(t *testing.T) {
	sess := testStore(t)
	var gotUser bool
	handler := RequireAuth(sess, authResolver{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, gotUser = authctx.UserFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()
	sess.Set(rec, req, "user-1")
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d", rec.Code)
	}
	if !gotUser {
		t.Fatal("expected user in context")
	}
}

func stringsHasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
