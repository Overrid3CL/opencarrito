package publicapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestAutenticacionPorClavePublicable_SinCabecera(t *testing.T) {
	h := mount(t, nil, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{
		Config: func(http.ResponseWriter, *http.Request) {},
	})
	rec := do(h, http.MethodGet, Prefix+"/config", "", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
	if got := decodeError(t, rec); got.Error.Code != "missing_key" {
		t.Fatalf("code %q", got.Error.Code)
	}
}

func TestAutenticacionPorClavePublicable_ClaveDesconocidaMalFormadaORotada(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	ctx, sc := ready.ctx()
	old, err := ready.svc.RotateKey(ctx, sc, false)
	if err != nil {
		t.Fatal(err)
	}
	// old es la clave nueva; la anterior quedó revocada. Recuperamos la revocada
	// rotando otra vez y usando la que acaba de dejar de ser válida.
	revoked := ready.testKey
	if old == revoked {
		t.Fatal("rotar no cambió la clave")
	}
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	for _, key := range []string{"pk_test_noexiste", "sk_algo", revoked} {
		rec := do(h, http.MethodGet, Prefix+"/config", key, "", nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s: status %d body %s", key, rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec); got.Error.Code != "invalid_key" {
			t.Fatalf("%s: code %q", key, got.Error.Code)
		}
	}
}

func TestOrigenPermitido_OrigenPermitidoConWwwYPuerto(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	ctx, sc := ready.ctx()
	if _, err := ready.svc.AddDomain(ctx, sc, "polerasnunoa.cl"); err != nil {
		t.Fatal(err)
	}
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "https://www.polerasnunoa.cl:8443", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestOrigenPermitido_OrigenNoPermitido(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "https://otro-sitio.cl", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec); got.Error.Code != "origin_not_allowed" {
		t.Fatalf("code %q", got.Error.Code)
	}
}

func TestOrigenPermitido_LocalhostConClaveDePrueba(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "http://localhost:4321", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestOrigenPermitido_LocalhostConClaveReal(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.liveKey, "http://localhost:4321", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec); got.Error.Code != "origin_not_allowed" {
		t.Fatalf("code %q", got.Error.Code)
	}
}

func TestOrigenPermitido_SinCabeceraOrigin(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestCORS_Preflight(t *testing.T) {
	h := mount(t, nil, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	req := httptest.NewRequest(http.MethodOptions, Prefix+"/orders", nil)
	req.Header.Set("Origin", "https://polerasnunoa.cl")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://polerasnunoa.cl" {
		t.Fatalf("Allow-Origin %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "GET, POST, OPTIONS" {
		t.Fatalf("Allow-Methods %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type, X-Opencarrito-Key" {
		t.Fatalf("Allow-Headers %q", got)
	}
	if got := rec.Header().Get("Access-Control-Max-Age"); got != "600" {
		t.Fatalf("Max-Age %q", got)
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatal("no debe enviar Allow-Credentials")
	}
	if !strings.Contains(rec.Header().Get("Vary"), "Origin") {
		t.Fatalf("Vary %q", rec.Header().Get("Vary"))
	}
}

func TestCORS_ErrorLegibleDesdeElNavegador(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "https://otro-sitio.cl", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://otro-sitio.cl" {
		t.Fatalf("Allow-Origin %q", got)
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatal("no debe enviar Allow-Credentials")
	}
}

func TestLimiteDePeticionesPorIP_LimiteSuperado(t *testing.T) {
	h := mount(t, nil, config.Config{PublicAPIRateLimitPerMin: 2}, Routes{Config: func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}})
	for i := 1; i <= 2; i++ {
		rec := do(h, http.MethodGet, Prefix+"/config", "", "", nil)
		if rec.Code == http.StatusTooManyRequests {
			t.Fatalf("la petición %d no debería estar limitada", i)
		}
	}
	rec := do(h, http.MethodGet, Prefix+"/config", "", "", nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d, quiero 429", rec.Code)
	}
	body := decodeError(t, rec)
	if body.Error.Code != "rate_limited" {
		t.Fatalf("code %q", body.Error.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("falta Retry-After")
	}
}

func TestErroresConUnSoloFormato_RutaInexistente(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/no-existe", ready.testKey, "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type %q", ct)
	}
	if got := decodeError(t, rec); got.Error.Code != "not_found" || got.Error.Message == "" {
		t.Fatalf("error %+v", got.Error)
	}
}

func TestErroresConUnSoloFormato_MetodoNoPermitido(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodPost, Prefix+"/config", ready.testKey, "", strings.NewReader("{}"))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec); got.Error.Code != "method_not_allowed" {
		t.Fatalf("code %q body %s", got.Error.Code, rec.Body.String())
	}
}

func TestDominiosPermitidos_Eliminar(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	ctx, sc := ready.ctx()
	d, err := ready.svc.AddDomain(ctx, sc, "polerasnunoa.cl")
	if err != nil {
		t.Fatal(err)
	}
	if err := ready.svc.RemoveDomain(ctx, sc, d.ID); err != nil {
		t.Fatal(err)
	}
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 1000}, Routes{})
	rec := do(h, http.MethodGet, Prefix+"/config", ready.testKey, "https://polerasnunoa.cl", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec); got.Error.Code != "origin_not_allowed" {
		t.Fatalf("code %q", got.Error.Code)
	}
}

func TestCreateOrder_LimitePropioPorIP(t *testing.T) {
	ready := openReadyStore(t, "Poleras Ñuñoa")
	h := mount(t, ready.svc, config.Config{PublicAPIRateLimitPerMin: 100, PublicOrderRateLimitPerMin: 2}, Routes{
		CreateOrder: func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		},
	})
	for i := 1; i <= 2; i++ {
		rec := do(h, http.MethodPost, Prefix+"/orders", ready.testKey, "", nil)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("petición %d: status %d body %s", i, rec.Code, rec.Body.String())
		}
	}
	rec := do(h, http.MethodPost, Prefix+"/orders", ready.testKey, "", nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec); got.Error.Code != "rate_limited" {
		t.Fatalf("code %q", got.Error.Code)
	}
}
