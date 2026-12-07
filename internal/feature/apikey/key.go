package apikey

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

// Key format:
//
//	ak_<43 chars base64url>   (256 bits from crypto/rand, 46 chars in total)
//
// The "ak_" prefix is deliberately product-neutral (scripts/rename.sh replaces
// the product name, which must not appear here) and lets secret scanners and
// humans recognise the credential. The visible prefix stored in the database and
// shown in the UI is the first 11 characters ("ak_" + 8 of the secret).
//
// Only SHA-256(key) is persisted. A plain fast hash is sufficient because the key
// is 256 bits of randomness (not a human password): there is nothing to brute
// force, so a slow KDF would only add latency to every API request.
const (
	keyPrefix        = "ak_"
	keySecretBytes   = 32
	visiblePrefixLen = len(keyPrefix) + 8
	keyLen           = len(keyPrefix) + 43
)

// GenerateKey returns a new random key, its visible prefix and its hash.
func GenerateKey() (plaintext, prefix, hash string, err error) {
	b := make([]byte, keySecretBytes)
	if _, err := rand.Read(b); err != nil {
		return "", "", "", fmt.Errorf("generate api key: %w", err)
	}
	plaintext = keyPrefix + base64.RawURLEncoding.EncodeToString(b)
	return plaintext, plaintext[:visiblePrefixLen], HashKey(plaintext), nil
}

// HashKey returns the lowercase hex SHA-256 of the key.
func HashKey(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// LooksLikeKey is a cheap syntactic check that avoids a database lookup for
// obviously foreign credentials (e.g. a JWT or a session token).
func LooksLikeKey(s string) bool {
	return len(s) == keyLen && strings.HasPrefix(s, keyPrefix)
}

// hashesEqual compares two hex hashes in constant time.
func hashesEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
