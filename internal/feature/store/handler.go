package store

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	gonertia "github.com/romsar/gonertia/v2"
)

const pageComponent = "Settings/Store"

// Handler sirve Configuración → Tienda.
type Handler struct {
	svc *Service
	cfg config.Config
}

func NewHandler(svc *Service, cfg config.Config) *Handler {
	return &Handler{svc: svc, cfg: cfg}
}

func (h *Handler) pageProps(r *http.Request, sc scope.Scope) (gonertia.Props, error) {
	st, err := h.svc.Ensure(r.Context(), sc)
	if err != nil {
		return nil, err
	}
	domains, err := h.svc.ListDomains(r.Context(), sc)
	if err != nil {
		return nil, err
	}
	testKey, liveKey, err := h.svc.ActiveKeys(r.Context(), sc.OrgID)
	if err != nil {
		return nil, err
	}
	apiURL := strings.TrimRight(strings.TrimSpace(h.cfg.Auth.AppBaseURL), "/")
	return gonertia.Props{
		"store":     toStoreDTO(st),
		"domains":   toDomainDTOs(domains),
		"keys":      map[string]string{"test": testKey, "live": liveKey},
		"apiUrl":    apiURL,
		"widgetUrl": apiURL + "/static/widget/opencarrito.js",
	}, nil
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		inertia.RenderForbidden(w, r, "No tienes permisos para configurar la tienda.")
	case errors.Is(err, ErrNotFound):
		inertia.RenderNotFound(w, r)
	default:
		slog.Error("tienda", "err", err, "path", r.URL.Path)
		inertia.RenderServerErrorErr(w, r, err)
	}
}

func (h *Handler) validation(w http.ResponseWriter, r *http.Request, sc scope.Scope, fields map[string]string) {
	props, err := h.pageProps(r, sc)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	_ = inertia.ValidationError(w, r, pageComponent, props, fields)
}

// Show crea la tienda si falta y renderiza Configuración → Tienda.
func (h *Handler) Show(w http.ResponseWriter, r *http.Request) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		h.fail(w, r, ErrForbidden)
		return
	}
	props, err := h.pageProps(r, sc)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	_ = inertia.Render(w, r, pageComponent, props)
}

// Update guarda los datos y los métodos de entrega.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		h.fail(w, r, ErrForbidden)
		return
	}
	if _, err := h.svc.Ensure(r.Context(), sc); err != nil {
		h.fail(w, r, err)
		return
	}
	in := UpdateInput{
		PublicName:         r.PostFormValue("public_name"),
		NotificationEmail:  r.PostFormValue("notification_email"),
		DeliveryEnabled:    formBool(r.PostFormValue("delivery_enabled")),
		ShippingFlatCost:   r.PostFormValue("shipping_flat_cost"),
		PickupEnabled:      formBool(r.PostFormValue("pickup_enabled")),
		PickupInstructions: r.PostFormValue("pickup_instructions"),
		InvoiceEnabled:     formBool(r.PostFormValue("invoice_enabled")),
	}
	if _, err := h.svc.Update(r.Context(), sc, in); err != nil {
		if fields := FieldErrors(err); fields != nil {
			h.validation(w, r, sc, fields)
			return
		}
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Tienda actualizada", "Los datos de la tienda quedaron guardados.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// AddDomain agrega un dominio permitido.
func (h *Handler) AddDomain(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		h.fail(w, r, ErrForbidden)
		return
	}
	if _, err := h.svc.Ensure(r.Context(), sc); err != nil {
		h.fail(w, r, err)
		return
	}
	if _, err := h.svc.AddDomain(r.Context(), sc, r.PostFormValue("host")); err != nil {
		switch {
		case errors.Is(err, ErrInvalidHost):
			h.validation(w, r, sc, map[string]string{"host": "Ingresa un dominio válido."})
		case errors.Is(err, ErrDomainExists):
			h.validation(w, r, sc, map[string]string{"host": "Ese dominio ya está en la lista."})
		case errors.Is(err, ErrTooManyDomains):
			h.validation(w, r, sc, map[string]string{"host": "Puedes guardar hasta 20 dominios."})
		default:
			h.fail(w, r, err)
		}
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Dominio agregado", "El sitio ya puede usar el widget desde ese dominio.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// RemoveDomain quita un dominio. 404 si no pertenece a la organización.
func (h *Handler) RemoveDomain(w http.ResponseWriter, r *http.Request) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		h.fail(w, r, ErrForbidden)
		return
	}
	if err := h.svc.RemoveDomain(r.Context(), sc, chiParam(r, "id")); err != nil {
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Dominio eliminado", "El widget ya no se acepta desde ese dominio.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// RotateKey rota la clave de prueba o la real. Otro modo responde 404.
func (h *Handler) RotateKey(w http.ResponseWriter, r *http.Request) {
	livemode, ok := livemodeParam(chiParam(r, "mode"))
	if !ok {
		inertia.RenderNotFound(w, r)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		h.fail(w, r, ErrForbidden)
		return
	}
	if _, err := h.svc.Ensure(r.Context(), sc); err != nil {
		h.fail(w, r, err)
		return
	}
	if _, err := h.svc.RotateKey(r.Context(), sc, livemode); err != nil {
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Clave rotada", "La clave anterior dejó de funcionar de inmediato.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

func livemodeParam(mode string) (bool, bool) {
	switch mode {
	case "test":
		return false, true
	case "live":
		return true, true
	default:
		return false, false
	}
}

func formBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "on", "yes":
		return true
	default:
		return false
	}
}
