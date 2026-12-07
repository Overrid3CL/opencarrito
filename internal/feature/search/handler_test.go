package search

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
)

func withScope(r *http.Request, userID, orgID string) *http.Request {
	ctx := r.Context()
	if userID != "" {
		ctx = authctx.WithUser(ctx, authctx.User{ID: userID})
	}
	if orgID != "" {
		ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleMember})
	}
	return r.WithContext(ctx)
}

func router(t *testing.T, limiter ratelimit.Limiter, perMin int, srcs ...Source) http.Handler {
	t.Helper()
	svc := newSvc(t, srcs...)
	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(svc), limiter, perMin)
	return r
}

func do(h http.Handler, target, userID, orgID string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := withScope(httptest.NewRequest(http.MethodGet, target, nil), userID, orgID)
	h.ServeHTTP(rec, req)
	return rec
}

func TestHandler_DevuelveJSONSinCache(t *testing.T) {
	src := &fakeSource{key: "clients", label: "Clientes", hits: hits("c", 2)}
	rec := do(router(t, nil, 0, src), "/search?q=ana", "u1", "o1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("headers: %v", rec.Header())
	}
	var got Results
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Query != "ana" || len(got.Groups) != 1 || got.Groups[0].Key != "clients" || len(got.Groups[0].Hits) != 2 {
		t.Fatalf("%+v", got)
	}
}

func TestHandler_ConsultaCortaDevuelveVacioSinLlamarFuentes(t *testing.T) {
	src := &fakeSource{key: "a", label: "A", hits: hits("a", 1)}
	rec := do(router(t, nil, 0, src), "/search?q=a", "u1", "o1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(rec.Body.Bytes(), &raw)
	if string(raw["groups"]) != "[]" || string(raw["failed"]) != "[]" {
		t.Errorf("groups/failed deben ser []: %s", rec.Body.String())
	}
	if src.calls.Load() != 0 {
		t.Error("no debía llamar fuentes")
	}
}

func TestHandler_SinUsuarioOSinOrganizacion(t *testing.T) {
	src := &fakeSource{key: "a", label: "A", hits: hits("a", 1)}
	h := router(t, nil, 0, src)

	if rec := do(h, "/search?q=hola", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("sin usuario: %d", rec.Code)
	}
	if rec := do(h, "/search?q=hola", "u1", ""); rec.Code != http.StatusForbidden {
		t.Errorf("sin organización: %d", rec.Code)
	}
	if src.calls.Load() != 0 {
		t.Error("sin alcance no se consulta ninguna fuente")
	}
}

func TestRoutes_RateLimitPorUsuarioResponde429JSON(t *testing.T) {
	src := &fakeSource{key: "a", label: "A", hits: hits("a", 1)}
	h := router(t, ratelimit.NewMemory(), 2, src)

	for i := 0; i < 2; i++ {
		if rec := do(h, "/search?q=hola", "u1", "o1"); rec.Code != http.StatusOK {
			t.Fatalf("petición %d: %d", i, rec.Code)
		}
	}
	rec := do(h, "/search?q=hola", "u1", "o1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("tercera petición: %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("el 429 debe ser JSON: %v", rec.Header())
	}
	// Otro usuario tiene su propio presupuesto.
	if rec := do(h, "/search?q=hola", "u2", "o1"); rec.Code != http.StatusOK {
		t.Errorf("otro usuario: %d", rec.Code)
	}
}

func TestRegisterRoutes_HandlerNiloNoMontaNada(t *testing.T) {
	r := chi.NewRouter()
	RegisterRoutes(r, nil, nil, 0)
	if rec := do(r, "/search?q=hola", "u1", "o1"); rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestUserKey(t *testing.T) {
	req := withScope(httptest.NewRequest(http.MethodGet, "/", nil), "u9", "")
	if userKey(req) != "u9" {
		t.Error("clave por usuario")
	}
	if userKey(httptest.NewRequest(http.MethodGet, "/", nil).WithContext(context.Background())) != "" {
		t.Error("sin usuario la clave es vacía (cae a IP)")
	}
}
