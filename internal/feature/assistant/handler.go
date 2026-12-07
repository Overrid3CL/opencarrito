package assistant

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// DraftDTO es la respuesta de POST /assistant/generate.
type DraftDTO struct {
	Text       string `json:"text"`
	Disclaimer string `json:"disclaimer,omitempty"`
}

type errorDTO struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	// Contenido por usuario y organización: no debe quedar en cachés.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("assistant: encode response", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorDTO{Error: code, Message: message})
}

// Generate maneja POST /assistant/generate con {useCase, referenceId}. El cuerpo
// JSON lo vuelca a r.Form la plataforma (httpx.FormMiddleware); EnsureForm es
// idempotente y cubre los tests que montan el handler sin ese middleware.
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "La solicitud no es válida.")
		return
	}
	draft, err := h.svc.Generate(r.Context(), UseCase(r.FormValue("useCase")), r.FormValue("referenceId"))
	if err != nil {
		h.respondError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, DraftDTO{Text: draft.Text, Disclaimer: draft.Disclaimer})
}

func (h *Handler) respondError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized", "Debes iniciar sesión.")
	case errors.Is(err, ErrOrgRequired):
		writeError(w, http.StatusForbidden, "organization_required", "Selecciona una organización activa.")
	case errors.Is(err, ErrDisabled):
		writeError(w, http.StatusNotFound, "assistant_disabled", "El asistente de IA no está disponible.")
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Recurso no encontrado.")
	case errors.Is(err, ErrInvalidUseCase):
		writeError(w, http.StatusBadRequest, "invalid_use_case", "Caso de uso inválido.")
	case errors.Is(err, ErrReferenceRequired):
		writeError(w, http.StatusBadRequest, "reference_required", "Falta indicar el recurso a resumir.")
	case errors.Is(err, ErrCapReached):
		writeError(w, http.StatusTooManyRequests, "monthly_cap_reached",
			"Tu organización alcanzó el tope mensual del asistente de IA. Se renueva el próximo mes.")
	default:
		var upstream *UpstreamError
		if errors.As(err, &upstream) {
			if upstream.Retryable {
				writeError(w, http.StatusServiceUnavailable, "provider_unavailable",
					"El asistente de IA no está disponible en este momento. Intenta de nuevo en unos minutos.")
			} else {
				writeError(w, http.StatusBadGateway, "provider_rejected",
					"El asistente de IA no pudo procesar la solicitud.")
			}
			return
		}
		slog.ErrorContext(r.Context(), "assistant: generate failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal", "No se pudo generar el borrador.")
	}
}
