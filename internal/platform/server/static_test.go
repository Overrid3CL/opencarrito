package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticHandler_WidgetCacheControl(t *testing.T) {
	t.Run("Descarga del widget", func(t *testing.T) {
		tmpDir := t.TempDir()
		widgetPath := filepath.Join(tmpDir, "widget")
		if err := os.MkdirAll(widgetPath, 0o755); err != nil {
			t.Fatal(err)
		}

		testFile := filepath.Join(widgetPath, "opencarrito.js")
		content := []byte("window.Opencarrito = { version: '0.0.0' }")
		if err := os.WriteFile(testFile, content, 0o600); err != nil {
			t.Fatal(err)
		}

		handler := staticHandler(tmpDir)

		req := httptest.NewRequest(http.MethodGet, "/widget/opencarrito.js", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		contentType := rec.Header().Get("Content-Type")
		if contentType != "text/javascript; charset=utf-8" {
			t.Errorf("expected Content-Type text/javascript, got %s", contentType)
		}

		cacheControl := rec.Header().Get("Cache-Control")
		expected := "public, max-age=300"
		if cacheControl != expected {
			t.Errorf("expected Cache-Control %q, got %q", expected, cacheControl)
		}
	})
}
