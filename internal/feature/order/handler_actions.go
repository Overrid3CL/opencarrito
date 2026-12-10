package order

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
)

// SetConfig guarda la config para avisos flash tras las acciones.
func (h *PanelHandler) SetConfig(cfg config.Config) {
	h.cfg = cfg
}

// Cancel atiende POST /orders/{id}/cancel.
func (h *PanelHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar pedidos.")
		return
	}
	id := chi.URLParam(r, "id")
	in := CancelInput{
		ExpectedStatus: r.PostFormValue("expected_status"),
		Reason:         r.PostFormValue("reason"),
		NotifyBuyer:    formBool(r.PostFormValue("notify_buyer")),
	}
	_, err = h.svc.Cancel(r.Context(), sc, id, in)
	h.writeActionResult(w, r, sc, id, err, "Pedido cancelado", "El pedido quedó cancelado.")
}

// Fulfill atiende POST /orders/{id}/fulfill.
func (h *PanelHandler) Fulfill(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar pedidos.")
		return
	}
	id := chi.URLParam(r, "id")
	in := FulfillInput{
		Tracking: Tracking{
			Carrier: r.PostFormValue("carrier"),
			Number:  r.PostFormValue("tracking_number"),
			URL:     r.PostFormValue("tracking_url"),
		},
		NotifyBuyer: formBool(r.PostFormValue("notify_buyer")),
	}
	_, err = h.svc.Fulfill(r.Context(), sc, id, in)
	h.writeActionResult(w, r, sc, id, err, "Entrega marcada", "La entrega del pedido quedó registrada.")
}

// UpdateTracking atiende POST /orders/{id}/tracking.
func (h *PanelHandler) UpdateTracking(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar pedidos.")
		return
	}
	id := chi.URLParam(r, "id")
	t := Tracking{
		Carrier: r.PostFormValue("carrier"),
		Number:  r.PostFormValue("tracking_number"),
		URL:     r.PostFormValue("tracking_url"),
	}
	_, err = h.svc.UpdateTracking(r.Context(), sc, id, t)
	h.writeActionResult(w, r, sc, id, err, "Seguimiento actualizado", "Los datos de seguimiento quedaron guardados.")
}

func (h *PanelHandler) writeActionResult(w http.ResponseWriter, r *http.Request, sc scope.Scope, id string, err error, title, body string) {
	path := "/orders/" + id
	switch {
	case err == nil:
		inertia.SetFlash(w, h.cfg, flash.Success, title, body)
		inertia.Redirect(w, r, path, http.StatusSeeOther)
	case errors.Is(err, ErrNotFound):
		inertia.RenderNotFound(w, r)
	case errors.Is(err, ErrStale):
		inertia.SetFlash(w, h.cfg, flash.Danger, "Pedido actualizado", "El pedido cambió mientras lo veías. Revísalo de nuevo.")
		inertia.Redirect(w, r, path, http.StatusSeeOther)
	case errors.Is(err, ErrNotCancellable), errors.Is(err, ErrNotFulfillable), errors.Is(err, ErrNoTracking):
		inertia.SetFlash(w, h.cfg, flash.Danger, "Acción no disponible", "Esa acción ya no se puede hacer sobre este pedido.")
		inertia.Redirect(w, r, path, http.StatusSeeOther)
	default:
		var invalid *ValidationError
		if errors.As(err, &invalid) {
			h.validation(w, r, sc, id, invalid.Fields)
			return
		}
		slog.Error("order action", "err", err, "path", r.URL.Path)
		inertia.RenderServerErrorErr(w, r, err)
	}
}

func (h *PanelHandler) validation(w http.ResponseWriter, r *http.Request, sc scope.Scope, id string, fields map[string]string) {
	o, err := h.svc.GetByID(r.Context(), sc.OrgID, id)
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
	props := map[string]any{
		"order":    toPanelOrder(o, pays, permission.Can(r.Context(), PermManage)),
		"payments": pays,
	}
	_ = inertia.ValidationError(w, r, "Orders/Show", props, fields)
}

func formBool(v string) bool {
	switch v {
	case "1", "true", "on", "yes":
		return true
	default:
		return false
	}
}
