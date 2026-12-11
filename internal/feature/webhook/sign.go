package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const secretPrefix = "whsec_"

// FormatSecret muestra el secreto como whsec_ + base64 estándar con relleno.
func FormatSecret(secret []byte) string {
	return secretPrefix + base64.StdEncoding.EncodeToString(secret)
}

// ParseSecret extrae los bytes del secreto a partir de la forma whsec_….
func ParseSecret(displayed string) ([]byte, error) {
	if !strings.HasPrefix(displayed, secretPrefix) {
		return nil, fmt.Errorf("webhook: secreto sin prefijo whsec_")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(displayed, secretPrefix))
	if err != nil {
		return nil, fmt.Errorf("webhook: secreto inválido: %w", err)
	}
	return raw, nil
}

// Sign returns "v1," + base64(HMAC-SHA256(secret, id + "." + unix + "." + body)).
func Sign(secret []byte, id string, ts time.Time, body []byte) string {
	unix := strconv.FormatInt(ts.UTC().Unix(), 10)
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(id))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write([]byte(unix))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// Verify comprueba una firma Standard Webhooks (solo tests y evento de prueba).
func Verify(secret []byte, id string, ts time.Time, body []byte, signature string) bool {
	want := Sign(secret, id, ts, body)
	return hmac.Equal([]byte(want), []byte(signature))
}
