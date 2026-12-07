package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/go-chi/chi/v5"
)

func TestDevLogin_LocalSignInWithEmail(t *testing.T) {
	repo := newMockRepo()
	cfg := testConfig()
	cfg.AuthDriver = config.AuthDriverDev
	svc := NewService(repo, nil, noopAuditLogger{}, nil, cfg)
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, nil)

	r := chi.NewRouter()
	r.Use(httpx.FormMiddleware)
	r.Post("/login", h.Login)

	// Usuario nuevo: se crea y abre sesión
	form := url.Values{"email": {"nueva@test.com"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want redirect", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Fatalf("Location = %q, want /", loc)
	}

	// Verificar que el usuario fue creado
	u, err := repo.FindByEmail(context.Background(), "nueva@test.com")
	if err != nil {
		t.Fatalf("FindByEmail: %v", err)
	}
	if u.Email != "nueva@test.com" {
		t.Fatalf("email = %q, want nueva@test.com", u.Email)
	}
	if u.EmailVerifiedAt == nil {
		t.Fatal("EmailVerifiedAt debería estar marcado")
	}
	if u.WorkOSUserID != "" {
		t.Fatal("WorkOSUserID debería estar vacío")
	}

	// Usuario existente: no se duplica
	req2 := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusFound {
		t.Fatalf("segunda llamada: status = %d, want redirect", rec2.Code)
	}

	count, _ := repo.Count(context.Background())
	if count != 1 {
		t.Fatalf("debería haber un solo usuario, hay %d", count)
	}

	// Correo inválido - no crea el usuario
	formInvalid := url.Values{"email": {"no-es-correo"}}
	req3 := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(formInvalid.Encode()))
	req3.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec3 := httptest.NewRecorder()
	r.ServeHTTP(rec3, req3)

	// Sin inertia engine configurado retorna 500, pero lo importante es que no crea el usuario
	if rec3.Code == http.StatusFound {
		t.Fatal("correo inválido no debería redirigir")
	}
	_, err = repo.FindByEmail(context.Background(), "no-es-correo")
	if err == nil {
		t.Fatal("no debería haber creado un usuario con correo inválido")
	}

	// El correo se normaliza (espacios y mayúsculas)
	formNormalized := url.Values{"email": {" Ana@Example.COM "}}
	req4 := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(formNormalized.Encode()))
	req4.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec4 := httptest.NewRecorder()
	r.ServeHTTP(rec4, req4)

	if rec4.Code != http.StatusFound {
		t.Fatalf("correo normalizado: status = %d, want redirect", rec4.Code)
	}

	normalized, err := repo.FindByEmail(context.Background(), "ana@example.com")
	if err != nil {
		t.Fatalf("FindByEmail normalizado: %v", err)
	}
	if normalized.Email != "ana@example.com" {
		t.Fatalf("email normalizado = %q, want ana@example.com", normalized.Email)
	}
}

func TestDevLogin_RegisterAndLogout(t *testing.T) {
	repo := newMockRepo()
	cfg := testConfig()
	cfg.AuthDriver = config.AuthDriverDev
	svc := NewService(repo, nil, noopAuditLogger{}, nil, cfg)
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, nil)

	// GET /register redirige a /login
	req := httptest.NewRequest(http.MethodGet, "/register", nil)
	rec := httptest.NewRecorder()
	h.ShowRegister(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("ShowRegister status = %d, want redirect", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/login" {
		t.Fatalf("ShowRegister Location = %q, want /login", loc)
	}

	// POST /register también redirige a /login
	req2 := httptest.NewRequest(http.MethodPost, "/register", nil)
	rec2 := httptest.NewRecorder()
	h.Register(rec2, req2)

	if rec2.Code != http.StatusFound {
		t.Fatalf("Register status = %d, want redirect", rec2.Code)
	}
	if loc := rec2.Header().Get("Location"); loc != "/login" {
		t.Fatalf("Register Location = %q, want /login", loc)
	}

	// POST /logout limpia la sesión y redirige a /login
	req3 := httptest.NewRequest(http.MethodPost, "/logout", nil)
	rec3 := httptest.NewRecorder()
	h.Logout(rec3, req3)

	if rec3.Code != http.StatusFound {
		t.Fatalf("Logout status = %d, want redirect", rec3.Code)
	}
	if loc := rec3.Header().Get("Location"); loc != "/login" {
		t.Fatalf("Logout Location = %q, want /login", loc)
	}
}

func TestDevLogin_WorkOSDriverDoesNotOfferLocalLogin(t *testing.T) {
	repo := newMockRepo()
	cfg := testConfig()
	cfg.AuthDriver = config.AuthDriverWorkOS
	svc := NewService(repo, nil, noopAuditLogger{}, nil, cfg)
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, &WorkOSAuthenticator{})

	r := chi.NewRouter()
	r.Use(httpx.FormMiddleware)
	r.Post("/login", h.Login)

	// Con driver workos, POST /login no abre sesión local
	form := url.Values{"email": {"test@example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	// No debería crear el usuario
	_, err := repo.FindByEmail(context.Background(), "test@example.com")
	if err == nil {
		t.Fatal("con driver workos no debería crear usuarios locales")
	}
}
