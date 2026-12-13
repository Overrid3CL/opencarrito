package order

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/redact"
	"github.com/go-chi/chi/v5"
)

// PaymentStatusSource informa el estado del intento de pago más reciente.
type PaymentStatusSource interface {
	LastStatus(ctx context.Context, orgID, orderID string) (status string, ok bool, err error)
}

// PublicHandler atiende POST y GET de pedidos en la API pública.
type PublicHandler struct {
	svc      *Service
	payments PaymentStatusSource
}

func NewPublicHandler(svc *Service) *PublicHandler { return &PublicHandler{svc: svc} }

// SetPaymentStatusSource conecta el estado del último pago en la consulta.
func (h *PublicHandler) SetPaymentStatusSource(s PaymentStatusSource) { h.payments = s }

func (h *PublicHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, ok := publicapi.PrincipalFrom(r.Context())
	if !ok {
		logInternal(r, errors.New("order: missing principal"))
		httpx.WriteAPIInternalError(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxOrderBody)
	in, fields, err := parseCreate(r)
	if err != nil {
		httpx.WriteAPIError(w, r, http.StatusUnprocessableEntity, "validation_failed", "El cuerpo no es un pedido válido.")
		return
	}
	if len(fields) > 0 {
		httpx.WriteAPIValidationError(w, r, fields)
		return
	}
	created, token, err := h.svc.Create(r.Context(), p, in)
	if err != nil {
		writeCreateError(w, r, err)
		return
	}
	dto := createdOrderDTO{orderDTO: toOrderDTO(created, "", false), Token: token}
	httpx.WriteJSON(w, http.StatusCreated, dto)
}

func (h *PublicHandler) Quote(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, ok := publicapi.PrincipalFrom(r.Context())
	if !ok {
		logInternal(r, errors.New("order: missing principal"))
		httpx.WriteAPIInternalError(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxOrderBody)
	in, fields, err := parseQuote(r)
	if err != nil {
		httpx.WriteAPIError(w, r, http.StatusUnprocessableEntity, "validation_failed", "El cuerpo no es un pedido válido.")
		return
	}
	if len(fields) > 0 {
		httpx.WriteAPIValidationError(w, r, fields)
		return
	}
	result, err := h.svc.Quote(r.Context(), p, in)
	if err != nil {
		writeCreateError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toQuoteDTO(result))
}

func (h *PublicHandler) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, ok := publicapi.PrincipalFrom(r.Context())
	if !ok {
		logInternal(r, errors.New("order: missing principal"))
		httpx.WriteAPIInternalError(w, r)
		return
	}
	o, err := h.svc.GetByToken(r.Context(), p.OrgID, p.Livemode, chi.URLParam(r, "token"))
	if errors.Is(err, ErrNotFound) {
		httpx.WriteAPINotFound(w, r)
		return
	}
	if err != nil {
		logInternal(r, err)
		httpx.WriteAPIInternalError(w, r)
		return
	}
	var last string
	var hasLast bool
	if h.payments != nil {
		last, hasLast, err = h.payments.LastStatus(r.Context(), p.OrgID, o.ID)
		if err != nil {
			logInternal(r, err)
			httpx.WriteAPIInternalError(w, r)
			return
		}
	}
	httpx.WriteJSON(w, http.StatusOK, toOrderDTO(o, last, hasLast))
}

type apiError struct {
	Code      string           `json:"code"`
	Message   string           `json:"message"`
	RequestID string           `json:"request_id,omitempty"`
	Items     []itemProblemDTO `json:"items,omitempty"`
	Preview   *previewDTO      `json:"preview,omitempty"`
	// Reason acompaña a coupon_invalid y a shipping_destination_unavailable.
	// MinSubtotal solo a coupon_invalid.
	Reason      string       `json:"reason,omitempty"`
	MinSubtotal amount.Minor `json:"min_subtotal,omitempty"`
}

func writeCreateError(w http.ResponseWriter, r *http.Request, err error) {
	var cart *CartError
	var changed *TotalChangedError
	var badCoupon *CouponError
	var noShipping *ShippingDestinationError
	var invalid *ValidationError
	switch {
	case errors.As(err, &invalid):
		httpx.WriteAPIValidationError(w, r, invalid.Fields)
	case errors.Is(err, ErrShippingUnavailable):
		httpx.WriteAPIError(w, r, http.StatusUnprocessableEntity, "shipping_method_unavailable", "La tienda no ofrece este método de entrega.")
	case errors.As(err, &cart):
		items := make([]itemProblemDTO, len(cart.Items))
		for i, it := range cart.Items {
			items[i] = itemProblemDTO{ID: it.ID, Code: it.Code, MaxQuantity: it.MaxQuantity, Index: it.Index}
		}
		writeExtra(w, r, http.StatusUnprocessableEntity, apiError{
			Code: "cart_invalid", Message: "Hay productos del carrito que no se pueden vender.", Items: items,
		})
	case errors.As(err, &noShipping):
		msg := "No hacemos despacho a esta comuna."
		if noShipping.Reason == pricing.ReasonTooHeavy {
			msg = "El pedido supera el peso máximo para despacho a esta comuna."
		}
		writeExtra(w, r, http.StatusUnprocessableEntity, apiError{
			Code: "shipping_destination_unavailable", Message: msg, Reason: noShipping.Reason,
		})
	case errors.As(err, &badCoupon):
		msg := "El cupón no es válido o ya no está disponible."
		if badCoupon.Reason == pricing.ReasonMinSubtotal {
			msg = "El subtotal del pedido no alcanza la compra mínima del cupón."
		}
		writeExtra(w, r, http.StatusUnprocessableEntity, apiError{
			Code: "coupon_invalid", Message: msg, Reason: badCoupon.Reason, MinSubtotal: badCoupon.MinSubtotal,
		})
	case errors.As(err, &changed):
		preview := toPreview(changed)
		writeExtra(w, r, http.StatusConflict, apiError{
			Code: "total_changed", Message: "El total del pedido cambió. Confirma el detalle actualizado.", Preview: &preview,
		})
	default:
		logInternal(r, err)
		httpx.WriteAPIInternalError(w, r)
	}
}

// logInternal deja rastro de un 500. La ruta pasa por redact.Path: el token del
// pedido es una credencial y no puede quedar en el log.
func logInternal(r *http.Request, err error) {
	slog.Error("order api", "err", err, "path", redact.Path(r.URL.Path))
}

func writeExtra(w http.ResponseWriter, r *http.Request, status int, body apiError) {
	body.RequestID = httpx.RequestID(r.Context())
	httpx.WriteJSON(w, status, struct {
		Error apiError `json:"error"`
	}{Error: body})
}
