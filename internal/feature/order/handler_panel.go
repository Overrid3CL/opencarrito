package order

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/pagination"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
)

// PaymentLister lee los intentos de un pedido para el detalle.
// La implementa payment.Service. Vive aquí para que order no importe payment.
type PaymentLister interface {
	ListForPanel(ctx context.Context, orgID, orderID string) ([]PanelPayment, error)
}

// PanelHandler atiende el listado, el detalle y las acciones de pedidos.
type PanelHandler struct {
	svc      *Service
	payments PaymentLister
	cfg      config.Config
}

func NewPanelHandler(svc *Service, payments PaymentLister) *PanelHandler {
	return &PanelHandler{svc: svc, payments: payments}
}

// Index muestra los pedidos de la organización activa.
func (h *PanelHandler) Index(w http.ResponseWriter, r *http.Request) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	f := filterFromRequest(r)
	rows, total, err := h.svc.List(r.Context(), sc.OrgID, f)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	mode := "live"
	if !f.Livemode {
		mode = "test"
	}
	if err := inertia.Render(w, r, "Orders/Index", map[string]any{
		"orders": toOrderListDTO(rows),
		"filters": orderFiltersDTO{
			Mode: mode, Status: normalizeStatus(f.Status), Fulfillment: normalizeFulfillment(f.Fulfillment),
			Review: f.NeedsReview, Invoice: f.Invoice, Q: f.Query,
		},
		"pagination": orderPaginationDTO{Page: f.Page, PerPage: f.PerPage, Total: total},
	}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// Show muestra un pedido y sus intentos de pago.
func (h *PanelHandler) Show(w http.ResponseWriter, r *http.Request) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	o, err := h.svc.GetByID(r.Context(), sc.OrgID, chi.URLParam(r, "id"))
	if errors.Is(err, ErrNotFound) {
		inertia.RenderNotFound(w, r)
		return
	}
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	pays, err := h.listPayments(r.Context(), sc.OrgID, o.ID)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if err := inertia.Render(w, r, "Orders/Show", map[string]any{
		"order":    toPanelOrder(o, pays, permission.Can(r.Context(), PermManage)),
		"payments": pays,
	}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

func (h *PanelHandler) listPayments(ctx context.Context, orgID, orderID string) ([]PanelPayment, error) {
	if h.payments == nil {
		return []PanelPayment{}, nil
	}
	pays, err := h.payments.ListForPanel(ctx, orgID, orderID)
	if err != nil {
		return nil, err
	}
	if pays == nil {
		return []PanelPayment{}, nil
	}
	return pays, nil
}

func filterFromRequest(r *http.Request) ListFilter {
	q := r.URL.Query()
	return ListFilter{
		Livemode:    q.Get("mode") != "test",
		Status:      q.Get("status"),
		Fulfillment: q.Get("fulfillment"),
		NeedsReview: q.Get("review") == "1",
		Invoice:     q.Get("invoice") == "1",
		Query:       clipQuery(q.Get("q")),
		Page:        pagination.ParsePage(q.Get("page")),
		PerPage:     listPerPage,
	}
}

func clipQuery(q string) string {
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) <= 100 {
		return q
	}
	return string([]rune(q)[:100])
}
