package middleware_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/middleware"
)

func TestElTokenNoLlegaALosLogs(t *testing.T) {
	token := "abcdefghijklmnopqrstuvwxyz0123456789ABCDE"
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	h := middleware.Logger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/public/v1/orders/"+token, nil)
	h.ServeHTTP(httptest.NewRecorder(), req)

	log := buf.String()
	if !strings.Contains(log, "/api/public/v1/orders/[token]") {
		t.Fatalf("log sin la ruta redactada: %s", log)
	}
	if strings.Contains(log, token) {
		t.Fatalf("el log contiene el token: %s", log)
	}
}
