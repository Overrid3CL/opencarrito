package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/testutil"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestHomeRedirectsToLoginWhenAnonymous(t *testing.T) {
	db := testdb.Open(t)
	cfg := config.Config{
		AppEnv: "development",
		Session: config.SessionConfig{
			CSRFSecret: testutil.TestCSRFSecret(),
			Secret:     "test-session-secret-key-32bytes!!",
		},
		Auth: config.AuthConfig{
			SeedUserEmail: "demo@opencarrito.local",
		},
	}
	authFeature, err := auth.New(db, auth.Options{Config: cfg, Mailer: mail.NewNoopMailer()})
	if err != nil {
		t.Fatal(err)
	}
	r := New(cfg, db, Features{Auth: authFeature})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status: got %d want 404 when home feature is not wired", rec.Code)
	}
}
