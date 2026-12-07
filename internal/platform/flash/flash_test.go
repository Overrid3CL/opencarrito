package flash

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func TestTrigger_SetsHXTriggerHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	Trigger(rec, Success, "Guardado")

	got := rec.Header().Get("HX-Trigger")
	if !strings.Contains(got, `"showFlash"`) {
		t.Fatalf("HX-Trigger: got %q", got)
	}
	if !strings.Contains(got, "Guardado") {
		t.Fatalf("expected message in trigger: %q", got)
	}
	if !strings.Contains(got, `"success"`) {
		t.Fatalf("expected success kind in trigger: %q", got)
	}
}

func TestSetCookieAndMiddleware(t *testing.T) {
	cfg := config.Config{AppEnv: "development"}
	var got Message
	var ok bool

	setRec := httptest.NewRecorder()
	SetCookie(setRec, cfg, Success, "Tarea creada")
	setCookies := setRec.Result().Cookies()
	if len(setCookies) == 0 {
		t.Fatal("expected flash cookie to be set")
	}

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	for _, c := range setCookies {
		req.AddCookie(c)
	}

	h := Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = FromContext(r.Context())
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !ok {
		t.Fatal("expected flash in context")
	}
	if got.Message != "Tarea creada" || got.Kind != Success {
		t.Fatalf("flash: got %+v", got)
	}

	clearFound := false
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName && c.MaxAge < 0 {
			clearFound = true
		}
	}
	if !clearFound {
		t.Fatal("expected flash cookie to be cleared")
	}
}
