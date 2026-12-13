package shipping

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
	gonertia "github.com/romsar/gonertia/v2"
)

const (
	indexPage    = "Settings/Shipping/Index"
	formPage     = "Settings/Shipping/Zone"
	settingsPath = "/settings/shipping"
)

// storeEnsurer crea la tienda si falta y la devuelve. Lo implementa store.Service.
type storeEnsurer interface {
	Ensure(ctx context.Context, sc scope.Scope) (store.Store, error)
}

// PanelHandler atiende Configuración → Despacho.
type PanelHandler struct {
	svc    *Service
	stores storeEnsurer
	cfg    config.Config
}

func NewPanelHandler(svc *Service, stores storeEnsurer, cfg config.Config) *PanelHandler {
	return &PanelHandler{svc: svc, stores: stores, cfg: cfg}
}

func (h *PanelHandler) indexProps(r *http.Request, sc scope.Scope) (gonertia.Props, error) {
	st, err := h.stores.Ensure(r.Context(), sc)
	if err != nil {
		return nil, err
	}
	zones, err := h.svc.List(r.Context(), sc)
	if err != nil {
		return nil, err
	}
	mode := st.ShippingMode
	if mode == "" {
		mode = store.ShippingModeFlat
	}
	return gonertia.Props{"mode": mode, "zones": toListDTOs(zones)}, nil
}

func (h *PanelHandler) formProps(zone *zoneFormDTO) gonertia.Props {
	regions, comunas := referenceLists()
	props := gonertia.Props{"zone": nil, "regions": regions, "comunas": comunas}
	if zone != nil {
		props["zone"] = zone
	}
	return props
}

// Index atiende GET /settings/shipping.
func (h *PanelHandler) Index(w http.ResponseWriter, r *http.Request) {
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	props, err := h.indexProps(r, sc)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if err := inertia.Render(w, r, indexPage, props); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// invalidIndex pinta la lista con errores por campo (422).
func (h *PanelHandler) invalidIndex(w http.ResponseWriter, r *http.Request, sc scope.Scope, fields map[string]string) {
	props, err := h.indexProps(r, sc)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	_ = inertia.ValidationError(w, r, indexPage, props, fields)
}

// SetMode atiende POST /settings/shipping/mode.
func (h *PanelHandler) SetMode(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	if _, err := h.stores.Ensure(r.Context(), sc); err != nil {
		h.fail(w, r, err)
		return
	}
	err := h.svc.SetMode(r.Context(), sc, strings.TrimSpace(r.PostFormValue("mode")))
	var invalid *ValidationError
	switch {
	case errors.As(err, &invalid):
		h.invalidIndex(w, r, sc, invalid.Fields)
		return
	case errors.Is(err, ErrNoZones):
		h.invalidIndex(w, r, sc, map[string]string{"mode": "Crea al menos una zona antes de activar el despacho por zonas"})
		return
	case err != nil:
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Modo de despacho guardado", "El cambio vale para los pedidos nuevos.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// New atiende GET /settings/shipping/zones/new.
func (h *PanelHandler) New(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.scope(w, r); !ok {
		return
	}
	if err := inertia.Render(w, r, formPage, h.formProps(nil)); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// Edit atiende GET /settings/shipping/zones/{id}/edit.
func (h *PanelHandler) Edit(w http.ResponseWriter, r *http.Request) {
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	z, err := h.svc.Get(r.Context(), sc, chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	dto := toFormDTO(z)
	if err := inertia.Render(w, r, formPage, h.formProps(&dto)); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// Create atiende POST /settings/shipping/zones.
func (h *PanelHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	if _, err := h.stores.Ensure(r.Context(), sc); err != nil {
		h.fail(w, r, err)
		return
	}
	_, err := h.svc.Create(r.Context(), sc, parseInput(r))
	var invalid *ValidationError
	if errors.As(err, &invalid) {
		h.invalidForm(w, r, settingsPath+"/zones/new", nil, invalid.Fields)
		return
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Zona creada", "La zona ya se puede usar con el despacho por zonas.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// Update atiende POST /settings/shipping/zones/{id}.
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
	current, err := h.svc.Get(r.Context(), sc, id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	_, err = h.svc.Update(r.Context(), sc, id, parseInput(r))
	var invalid *ValidationError
	if errors.As(err, &invalid) {
		dto := toFormDTO(current)
		h.invalidForm(w, r, settingsPath+"/zones/"+id+"/edit", &dto, invalid.Fields)
		return
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Zona guardada", "Los pedidos ya creados no cambian.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// Delete atiende POST /settings/shipping/zones/{id}/delete.
func (h *PanelHandler) Delete(w http.ResponseWriter, r *http.Request) {
	sc, ok := h.scope(w, r)
	if !ok {
		return
	}
	err := h.svc.Delete(r.Context(), sc, chi.URLParam(r, "id"))
	if errors.Is(err, ErrLastZone) {
		h.invalidIndex(w, r, sc, map[string]string{
			"zone": "No puedes eliminar la última zona mientras el despacho es por zonas. Cambia primero a costo fijo.",
		})
		return
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Zona eliminada", "Los pedidos ya creados conservan su nombre y su costo de envío.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

func (h *PanelHandler) scope(w http.ResponseWriter, r *http.Request) (scope.Scope, bool) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para configurar el despacho.")
		return scope.Scope{}, false
	}
	return sc, true
}

func (h *PanelHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		inertia.RenderForbidden(w, r, "No tienes permisos para configurar el despacho.")
	case errors.Is(err, ErrNotFound), errors.Is(err, store.ErrNotFound):
		inertia.RenderNotFound(w, r)
	default:
		slog.Error("shipping panel", "err", err, "path", r.URL.Path)
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// invalidForm pinta el formulario de zona con errores por campo y la URL canónica del formulario.
func (h *PanelHandler) invalidForm(w http.ResponseWriter, r *http.Request, path string, zone *zoneFormDTO, fields map[string]string) {
	r2 := r.Clone(r.Context())
	u := *r.URL
	u.Path, u.RawPath, u.RawQuery = path, "", ""
	r2.URL = &u
	r2.RequestURI = path
	_ = inertia.ValidationError(w, r2, formPage, h.formProps(zone), fields)
}

// parseInput lee el formulario de una zona. Las tarifas llegan como dos listas
// paralelas (límite y precio); un límite vacío es «sin límite de peso».
func parseInput(r *http.Request) Input {
	in := Input{
		Name:    r.PostFormValue("name"),
		Regions: r.PostForm["region"],
		Comunas: r.PostForm["comuna"],
	}
	maxes, prices := r.PostForm["rate_max_weight_grams"], r.PostForm["rate_price"]
	n := max(len(maxes), len(prices))
	for i := 0; i < n; i++ {
		var ri RateInput
		if i < len(maxes) {
			ri.MaxWeightGrams = maxes[i]
		}
		if i < len(prices) {
			ri.Price = prices[i]
		}
		in.Rates = append(in.Rates, ri)
	}
	return in
}
