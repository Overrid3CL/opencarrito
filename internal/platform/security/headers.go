package security

import (
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

func SecurityHeaders(cfg config.Config) func(http.Handler) http.Handler {
	csp := productionCSP()
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
			if cfg.IsProduction() {
				w.Header().Set("Content-Security-Policy", csp)
			}
			if cfg.CookiesSecure() {
				// HSTS: sin esto la primera visita a http:// viaja en claro y es
				// interceptable aunque el servidor redirija a https. Dos años con
				// includeSubDomains es lo que piden las listas de precarga;
				// `preload` se deja fuera a propósito: inscribirse es casi
				// irreversible y es decisión del dueño del dominio, no de la app.
				w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// productionCSP.
//
// 'unsafe-inline' en script-src sigue ahí porque Inertia serializa la página
// inicial en un <script> inline y quitarlo exige nonces en el render del HTML
// raíz. Las directivas que no cuestan nada sí se cierran: base-uri impide que
// un <base> inyectado reescriba las URLs relativas, form-action impide que un
// formulario inyectado postee a otro dominio y object-src mata los plugins.
func productionCSP() string {
	return strings.Join([]string{
		"default-src 'self'",
		"script-src 'self' 'unsafe-inline'",
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data: blob:",
		"font-src 'self'",
		"connect-src 'self'",
		"frame-ancestors 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"object-src 'none'",
	}, "; ")
}
