package security

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

func bindingTestHandler(t *testing.T) (http.Handler, *bool) {
	t.Helper()
	cfg := config.Config{AppEnv: "development", Session: config.SessionConfig{CSRFSecret: "test-secret"}}
	called := false
	h := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	return h, &called
}

// mintFor pide un token CSRF con la cookie de sesión indicada ("" = anónimo).
func mintFor(t *testing.T, h http.Handler, sessionValue string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	if sessionValue != "" {
		req.AddCookie(&http.Cookie{Name: session.CookieName(), Value: sessionValue})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	for _, c := range rec.Result().Cookies() {
		if c.Name == csrfCookieName {
			return c.Value
		}
	}
	t.Fatalf("no se emitió cookie %s", csrfCookieName)
	return ""
}

func postWith(t *testing.T, h http.Handler, token, sessionValue string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set(csrfHeader, token)
	req.AddCookie(&http.Cookie{Name: csrfCookieName, Value: token})
	if sessionValue != "" {
		req.AddCookie(&http.Cookie{Name: session.CookieName(), Value: sessionValue})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

// El caso que motivó el binding: un atacante que puede plantar cookies en el
// dominio (subdominio tomado, MITM en http) acuñaba un par cookie+campo en SU
// sesión y lo usaba contra la sesión de la víctima, porque el HMAC solo
// dependía de un secreto global.
func TestCSRF_TokenDeOtraSesionNoSirve(t *testing.T) {
	h, called := bindingTestHandler(t)
	tokenAtacante := mintFor(t, h, "sesion-del-atacante")
	*called = false // el GET que acuña sí pasa al handler; solo importa el POST

	if got := postWith(t, h, tokenAtacante, "sesion-de-la-victima"); got != http.StatusForbidden {
		t.Fatalf("un token de otra sesión debe rechazarse: got %d", got)
	}
	if *called {
		t.Fatal("el handler no debió ejecutarse")
	}
}

func TestCSRF_TokenDeLaMismaSesionSirve(t *testing.T) {
	h, called := bindingTestHandler(t)
	token := mintFor(t, h, "sesion-de-la-victima")
	*called = false

	if got := postWith(t, h, token, "sesion-de-la-victima"); got != http.StatusOK {
		t.Fatalf("el token propio debe aceptarse: got %d", got)
	}
	if !*called {
		t.Fatal("el handler debió ejecutarse")
	}
}

// Login y portal público no tienen sesión todavía: ahí el token sigue siendo
// el double-submit firmado de siempre.
func TestCSRF_AnonimoSigueFuncionando(t *testing.T) {
	h, called := bindingTestHandler(t)
	token := mintFor(t, h, "")
	*called = false

	if got := postWith(t, h, token, ""); got != http.StatusOK {
		t.Fatalf("el flujo anónimo debe aceptarse: got %d", got)
	}
	if !*called {
		t.Fatal("el handler debió ejecutarse")
	}
}

// Tras iniciar sesión la cookie de sesión cambia, así que el token anónimo
// deja de valer. El redirect posterior al login hace un GET que vuelve a
// acuñarlo, así que el usuario nunca ve el 403; esto fija ese contrato.
func TestCSRF_TokenAnonimoNoSobreviveAlLogin(t *testing.T) {
	h, _ := bindingTestHandler(t)
	anonimo := mintFor(t, h, "")

	if got := postWith(t, h, anonimo, "sesion-nueva"); got != http.StatusForbidden {
		t.Fatalf("el token anónimo no debe valer ya con sesión: got %d", got)
	}

	reacunado := mintFor(t, h, "sesion-nueva")
	if reacunado == anonimo {
		t.Fatal("el GET posterior al login debe acuñar un token nuevo")
	}
	if got := postWith(t, h, reacunado, "sesion-nueva"); got != http.StatusOK {
		t.Fatalf("el token reacuñado debe servir: got %d", got)
	}
}

// El refresco de sesión (SESSION_UPDATE_AGE) vuelve a firmar el MISMO token
// con el mismo id, así que el valor de la cookie no cambia y el binding
// aguanta. Si alguna vez el refresco rota el valor, este test avisa.
func TestCSRF_BindingEstableParaLaMismaCookie(t *testing.T) {
	a := sessionBindingFor("valor-de-sesion")
	b := sessionBindingFor("valor-de-sesion")
	if a != b || a == "" {
		t.Fatalf("el binding debe ser estable y no vacío: %q vs %q", a, b)
	}
	if sessionBindingFor("otro-valor") == a {
		t.Fatal("sesiones distintas deben dar bindings distintos")
	}
}

func sessionBindingFor(value string) string {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: session.CookieName(), Value: value})
	return sessionBinding(req)
}

// /api/ sigue fuera del CSRF aunque haya cookie de sesión: se autentica solo
// con Bearer y no usa cookies.
func TestCSRF_APISigueExentaConCookieDeSesion(t *testing.T) {
	h, called := bindingTestHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/things", strings.NewReader(""))
	req.AddCookie(&http.Cookie{Name: session.CookieName(), Value: "sesion"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !*called {
		t.Fatalf("API debe quedar exenta: got %d", rec.Code)
	}
}
