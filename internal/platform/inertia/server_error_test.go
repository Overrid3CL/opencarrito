package inertia

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRenderServerErrorErr_LoguearSinFiltrarDetalle(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	req := httptest.NewRequest(http.MethodPost, "/clients", nil)
	rec := httptest.NewRecorder()
	rec.Header().Set("X-Request-ID", "req-123")

	RenderServerErrorErr(rec, req, errors.New("pq: conexion rota secreta"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status: got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "conexion rota secreta") {
		t.Fatal("el detalle del error no debe llegar al cliente")
	}
	logs := buf.String()
	for _, want := range []string{"http 500", "/clients", "req-123", "conexion rota secreta"} {
		if !strings.Contains(logs, want) {
			t.Errorf("el log no contiene %q: %s", want, logs)
		}
	}
}

func TestRenderServerError_SinErrorNoPanica(t *testing.T) {
	rec := httptest.NewRecorder()
	RenderServerError(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status: got %d", rec.Code)
	}
}
