package security

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestSecurityHeaders_Production(t *testing.T) {
	cfg := config.Config{AppEnv: "production"}
	h := SecurityHeaders(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing X-Content-Type-Options")
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("expected CSP in production")
	}
}

func TestSecurityHeaders_Development(t *testing.T) {
	cfg := config.Config{AppEnv: "development"}
	h := SecurityHeaders(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Header().Get("Content-Security-Policy") != "" {
		t.Fatal("CSP should be relaxed in development")
	}
}

func serveHeaders(cfg config.Config) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	SecurityHeaders(cfg)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	return rec
}

func TestSecurityHeaders_CSPCierraBaseURIYFormAction(t *testing.T) {
	csp := serveHeaders(config.Config{AppEnv: "production"}).Header().Get("Content-Security-Policy")
	for _, d := range []string{"base-uri 'self'", "form-action 'self'", "object-src 'none'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, d) {
			t.Errorf("CSP sin %q: %s", d, csp)
		}
	}
}

func TestSecurityHeaders_HSTS(t *testing.T) {
	hsts := serveHeaders(config.Config{AppEnv: "production"}).Header().Get("Strict-Transport-Security")
	if !strings.Contains(hsts, "includeSubDomains") || strings.Contains(hsts, "preload") {
		t.Fatalf("HSTS inesperado en producción: %q", hsts)
	}
	// Desarrollo por http: no debe haber HSTS (envenenaría localhost).
	if got := serveHeaders(config.Config{AppEnv: "development"}).Header().Get("Strict-Transport-Security"); got != "" {
		t.Fatalf("no debe haber HSTS en desarrollo http: %q", got)
	}
	// Staging servido por https: sí.
	staging := config.Config{AppEnv: "staging", Auth: config.AuthConfig{AppBaseURL: "https://staging.example.com"}}
	if got := serveHeaders(staging).Header().Get("Strict-Transport-Security"); got == "" {
		t.Fatal("falta HSTS cuando la app se sirve por https")
	}
}
