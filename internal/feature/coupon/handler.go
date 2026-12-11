package coupon

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // America/Santiago disponible aunque la imagen no traiga tzdata

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
	gonertia "github.com/romsar/gonertia/v2"
)

const (
	listPage = "Coupons/Index"
	formPage = "Coupons/Form"
)

// PanelHandler atiende la lista, el alta, la edición y el estado de los cupones.
type PanelHandler struct {
	svc *Service
	cfg config.Config
}

func NewPanelHandler(svc *Service, cfg config.Config) *PanelHandler {
	return &PanelHandler{svc: svc, cfg: cfg}
}

// Index atiende GET /coupons.
func (h *PanelHandler) Index(w http.ResponseWriter, r *http.Request) {
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	items, err := h.svc.List(r.Context(), sc.OrgID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if err := inertia.Render(w, r, listPage, gonertia.Props{"coupons": toDTOs(items)}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// New atiende GET /coupons/new.
func (h *PanelHandler) New(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.scope(w, r); !ok {
		return
	}
	if err := inertia.Render(w, r, formPage, gonertia.Props{"coupon": nil}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// Edit atiende GET /coupons/{id}/edit.
func (h *PanelHandler) Edit(w http.ResponseWriter, r *http.Request) {
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	c, err := h.svc.Get(r.Context(), sc.OrgID, chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if err := inertia.Render(w, r, formPage, gonertia.Props{"coupon": toDTO(Item{Coupon: c})}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// Create atiende POST /coupons.
func (h *PanelHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	in, dateErrs := parseForm(r, true)
	if len(dateErrs) > 0 {
		h.invalid(w, r, "/coupons/new", nil, mergeErrors(dateErrs, in, true))
		return
	}
	_, err := h.svc.Create(r.Context(), sc, in)
	var invalid *ValidationError
	if errors.As(err, &invalid) {
		h.invalid(w, r, "/coupons/new", nil, invalid.Fields)
		return
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Cupón creado", "El cupón quedó activo.")
	inertia.Redirect(w, r, "/coupons", http.StatusSeeOther)
}

// Update atiende POST /coupons/{id}.
func (h *PanelHandler) Update(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "id")
	current, err := h.svc.Get(r.Context(), sc.OrgID, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	in, dateErrs := parseForm(r, false)
	editPath := "/coupons/" + id + "/edit"
	cur := toDTO(Item{Coupon: current})
	if len(dateErrs) > 0 {
		h.invalid(w, r, editPath, &cur, mergeErrors(dateErrs, in, false))
		return
	}
	_, err = h.svc.Update(r.Context(), sc, id, in)
	var invalid *ValidationError
	if errors.As(err, &invalid) {
		h.invalid(w, r, editPath, &cur, invalid.Fields)
		return
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Cupón guardado", "Los pedidos ya creados no cambian.")
	inertia.Redirect(w, r, "/coupons", http.StatusSeeOther)
}

// Enable atiende POST /coupons/{id}/enable.
func (h *PanelHandler) Enable(w http.ResponseWriter, r *http.Request) { h.setEnabled(w, r, true) }

// Disable atiende POST /coupons/{id}/disable.
func (h *PanelHandler) Disable(w http.ResponseWriter, r *http.Request) { h.setEnabled(w, r, false) }

func (h *PanelHandler) setEnabled(w http.ResponseWriter, r *http.Request, enabled bool) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	if _, err := h.svc.SetEnabled(r.Context(), sc, chi.URLParam(r, "id"), enabled); err != nil {
		h.fail(w, r, err)
		return
	}
	title, body := "Cupón deshabilitado", "Ya no se puede aplicar en nuevos pedidos."
	if enabled {
		title, body = "Cupón habilitado", "Ya se puede aplicar en nuevos pedidos."
	}
	inertia.SetFlash(w, h.cfg, flash.Success, title, body)
	inertia.Redirect(w, r, "/coupons", http.StatusSeeOther)
}

func (h *PanelHandler) scope(w http.ResponseWriter, r *http.Request) (scope.Scope, bool) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar cupones.")
		return scope.Scope{}, false
	}
	return sc, true
}

func (h *PanelHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNotFound) {
		inertia.RenderNotFound(w, r)
		return
	}
	slog.Error("coupon panel", "err", err, "path", r.URL.Path)
	inertia.RenderServerErrorErr(w, r, err)
}

// invalid pinta el formulario con errores por campo y la URL canónica del formulario.
func (h *PanelHandler) invalid(w http.ResponseWriter, r *http.Request, path string, c *couponDTO, fields map[string]string) {
	r2 := r.Clone(r.Context())
	u := *r.URL
	u.Path, u.RawPath, u.RawQuery = path, "", ""
	r2.URL = &u
	r2.RequestURI = path
	props := gonertia.Props{"coupon": nil}
	if c != nil {
		props["coupon"] = c
	}
	_ = inertia.ValidationError(w, r2, formPage, props, fields)
}

// parseForm lee el formulario. Un número ilegible queda fuera de rango para que
// Validate lo informe con el mensaje del campo; una fecha ilegible se informa aparte.
func parseForm(r *http.Request, create bool) (Input, map[string]string) {
	in := Input{
		Kind:        strings.TrimSpace(r.PostFormValue("kind")),
		Value:       parseInt(r.PostFormValue("value"), 0),
		MinSubtotal: parseInt(r.PostFormValue("min_subtotal"), -1),
	}
	if create {
		in.Code = r.PostFormValue("code")
	}
	if raw := strings.TrimSpace(r.PostFormValue("min_subtotal")); raw == "" {
		in.MinSubtotal = 0
	}
	if raw := strings.TrimSpace(r.PostFormValue("max_uses")); raw != "" {
		n := int(parseInt(raw, 0))
		if n > MaxUsesLimit {
			n = MaxUsesLimit + 1
		}
		in.MaxUses = &n
	}
	errs := map[string]string{}
	in.StartsAt = parseDate(r.PostFormValue("starts_at"), "starts_at", errs)
	in.EndsAt = parseDate(r.PostFormValue("ends_at"), "ends_at", errs)
	return in, errs
}

func parseInt(raw string, bad int64) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return bad
	}
	return n
}

func parseDate(raw, field string, errs map[string]string) *time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	loc := panelLocation()
	for _, layout := range []string{inputLayout, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			t = t.UTC()
			return &t
		}
	}
	errs[field] = "La fecha no es válida."
	return nil
}

// mergeErrors suma los errores de fechas a los de Validate.
func mergeErrors(dates map[string]string, in Input, create bool) map[string]string {
	out := map[string]string{}
	var invalid *ValidationError
	if _, err := Validate(in, create); errors.As(err, &invalid) {
		for k, v := range invalid.Fields {
			out[k] = v
		}
	}
	for k, v := range dates {
		out[k] = v
	}
	return out
}
