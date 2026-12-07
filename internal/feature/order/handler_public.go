package order

import (
	"errors"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/feature/publicapi"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
)

// PublicHandler atiende POST y GET de pedidos en la API pública.
type PublicHandler struct{ svc *Service }

func NewPublicHandler(svc *Service) *PublicHandler { return &PublicHandler{svc: svc} }

func (h *PublicHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, ok := publicapi.PrincipalFrom(r.Context())
	if !ok {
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
	dto := createdOrderDTO{orderDTO: toOrderDTO(created), Token: token}
	httpx.WriteJSON(w, http.StatusCreated, dto)
}

func (h *PublicHandler) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, ok := publicapi.PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	o, err := h.svc.GetByToken(r.Context(), p.OrgID, p.Livemode, chi.URLParam(r, "token"))
	if errors.Is(err, ErrNotFound) {
		httpx.WriteAPINotFound(w, r)
		return
	}
	if err != nil {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toOrderDTO(o))
}

type apiError struct {
	Code      string           `json:"code"`
	Message   string           `json:"message"`
	RequestID string           `json:"request_id,omitempty"`
	Items     []itemProblemDTO `json:"items,omitempty"`
	Preview   *previewDTO      `json:"preview,omitempty"`
}

func writeCreateError(w http.ResponseWriter, r *http.Request, err error) {
	var cart *CartError
	var changed *TotalChangedError
	var invalid *ValidationError
	switch {
	case errors.As(err, &invalid):
		httpx.WriteAPIValidationError(w, r, invalid.Fields)
	case errors.Is(err, ErrShippingUnavailable):
		httpx.WriteAPIError(w, r, http.StatusUnprocessableEntity, "shipping_method_unavailable", "La tienda no ofrece este método de entrega.")
	case errors.As(err, &cart):
		items := make([]itemProblemDTO, len(cart.Items))
		for i, it := range cart.Items {
			items[i] = itemProblemDTO{ID: it.ID, Code: it.Code, MaxQuantity: it.MaxQuantity}
		}
		writeExtra(w, r, http.StatusUnprocessableEntity, apiError{
			Code: "cart_invalid", Message: "Hay productos del carrito que no se pueden vender.", Items: items,
		})
	case errors.As(err, &changed):
		preview := toPreview(changed)
		writeExtra(w, r, http.StatusConflict, apiError{
			Code: "total_changed", Message: "El total del pedido cambió. Confirma el detalle actualizado.", Preview: &preview,
		})
	default:
		httpx.WriteAPIInternalError(w, r)
	}
}

func writeExtra(w http.ResponseWriter, r *http.Request, status int, body apiError) {
	body.RequestID = httpx.RequestID(r.Context())
	httpx.WriteJSON(w, status, struct {
		Error apiError `json:"error"`
	}{Error: body})
}
