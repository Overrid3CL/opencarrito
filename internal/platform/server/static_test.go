package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticHandler_WidgetCacheControl(t *testing.T) {
	// El widget se entrega en dos archivos (ADR-0014): la entrada y el checkout.
	cases := []struct {
		name string
		file string
	}{
		{"Descarga del widget", "opencarrito.js"},
		{"Descarga del checkout", "opencarrito-checkout.js"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			widgetPath := filepath.Join(tmpDir, "widget")
			if err := os.MkdirAll(widgetPath, 0o755); err != nil {
				t.Fatal(err)
			}

			content := []byte("window.Opencarrito = { version: '0.0.0' }")
			if err := os.WriteFile(filepath.Join(widgetPath, tc.file), content, 0o600); err != nil {
				t.Fatal(err)
			}

			handler := staticHandler(tmpDir)

			req := httptest.NewRequest(http.MethodGet, "/widget/"+tc.file, nil)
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
}

// Pasa por el mismo montaje que el router (prefijo /static/ incluido).
func TestStaticMount_CacheControl(t *testing.T) {
	tmpDir := t.TempDir()
	files := map[string]string{
		"widget/opencarrito.js":          "public, max-age=300",
		"widget/opencarrito-checkout.js": "public, max-age=300",
		"build/assets/app-abc123.js":     "public, max-age=31536000, immutable",
		"img/logo.txt":                   "",
	}
	for name := range files {
		full := filepath.Join(tmpDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("console.log(1)"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Variante precomprimida solo para un archivo.
	if err := os.WriteFile(filepath.Join(tmpDir, "widget", "opencarrito.js.gz"), []byte("gz"), 0o600); err != nil {
		t.Fatal(err)
	}

	handler := staticMount(tmpDir)
	for name, want := range files {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/"+name, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", rec.Code)
			}
			if got := rec.Header().Get("Cache-Control"); got != want {
				t.Errorf("Cache-Control = %q, want %q", got, want)
			}
		})
	}

	t.Run("precomprimido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/static/widget/opencarrito.js", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "gzip" {
			t.Errorf("status=%d encoding=%q", rec.Code, rec.Header().Get("Content-Encoding"))
		}
		if rec.Header().Get("Cache-Control") != "public, max-age=300" {
			t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
		}
	})
}
