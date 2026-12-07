package payment

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
)

// PublicHandler atiende el inicio, el retorno y la notificación de un pago.
type PublicHandler struct{ svc *Service }

func NewPublicHandler(svc *Service) *PublicHandler { return &PublicHandler{svc: svc} }

// Start responde POST /api/public/v1/orders/{token}/payments.
func (h *PublicHandler) Start(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, ok := publicapi.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPaymentBody)
	in, err := parseStart(r)
	if err != nil {
		var invalid *ValidationError
		if errors.As(err, &invalid) {
			httpx.WriteAPIValidationError(w, r, invalid.Fields)
			return
		}
		httpx.WriteAPIError(w, r, http.StatusUnprocessableEntity, "validation_failed", "El cuerpo no es un pago válido.")
		return
	}
	pay, created, err := h.svc.Start(r.Context(), p, chi.URLParam(r, "token"), in)
	if err != nil {
		writeStartError(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, toSession(pay))
}

// Return reconcilia y redirige al comercio. No lee el cuerpo.
func (h *PublicHandler) Return(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	token := chi.URLParam(r, "token")
	pay, err := h.svc.paymentForReturn(r.Context(), token, chi.URLParam(r, "payment_id"))
	if errors.Is(err, order.ErrNotFound) || errors.Is(err, ErrNotFound) {
		httpx.WriteAPINotFound(w, r)
		return
	}
	if err != nil {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	if err := h.svc.Reconcile(r.Context(), pay.ID, SourceReturn); err != nil {
		slog.Error("payment return reconcile", "payment_id", pay.ID, "err", err)
	}
	loc, err := withOrderToken(pay.ReturnURL, token)
	if err != nil {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	http.Redirect(w, r, loc, http.StatusSeeOther)
}

// Hook dispara la reconciliación e ignora el cuerpo.
func (h *PublicHandler) Hook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	pay, err := h.svc.paymentForHook(r.Context(), chi.URLParam(r, "gateway"), chi.URLParam(r, "payment_id"))
	if errors.Is(err, ErrNotFound) {
		httpx.WriteAPINotFound(w, r)
		return
	}
	if err != nil {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	if err := h.svc.Reconcile(r.Context(), pay.ID, SourceWebhook); err != nil {
		slog.Error("payment hook reconcile", "payment_id", pay.ID, "err", err)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"received": true})
}

func writeStartError(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *ValidationError
	switch {
	case errors.As(err, &invalid):
		httpx.WriteAPIValidationError(w, r, invalid.Fields)
	case errors.Is(err, order.ErrNotFound):
		httpx.WriteAPINotFound(w, r)
	case errors.Is(err, ErrGatewayUnavailable):
		httpx.WriteAPIError(w, r, http.StatusUnprocessableEntity, "gateway_unavailable", "Esta pasarela no está habilitada.")
	case errors.Is(err, ErrReturnURLNotAllowed):
		httpx.WriteAPIError(w, r, http.StatusUnprocessableEntity, "return_url_not_allowed", "La URL de retorno no pertenece a un dominio permitido.")
	case errors.Is(err, ErrOrderNotPayable):
		httpx.WriteAPIError(w, r, http.StatusConflict, "order_not_payable", "El pedido no se puede pagar.")
	case errors.Is(err, ErrPaymentInProgress):
		httpx.WriteAPIError(w, r, http.StatusConflict, "payment_in_progress", "Ya hay un pago en curso para este pedido.")
	case errors.Is(err, ErrGatewayError):
		httpx.WriteAPIError(w, r, http.StatusBadGateway, "gateway_error", "La pasarela no pudo iniciar el cobro.")
	default:
		slog.Error("payment start", "err", err)
		httpx.WriteAPIInternalError(w, r)
	}
}
