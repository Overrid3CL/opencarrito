package server_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/legal"
	"github.com/Overrid3CL/opencarrito/internal/feature/search"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/server"
	"github.com/Overrid3CL/opencarrito/internal/platform/testutil"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func newRouterSearchLegal(t *testing.T) http.Handler {
	t.Helper()
	if err := inertia.Init(config.Config{}); err != nil {
		t.Fatal(err)
	}
	db := testdb.Open(t)
	cfg := config.Config{
		AppEnv:          "development",
		RateLimitPerMin: 1000,
		Auth:            config.AuthConfig{SeedUserEmail: "test@example.com"},
		Session: config.SessionConfig{
			Secret: "test-secret-32-bytes-at-least!",
			TTL:    time.Hour,
		},
	}
	authFeature, err := auth.New(db, auth.Options{Config: cfg, Mailer: mail.NewNoopMailer()})
	if err != nil {
		t.Fatal(err)
	}
	return server.New(cfg, db, server.Features{
		Auth:   authFeature,
		Search: search.New(),
		Legal:  legal.NewHandler(legal.Entity{LegalName: "Ejemplo SpA"}),
	})
}

// Los documentos legales se leen antes de crear la cuenta: sin sesión.
func TestRouter_Legal_PublicWithoutSession(t *testing.T) {
	router := newRouterSearchLegal(t)
	for _, path := range []string{"/terms", "/privacy"} {
		rec := testutil.Perform(router, testutil.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		testutil.AssertInertiaPage(t, rec.Body.String())
	}
}

// Sin la feature legal cableada las rutas no existen.
func TestRouter_Legal_NotMountedWhenNil(t *testing.T) {
	router := newTestRouter(t)
	rec := testutil.Perform(router, testutil.NewRequest(http.MethodGet, "/terms", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}

// La búsqueda global exige sesión: anónimo nunca recibe resultados.
func TestRouter_Search_RequiresAuth(t *testing.T) {
	router := newRouterSearchLegal(t)
	rec := testutil.Perform(router, testutil.NewRequest(http.MethodGet, "/search?q=hola", nil))
	if rec.Code == http.StatusOK || rec.Code == http.StatusNotFound {
		t.Fatalf("anónimo en /search: status %d (se esperaba redirect o 401)", rec.Code)
	}
}
