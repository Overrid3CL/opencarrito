package server_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/server"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/Overrid3CL/opencarrito/internal/platform/testutil"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	h, _, _ := newTestRouterWith(t, nil)
	return h
}

func newTestRouterWith(t *testing.T, mutate func(*config.Config)) (http.Handler, *auth.Feature, *sql.DB) {
	t.Helper()
	if err := inertia.Init(config.Config{}); err != nil {
		t.Fatal(err)
	}
	db := testdb.Open(t)
	cfg := config.Config{
		AppEnv:          "development",
		RateLimitPerMin: 1000,
		Session: config.SessionConfig{
			CSRFSecret: testutil.TestCSRFSecret(),
			Secret:     "test-session-secret-key-32bytes!!",
			TTL:        time.Hour,
		},
		Auth: config.AuthConfig{
			SeedUserEmail: "demo@opencarrito.local",
		},
		WorkOS: config.WorkOSConfig{
			APIKey:      "sk_test",
			ClientID:    "client_test",
			RedirectURI: "http://localhost:8080/auth/callback",
		},
	}
	if mutate != nil {
		mutate(&cfg)
	}
	authFeature, err := auth.New(db, auth.Options{Config: cfg, Mailer: mail.NewNoopMailer()})
	if err != nil {
		t.Fatal(err)
	}
	return server.New(cfg, db, server.Features{
		Auth: authFeature,
	}), authFeature, db
}

func loginSessionCookie(t *testing.T, feature *auth.Feature, db *sql.DB) *http.Cookie {
	t.Helper()
	_, userID := testdb.SeedOrg(t, db)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	feature.Store.Login(rec, req, userID)
	for _, c := range rec.Result().Cookies() {
		if c.Name == session.CookieName() {
			return c
		}
	}
	t.Fatal("no session cookie")
	return nil
}

func TestRouter_Smoke(t *testing.T) {
	router := newTestRouter(t)

	tests := []struct {
		path       string
		wantStatus int
	}{
		{"/health", http.StatusOK},
		{"/ready", http.StatusOK},
		{"/login", http.StatusFound},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			req := testutil.NewRequest(http.MethodGet, tc.path, nil)
			rec := testutil.Perform(router, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status: got %d body %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestRouter_Home_NotMounted_ReturnsNotFound(t *testing.T) {
	router, feature, db := newTestRouterWith(t, nil)
	sessionCookie := loginSessionCookie(t, feature, db)

	req := testutil.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(sessionCookie)
	rec := testutil.Perform(router, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status: got %d want 404 when home feature is not wired", rec.Code)
	}
}

func TestRouter_Login_CSRFRequired(t *testing.T) {
	router := newTestRouter(t)
	req := testutil.NewRequest(http.MethodPost, "/login", strings.NewReader("email=demo@opencarrito.local&password=demo12345"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := testutil.Perform(router, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status: got %d", rec.Code)
	}
}

func TestRouter_MetricsRequiresToken(t *testing.T) {
	router, _, _ := newTestRouterWith(t, func(c *config.Config) {
		c.MetricsEnabled = true
		c.MetricsToken = "metrics-secret"
	})

	req := testutil.NewRequest(http.MethodGet, "/metrics", nil)
	if rec := testutil.Perform(router, req); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sin token: got %d, want 401", rec.Code)
	}

	req = testutil.NewRequest(http.MethodGet, "/metrics", nil)
	req.Header.Set("Authorization", "Bearer metrics-secret")
	if rec := testutil.Perform(router, req); rec.Code != http.StatusOK {
		t.Fatalf("con token: got %d, want 200", rec.Code)
	}
}
