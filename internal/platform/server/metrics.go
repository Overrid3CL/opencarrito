package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

// MetricsHandler protege el endpoint /metrics con un token Bearer.
// Si token está vacío (solo permitido fuera de producción, ver
// Config.Validate) el endpoint queda abierto.
func MetricsHandler(token string, next http.Handler) http.Handler {
	token = strings.TrimSpace(token)
	if token == "" {
		return next
	}
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "Bearer "
		h := r.Header.Get("Authorization")
		if len(h) < len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
			unauthorizedMetrics(w)
			return
		}
		got := sha256.Sum256([]byte(strings.TrimSpace(h[len(prefix):])))
		if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			unauthorizedMetrics(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func unauthorizedMetrics(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="metrics"`)
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}
