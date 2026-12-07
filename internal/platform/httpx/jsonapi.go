package httpx

import (
	"encoding/json"
	"net/http"
)

// APIErrorBody is the single error envelope of the public JSON API (/api/v1):
//
//	{"error": {"code": "...", "message": "...", "fields": {"name": "..."}, "request_id": "..."}}
//
// `code` is a stable machine-readable identifier, `message` is human readable
// (Spanish), `fields` is only present on validation errors (422) and
// `request_id` echoes the X-Request-ID header to ease support.
type APIErrorBody struct {
	Code      string            `json:"code"`
	Message   string            `json:"message,omitempty"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

type apiErrorEnvelope struct {
	Error APIErrorBody `json:"error"`
}

// WriteJSON writes v as a JSON response with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // API messages contain <, > and & that clients should read verbatim
	_ = enc.Encode(v)
}

// WriteAPIError writes the standard API error envelope.
func WriteAPIError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeAPIError(w, r, status, APIErrorBody{Code: code, Message: message})
}

func writeAPIError(w http.ResponseWriter, r *http.Request, status int, body APIErrorBody) {
	if r != nil {
		body.RequestID = RequestID(r.Context())
	}
	WriteJSON(w, status, apiErrorEnvelope{Error: body})
}

// WriteAPIValidationError writes a 422 with per-field messages.
func WriteAPIValidationError(w http.ResponseWriter, r *http.Request, fields map[string]string) {
	writeAPIError(w, r, http.StatusUnprocessableEntity, APIErrorBody{
		Code:    "validation_failed",
		Message: "Los datos enviados no son válidos.",
		Fields:  fields,
	})
}

func WriteAPIInternalError(w http.ResponseWriter, r *http.Request) {
	WriteAPIError(w, r, http.StatusInternalServerError, "internal_error", "Error interno del servidor.")
}

func WriteAPIForbidden(w http.ResponseWriter, r *http.Request, code, message string) {
	if code == "" {
		code = "forbidden"
	}
	WriteAPIError(w, r, http.StatusForbidden, code, message)
}

func WriteAPINotFound(w http.ResponseWriter, r *http.Request) {
	WriteAPIError(w, r, http.StatusNotFound, "not_found", "Recurso no encontrado.")
}

func WriteAPIBadRequest(w http.ResponseWriter, r *http.Request, msg string) {
	WriteAPIError(w, r, http.StatusBadRequest, "bad_request", msg)
}
