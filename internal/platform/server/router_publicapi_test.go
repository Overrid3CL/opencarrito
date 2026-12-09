package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/server"
	"github.com/Overrid3CL/opencarrito/internal/platform/testutil"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

// TestRouter_APIPublicaNoExigeCSRF protege la regla 9 de AGENTS.md: una petición
// JSON a /api/public/v1 no pasa por el middleware de CSRF. Todavía no hay handler
// de pedidos, así que la respuesta es 404 not_found y no 403.
func TestRouter_APIPublicaNoExigeCSRF(t *testing.T) {
	if err := inertia.Init(config.Config{}); err != nil {
		t.Fatal(err)
	}
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		AppEnv:          "development",
		RateLimitPerMin: 1000,
		Session: config.SessionConfig{
			CSRFSecret: testutil.TestCSRFSecret(),
			Secret:     "test-session-secret-key-32bytes!!",
			TTL:        time.Hour,
		},
		Auth: config.AuthConfig{AppBaseURL: "http://localhost:8080"},
		WorkOS: config.WorkOSConfig{
			APIKey: "sk_test", ClientID: "client_test", RedirectURI: "http://localhost:8080/auth/callback",
		},
		PublicAPIRateLimitPerMin: 1000,
	}
	authFeature, err := auth.New(db, auth.Options{Config: cfg, Mailer: mail.NewNoopMailer()})
	if err != nil {
		t.Fatal(err)
	}
	storeFeature, err := store.New(db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	api := publicapi.New(storeFeature.Service, cfg)
	router := server.New(cfg, db, server.Features{
		Auth:      authFeature,
		Store:     storeFeature,
		PublicAPI: api,
	})

	req := testutil.NewRequest(http.MethodPost, "/api/public/v1/orders", strings.NewReader(`{"items":[]}`))
	req.Header.Set("Content-Type", "application/json")
	rec := testutil.Perform(router, req)
	if rec.Code == http.StatusForbidden {
		t.Fatalf("CSRF respondió 403: %s", rec.Body.String())
	}
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"not_found"`) {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}
