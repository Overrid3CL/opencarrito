// Package redact oculta credenciales que viajan en la ruta antes de loguearlas.
package redact

import (
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/publiclink"
)

// Path oculta credenciales que viajan en rutas antes de que se registren.
// Aplica el reemplazo de enlaces públicos y, además, el token de un pedido.
func Path(path string) string {
	path = publiclink.RedactPath(path)
	const prefix = "/api/public/v1/orders/"
	if !strings.HasPrefix(path, prefix) {
		return path
	}
	rest := path[len(prefix):]
	seg, after, found := strings.Cut(rest, "/")
	if seg == "" {
		return path
	}
	if !found {
		return prefix + "[token]"
	}
	return prefix + "[token]/" + after
}
