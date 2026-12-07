package middleware

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
)

func RateLimitHandler(w http.ResponseWriter, r *http.Request) {
	inertia.RenderTooManyRequests(w, r, w.Header().Get("Retry-After"))
}
