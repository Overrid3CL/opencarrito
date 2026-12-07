package store

import (
	"crypto/rand"
	"regexp"
)

const keyAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// keyBodyLen es la parte aleatoria de una clave publicable.
const keyBodyLen = 24

// rejectFrom es el primer byte que se descarta para no sesgar la elección
// sobre un alfabeto de 62 caracteres (62*4 = 248).
const rejectFrom = 248

var keyPattern = regexp.MustCompile(`^pk_(test|live)_[A-Za-z0-9]{24}$`)

// ValidKey informa si key cumple el formato de una clave publicable.
func ValidKey(key string) bool {
	return keyPattern.MatchString(key)
}

// GenerateKey crea una clave pk_test_ o pk_live_ con 24 caracteres aleatorios.
func GenerateKey(livemode bool) (string, error) {
	body, err := randomBody(keyBodyLen)
	if err != nil {
		return "", err
	}
	prefix := "pk_test_"
	if livemode {
		prefix = "pk_live_"
	}
	return prefix + body, nil
}

func randomBody(n int) (string, error) {
	out := make([]byte, n)
	buf := make([]byte, 1)
	for i := 0; i < n; {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		if buf[0] >= rejectFrom {
			continue
		}
		out[i] = keyAlphabet[int(buf[0])%len(keyAlphabet)]
		i++
	}
	return string(out), nil
}
