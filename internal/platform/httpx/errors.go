package httpx

import (
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
)

func RenderNotFound(w http.ResponseWriter, r *http.Request) {
	inertia.RenderNotFound(w, r)
}

func RenderForbidden(w http.ResponseWriter, r *http.Request, message string) {
	inertia.RenderForbidden(w, r, message)
}

func RenderUnauthorized(w http.ResponseWriter, r *http.Request, message, loginURL string) {
	inertia.RenderUnauthorized(w, r, message, loginURL)
}

func RenderServerError(w http.ResponseWriter, r *http.Request) {
	inertia.RenderServerError(w, r)
}

func RenderTooManyRequests(w http.ResponseWriter, r *http.Request, retryAfter string) {
	inertia.RenderTooManyRequests(w, r, retryAfter)
}

func RenderValidationMessages(w http.ResponseWriter, r *http.Request, messages []string, status int) {
	w.WriteHeader(status)
	errs := make(map[string]string)
	for i, m := range messages {
		errs[string(rune('a'+i))] = m
	}
	if len(errs) == 0 {
		errs["_error"] = "Error de validación"
	}
	_ = inertia.ValidationError(w, r, "Errors/ServerError", nil, errs)
}

// RenderServerErrorErr es RenderServerError pero registra y reporta el error.
func RenderServerErrorErr(w http.ResponseWriter, r *http.Request, err error) {
	inertia.RenderServerErrorErr(w, r, err)
}
