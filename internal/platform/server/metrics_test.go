package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMetricsHandler(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	tests := []struct {
		name   string
		token  string
		header string
		want   int
	}{
		{"sin token configurado queda abierto", "", "", http.StatusOK},
		{"sin header", "s3cret", "", http.StatusUnauthorized},
		{"token incorrecto", "s3cret", "Bearer nope", http.StatusUnauthorized},
		{"esquema incorrecto", "s3cret", "Basic s3cret", http.StatusUnauthorized},
		{"token correcto", "s3cret", "Bearer s3cret", http.StatusOK},
		{"esquema en minusculas", "s3cret", "bearer s3cret", http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			MetricsHandler(tc.token, ok).ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want %d", rec.Code, tc.want)
			}
		})
	}
}
