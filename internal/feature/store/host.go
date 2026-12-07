package store

import (
	"net"
	"net/url"
	"regexp"
	"strings"
)

// labelPattern es una etiqueta DNS: 1 a 63 caracteres, sin guion al inicio ni al final.
var labelPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// NormalizeHost convierte una entrada de usuario o un Origin/URL en un host
// pelado: minúsculas, sin esquema, userinfo, puerto, ruta ni un "www." inicial.
// Devuelve ErrInvalidHost si el resultado no es un nombre de host.
func NormalizeHost(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ErrInvalidHost
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", ErrInvalidHost
	}
	host := strings.ToLower(u.Hostname())
	host = strings.TrimPrefix(host, "www.")
	if !validHost(host) {
		return "", ErrInvalidHost
	}
	return host, nil
}

func validHost(host string) bool {
	if host == "localhost" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return true
	}
	if len(host) < 1 || len(host) > 253 || !strings.Contains(host, ".") {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if !labelPattern.MatchString(label) {
			return false
		}
	}
	return true
}
