package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/server"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

func TestProduccion(t *testing.T) {
	cfg := config.Config{
		AppEnv:  "production",
		Auth:    config.AuthConfig{AppBaseURL: "http://localhost:8080"},
		Session: config.SessionConfig{Secret: "0123456789abcdef0123456789abcdef"},
	}
	reg := payment.NewRegistry()
	sim := installDevGateway(reg, cfg)
	if sim != nil {
		t.Fatal("producción registró la pasarela simulada")
	}
	if _, ok := reg.Get("fake"); ok {
		t.Fatal("fake está registrado")
	}
	r := server.New(cfg, nil, server.Features{
		Auth:    &auth.Feature{Store: session.NewStore(cfg, nil)},
		Payment: &payment.Feature{Fake: sim},
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/dev/fake-gateway/x", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "Pago de prueba") {
		t.Fatal("la página de la pasarela simulada está montada")
	}
}
