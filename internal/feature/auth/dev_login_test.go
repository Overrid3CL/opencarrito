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
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/go-chi/chi/v5"
)

// jar mimics a browser cookie jar: last Set-Cookie wins, MaxAge<0 deletes.
type cookieJar map[string]*http.Cookie

func (j cookieJar) absorb(rec *httptest.ResponseRecorder) {
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(j, c.Name)
			continue
		}
		j[c.Name] = c
	}
}

func (j cookieJar) apply(req *http.Request) {
	for _, c := range j {
		req.AddCookie(c)
	}
}

func (j cookieJar) hasSession() bool {
	c, ok := j[session.CookieName()]
	return ok && c != nil && c.Value != ""
}

func newDevLoginFixture(t *testing.T) (*Handler, *mockRepo, *session.Store, *chi.Mux) {
	t.Helper()
	_ = inertia.Init(config.Config{})

	repo := newMockRepo()
	cfg := testConfig()
	cfg.AuthDriver = config.AuthDriverDev
	svc := NewService(repo, nil, noopAuditLogger{}, nil, cfg)
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, nil)

	r := chi.NewRouter()
	r.Use(httpx.FormMiddleware)
	r.Post("/login", h.Login)
	r.Get("/register", h.ShowRegister)
	r.Post("/register", h.Register)
	r.Post("/logout", h.Logout)
	r.With(appmw.RequireAuth(sess, nil)).Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return h, repo, sess, r
}

func postLogin(r http.Handler, email string, jar cookieJar) *httptest.ResponseRecorder {
	form := url.Values{"email": {email}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	jar.apply(req)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	jar.absorb(rec)
	return rec
}

func TestDevLogin_InicioDeSesionLocalConCorreo(t *testing.T) {
	_, repo, _, r := newDevLoginFixture(t)

	t.Run("Usuario nuevo", func(t *testing.T) {
		jar := cookieJar{}
		rec := postLogin(r, "nueva@test.com", jar)

		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d, want redirect", rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/" {
			t.Fatalf("Location = %q, want /", loc)
		}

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
		if !jar.hasSession() {
			t.Fatal("debería haber cookie de sesión tras login")
		}
	})

	t.Run("Usuario existente", func(t *testing.T) {
		jar := cookieJar{}
		rec1 := postLogin(r, "existente@test.com", jar)
		if rec1.Code != http.StatusFound {
			t.Fatalf("primera llamada: status = %d, want redirect", rec1.Code)
		}
		u1, err := repo.FindByEmail(context.Background(), "existente@test.com")
		if err != nil {
			t.Fatalf("FindByEmail: %v", err)
		}

		jar2 := cookieJar{}
		rec2 := postLogin(r, "existente@test.com", jar2)
		if rec2.Code != http.StatusFound {
			t.Fatalf("segunda llamada: status = %d, want redirect", rec2.Code)
		}
		u2, err := repo.FindByEmail(context.Background(), "existente@test.com")
		if err != nil {
			t.Fatalf("FindByEmail segunda: %v", err)
		}
		if u2.ID != u1.ID {
			t.Fatalf("debería reutilizar el mismo usuario: %q vs %q", u1.ID, u2.ID)
		}
		if !jar2.hasSession() {
			t.Fatal("debería abrir sesión para el usuario existente")
		}
	})

	t.Run("Correo inválido", func(t *testing.T) {
		jar := cookieJar{}
		rec := postLogin(r, "no-es-correo", jar)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want 422", rec.Code)
		}
		if jar.hasSession() {
			t.Fatal("no debería abrir sesión con correo inválido")
		}
		_, err := repo.FindByEmail(context.Background(), "no-es-correo")
		if err == nil {
			t.Fatal("no debería haber creado un usuario con correo inválido")
		}
	})

	t.Run("El correo se normaliza", func(t *testing.T) {
		jar := cookieJar{}
		rec := postLogin(r, " Ana@Example.COM ", jar)

		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d, want redirect", rec.Code)
		}
		normalized, err := repo.FindByEmail(context.Background(), "ana@example.com")
		if err != nil {
			t.Fatalf("FindByEmail normalizado: %v", err)
		}
		if normalized.Email != "ana@example.com" {
			t.Fatalf("email normalizado = %q, want ana@example.com", normalized.Email)
		}
		if !jar.hasSession() {
			t.Fatal("debería abrir sesión para el correo normalizado")
		}
	})
}

func TestDevLogin_RegistroYCierreDeSesionConElDriverDev(t *testing.T) {
	_, _, _, r := newDevLoginFixture(t)

	t.Run("Registro", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/register", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("ShowRegister status = %d, want redirect", rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/login" {
			t.Fatalf("ShowRegister Location = %q, want /login", loc)
		}

		req2 := httptest.NewRequest(http.MethodPost, "/register", nil)
		rec2 := httptest.NewRecorder()
		r.ServeHTTP(rec2, req2)

		if rec2.Code != http.StatusFound {
			t.Fatalf("Register status = %d, want redirect", rec2.Code)
		}
		if loc := rec2.Header().Get("Location"); loc != "/login" {
			t.Fatalf("Register Location = %q, want /login", loc)
		}
	})

	t.Run("Cerrar sesión", func(t *testing.T) {
		jar := cookieJar{}
		loginRec := postLogin(r, "logout@test.com", jar)
		if loginRec.Code != http.StatusFound || !jar.hasSession() {
			t.Fatalf("login previo falló: status=%d session=%v", loginRec.Code, jar.hasSession())
		}

		logoutReq := httptest.NewRequest(http.MethodPost, "/logout", nil)
		jar.apply(logoutReq)
		logoutRec := httptest.NewRecorder()
		r.ServeHTTP(logoutRec, logoutReq)
		jar.absorb(logoutRec)

		if logoutRec.Code != http.StatusFound {
			t.Fatalf("Logout status = %d, want redirect", logoutRec.Code)
		}
		if loc := logoutRec.Header().Get("Location"); loc != "/login" {
			t.Fatalf("Logout Location = %q, want /login", loc)
		}
		if jar.hasSession() {
			t.Fatal("la cookie de sesión debería haberse eliminado")
		}

		homeReq := httptest.NewRequest(http.MethodGet, "/", nil)
		jar.apply(homeReq)
		homeRec := httptest.NewRecorder()
		r.ServeHTTP(homeRec, homeReq)

		if homeRec.Code != http.StatusFound {
			t.Fatalf("GET / tras logout: status = %d, want redirect", homeRec.Code)
		}
		loc := homeRec.Header().Get("Location")
		if !strings.HasPrefix(loc, "/login") {
			t.Fatalf("GET / tras logout Location = %q, want /login", loc)
		}
	})
}

func TestDevLogin_ElDriverWorkosNoOfreceInicioDeSesionLocal(t *testing.T) {
	_ = inertia.Init(config.Config{})

	repo := newMockRepo()
	cfg := testConfig()
	cfg.AuthDriver = config.AuthDriverWorkOS
	svc := NewService(repo, nil, noopAuditLogger{}, nil, cfg)
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	h := NewHandler(svc, sess, cfg, nil, UserDataExport{}, &WorkOSAuthenticator{})

	r := chi.NewRouter()
	r.Use(httpx.FormMiddleware)
	r.Post("/login", h.Login)

	t.Run("Formulario contra el driver workos", func(t *testing.T) {
		jar := cookieJar{}
		rec := postLogin(r, "ana@example.com", jar)

		_, err := repo.FindByEmail(context.Background(), "ana@example.com")
		if err == nil {
			t.Fatal("con driver workos no debería crear usuarios locales")
		}
		if jar.hasSession() {
			t.Fatal("con driver workos no debería abrir sesión local")
		}
		if rec.Code == http.StatusFound && rec.Header().Get("Location") == "/" {
			t.Fatal("con driver workos no debería redirigir a / como login local")
		}
	})
}
