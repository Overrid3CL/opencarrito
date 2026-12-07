package legal

import "github.com/go-chi/chi/v5"

// RegisterRoutes monta los documentos legales SIN autenticación: tienen que
// poder leerse antes de crear una cuenta, que es justo cuando importan.
func RegisterRoutes(r chi.Router, h *Handler) {
	if h == nil {
		return
	}
	r.Get("/terms", h.Terms)
	r.Get("/privacy", h.Privacy)
}
