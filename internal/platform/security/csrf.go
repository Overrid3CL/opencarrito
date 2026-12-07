package security

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

const (
	csrfCookieName = "csrf_token"
	csrfFormField  = "csrf_token"
	csrfHeader     = "X-CSRF-Token"
)

type ctxKey int

const tokenCtxKey ctxKey = iota

func CSRF(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isAPIPath(r.URL.Path) {
				// Stateless API: no CSRF cookie is issued or checked (see isCSRFExempt).
				next.ServeHTTP(w, r)
				return
			}
			if isSafeMethod(r.Method) || isCSRFExempt(r) {
				token := ensureToken(w, r, cfg)
				ctx := context.WithValue(r.Context(), tokenCtxKey, token)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			cookie, err := r.Cookie(csrfCookieName)
			if err != nil || cookie.Value == "" {
				http.Error(w, "CSRF token missing", http.StatusForbidden)
				return
			}
			submitted := r.Header.Get(csrfHeader)
			if submitted == "" {
				submitted = r.FormValue(csrfFormField)
			}
			if submitted == "" || !secureCompare(cookie.Value, submitted) {
				http.Error(w, "CSRF token invalid", http.StatusForbidden)
				return
			}
			if !validToken(cookie.Value, cfg.Session.CSRFSecret, sessionBinding(r)) {
				http.Error(w, "CSRF token invalid", http.StatusForbidden)
				return
			}

			ctx := context.WithValue(r.Context(), tokenCtxKey, cookie.Value)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func TokenFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(tokenCtxKey).(string); ok {
		return v
	}
	return ""
}

// ContextWithToken attaches a CSRF token for tests and page rendering.
func ContextWithToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenCtxKey, token)
}

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// isAPIPath reports whether the path belongs to the public JSON API (/api/).
//
// That surface authenticates exclusively with an `Authorization: Bearer <api key>`
// header (internal/feature/apikey) and ignores cookies altogether, so a
// cross-site request cannot ride on ambient browser credentials: there is nothing
// for CSRF protection to protect, and answering a missing token with the HTML/text
// CSRF error would break the "errors are always JSON" contract. The CSRF cookie
// is therefore neither issued nor checked there.
func isAPIPath(path string) bool {
	return strings.HasPrefix(path, "/api/")
}

// isCSRFExempt decides whether a request bypasses CSRF verification.
//
// Health/readiness probes, static assets and external webhooks (authenticated
// out-of-band via a provider secret) are always exempt. The public API (/api/) is
// handled earlier, see isAPIPath.
func isCSRFExempt(r *http.Request) bool {
	path := r.URL.Path
	return path == "/health" || path == "/ready" ||
		strings.HasPrefix(path, "/static/") ||
		strings.HasPrefix(path, "/webhooks/") ||
		isAPIPath(path)
}

func ensureToken(w http.ResponseWriter, r *http.Request, cfg config.Config) string {
	binding := sessionBinding(r)
	if c, err := r.Cookie(csrfCookieName); err == nil && c.Value != "" && validToken(c.Value, cfg.Session.CSRFSecret, binding) {
		return c.Value
	}
	token := newToken(cfg.Session.CSRFSecret, binding)
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   cfg.CookiesSecure(),
	})
	return token
}

// sessionBinding ata el token CSRF a la sesión del navegador que lo pide.
//
// Sin esto el esquema era un double-submit firmado con un secreto global: un
// token válido para CUALQUIER visitante valía para todos, así que a quien
// pudiera escribir una cookie en el dominio (un subdominio tomado, un MITM en
// http) le bastaba con plantar un par cookie+campo propio. Metiendo el hash de
// la cookie de sesión en el HMAC, un token solo sirve dentro de la sesión para
// la que se acuñó.
//
// Se hashea la cookie para no exponer el valor de sesión dentro de un token
// que viaja en formularios y en el HTML. Las peticiones anónimas (login,
// registro) no tienen cookie de sesión y quedan con binding vacío: ahí el
// token es el double-submit firmado de siempre. Al iniciar/cerrar sesión la
// cookie cambia, el token anterior deja de valer y el GET posterior (el
// redirect) acuña uno nuevo.
func sessionBinding(r *http.Request) string {
	c, err := r.Cookie(session.CookieName())
	if err != nil || c.Value == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(c.Value))
	return hex.EncodeToString(sum[:])
}

func newToken(secret, binding string) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	nonce := hex.EncodeToString(b)
	mac := sign(nonce, secret, binding)
	return nonce + "." + mac
}

func validToken(token, secret, binding string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}
	return secureCompare(sign(parts[0], secret, binding), parts[1])
}

func sign(nonce, secret, binding string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(nonce))
	// Separador que no puede aparecer en un hex: evita ambigüedad entre cortes
	// distintos de la misma concatenación.
	h.Write([]byte{0})
	h.Write([]byte(binding))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func secureCompare(a, b string) bool {
	return hmac.Equal([]byte(a), []byte(b))
}
