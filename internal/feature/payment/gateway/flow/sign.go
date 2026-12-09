package flow

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

// sign calcula el parámetro s de Flow: HMAC-SHA256 en hexadecimal minúsculo
// sobre los parámetros distintos de s, ordenados por nombre y concatenados
// como nombre+valor. Ver docs/pasarelas/flow.md.
func sign(params map[string]string, secret string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "s" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	mac := hmac.New(sha256.New, []byte(secret))
	for _, k := range keys {
		_, _ = mac.Write([]byte(k))
		_, _ = mac.Write([]byte(params[k]))
	}
	return hex.EncodeToString(mac.Sum(nil))
}
