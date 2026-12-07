// Package publiclink is the platform half of the signed public links: access
// WITHOUT an account to ONE resource through an opaque token, with expiry and
// revocation. It is deliberately free of any storage or domain concept; the
// feature slice internal/feature/publiclink owns the table and the registry of
// resource resolvers. See docs/enlaces-publicos.md.
//
// Design rules:
//   - the token is opaque and random (32 bytes) and ONLY its SHA-256 is ever
//     persisted: a leaked database does not leak usable links;
//   - one token grants access to ONE resource, with its own expiry and an
//     independent revocation;
//   - no domain id and no organization id ever travels in the URL, and every
//     failure mode (unknown, malformed, expired, revoked) must answer the same,
//     so the endpoint cannot be used to enumerate tokens;
//   - the response is never cached, never indexed and never leaks the URL
//     through the Referer header (SetResponseHeaders).
//
// There is no visitor session: a shared summary is a single read-only GET, so
// the token in the URL is the credential on every request and nothing is
// written to the visitor's browser. A resource that needs several pages or
// POST actions should add its own session on top of this package.
package publiclink

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

const (
	// TokenBytes is the entropy of a link: 32 random bytes (256 bits).
	TokenBytes = 32

	// PathPrefix is the public mount of the links: /p/{token}.
	PathPrefix = "/p"

	// RateLimitPerMin bounds the public requests of a single IP per minute.
	// Deliberately tighter than the app-wide limit: the endpoint is
	// unauthenticated and the token is the only credential.
	RateLimitPerMin = 30

	// tokenLen is the length of base64.RawURLEncoding for TokenBytes bytes.
	tokenLen = 43
)

// Mint returns an opaque random token and its SHA-256 hash. Only the hash is
// meant to be persisted; the raw value exists solely inside the URL handed to
// the person creating the link.
func Mint() (raw, hash string, err error) {
	b := make([]byte, TokenBytes)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, Hash(raw), nil
}

// Hash is the one-way lookup key of a raw token.
func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// HashEqual compares two hashes in constant time.
func HashEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// LooksLikeToken reports whether raw has the exact shape Mint produces. It is a
// cheap pre-filter that spares the database lookup for garbage; it says nothing
// about whether the token exists.
func LooksLikeToken(raw string) bool {
	if len(raw) != tokenLen {
		return false
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}

// URL builds the shareable link. This is the only place a raw token ever
// appears in a URL.
func URL(baseURL, rawToken string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return base + PathPrefix + "/" + rawToken
}

// Active reports whether a link still grants access at now: not revoked and not
// expired (an expiry equal to now is already expired).
func Active(revokedAt *time.Time, expiresAt, now time.Time) bool {
	return revokedAt == nil && now.Before(expiresAt)
}

// SetResponseHeaders applies the headers every public-link response must carry
// (the page, and also the generic "unavailable" answer): no Referer, no
// indexing and no caching of a page whose URL is a credential.
func SetResponseHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Robots-Tag", "noindex, nofollow, noarchive")
	h.Set("Cache-Control", "no-store")
}

// RedactPath hides the token of a public-link path (/p/{token}) so request logs
// and metrics never store a credential. Any other path is returned unchanged.
func RedactPath(path string) string {
	if strings.HasPrefix(path, PathPrefix+"/") {
		return PathPrefix + "/:token"
	}
	return path
}
