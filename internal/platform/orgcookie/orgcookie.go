package orgcookie

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
	"time"
)

const CookieName = "opencarrito_active_org"

// Get returns the active org ID from the HMAC-signed cookie, or "" if absent or tampered.
func Get(r *http.Request, secret []byte) string {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return ""
	}
	parts := strings.SplitN(c.Value, ".", 2)
	if len(parts) != 2 {
		return ""
	}
	orgID, sig := parts[0], parts[1]
	if !hmac.Equal([]byte(sign(orgID, secret)), []byte(sig)) {
		return ""
	}
	return orgID
}

// Set writes the active org cookie (30-day expiry, HMAC-signed).
func Set(w http.ResponseWriter, orgID string, secret []byte, secure bool) {
	val := orgID + "." + sign(orgID, secret)
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    val,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
	})
}

// Clear deletes the active org cookie.
func Clear(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		MaxAge:   -1,
	})
}

func sign(orgID string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(orgID))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
