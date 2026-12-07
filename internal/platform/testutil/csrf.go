package testutil

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/security"
)

const testCSRFSecret = "test-csrf-secret"

func WithCSRF(req *http.Request, token string) *http.Request {
	req.AddCookie(&http.Cookie{Name: "csrf_token", Value: token})
	req.Header.Set("X-CSRF-Token", token)
	return req.WithContext(security.ContextWithToken(req.Context(), token))
}

// NewCSRFToken acuña un token para peticiones anónimas (sin cookie de sesión).
func NewCSRFToken(t *testing.T) string {
	t.Helper()
	return NewCSRFTokenForSession(t, "")
}

// NewCSRFTokenForSession acuña un token ligado a la cookie de sesión dada
// (""= anónimo). Debe coincidir con el valor de la cookie opencarrito_session que
// lleve la petición.
func NewCSRFTokenForSession(t *testing.T, sessionCookieValue string) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	nonce := hex.EncodeToString(b)
	binding := ""
	if sessionCookieValue != "" {
		sum := sha256.Sum256([]byte(sessionCookieValue))
		binding = hex.EncodeToString(sum[:])
	}
	h := hmac.New(sha256.New, []byte(testCSRFSecret))
	h.Write([]byte(nonce))
	h.Write([]byte{0})
	h.Write([]byte(binding))
	mac := base64.RawURLEncoding.EncodeToString(h.Sum(nil))
	return nonce + "." + mac
}

func TestSessionSecret() string {
	return "test-session-secret"
}

func TestCSRFSecret() string {
	return testCSRFSecret
}
