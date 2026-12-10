package payment

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
	gonertia "github.com/romsar/gonertia/v2"
)

const paymentsPage = "Settings/Payments"

// SettingsHandler sirve Configuración → Pagos.
type SettingsHandler struct {
	store *CredentialStore
	reg   *Registry
	cfg   config.Config
}

func NewSettingsHandler(store *CredentialStore, reg *Registry, cfg config.Config) *SettingsHandler {
	return &SettingsHandler{store: store, reg: reg, cfg: cfg}
}

type gatewayView struct {
	ID            string      `json:"id"`
	Label         string      `json:"label"`
	Fields        []fieldView `json:"fields"`
	LiveAvailable bool        `json:"liveAvailable"`
	Test          modeView    `json:"test"`
	Live          modeView    `json:"live"`
}

type fieldView struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Secret bool   `json:"secret"`
}

type modeView struct {
	Configured bool   `json:"configured"`
	Enabled    bool   `json:"enabled"`
	Hint       string `json:"hint"`
}

func (h *SettingsHandler) Show(w http.ResponseWriter, r *http.Request) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para configurar los pagos.")
		return
	}
	props, err := h.pageProps(r, sc)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	_ = inertia.Render(w, r, paymentsPage, props)
}

func (h *SettingsHandler) SaveCredentials(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, gw, livemode, ok := h.target(w, r)
	if !ok {
		return
	}
	fields := gw.(Configurable).CredentialFields()
	creds := make(map[string]string, len(fields))
	for _, f := range fields {
		creds[f.Key] = r.PostFormValue(f.Key)
	}
	if err := h.store.Save(r.Context(), sc, gw.ID(), livemode, creds, ""); err != nil {
		h.writeSaveError(w, r, sc, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Credenciales guardadas", "Quedaron guardadas para el "+modeLabel(livemode)+".")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// modeLabel es el texto en español del modo para avisos del panel.
func modeLabel(livemode bool) string {
	if livemode {
		return "modo real"
	}
	return "modo de prueba"
}

func (h *SettingsHandler) Enable(w http.ResponseWriter, r *http.Request) {
	h.setEnabled(w, r, true)
}

func (h *SettingsHandler) Disable(w http.ResponseWriter, r *http.Request) {
	h.setEnabled(w, r, false)
}

func (h *SettingsHandler) setEnabled(w http.ResponseWriter, r *http.Request, enabled bool) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, gw, livemode, ok := h.target(w, r)
	if !ok {
		return
	}
	if enabled && livemode && !LiveAvailable(gw) {
		h.validation(w, r, sc, map[string]string{
			"form": gw.Label() + " todavía no está verificada para cobros reales.",
		})
		return
	}
	if err := h.store.SetEnabled(r.Context(), sc, gw.ID(), livemode, enabled); err != nil {
		h.writeSaveError(w, r, sc, err)
		return
	}
	title, body := "Pasarela deshabilitada", "Ya no se pueden iniciar cobros nuevos en ese modo."
	if enabled {
		title, body = "Pasarela habilitada", "La tienda ya puede cobrar con esa pasarela en ese modo."
	}
	inertia.SetFlash(w, h.cfg, flash.Success, title, body)
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// target resuelve la pasarela y el modo. Responde 404 si el modo o la pasarela no sirven.
func (h *SettingsHandler) target(w http.ResponseWriter, r *http.Request) (scope.Scope, Gateway, bool, bool) {
	livemode, ok := parseSettingsMode(chi.URLParam(r, "mode"))
	if !ok {
		inertia.RenderNotFound(w, r)
		return scope.Scope{}, nil, false, false
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para configurar los pagos.")
		return scope.Scope{}, nil, false, false
	}
	gw, ok := h.configurable(chi.URLParam(r, "gateway"))
	if !ok {
		inertia.RenderNotFound(w, r)
		return scope.Scope{}, nil, false, false
	}
	return sc, gw, livemode, true
}

func (h *SettingsHandler) configurable(id string) (Gateway, bool) {
	if h.reg == nil {
		return nil, false
	}
	reg, found := h.reg.Get(id)
	if !found || reg.Gateway == nil {
		return nil, false
	}
	if _, ok := reg.Gateway.(Configurable); !ok {
		return nil, false
	}
	return reg.Gateway, true
}

func parseSettingsMode(mode string) (livemode bool, ok bool) {
	switch mode {
	case "test":
		return false, true
	case "live":
		return true, true
	default:
		return false, false
	}
}

func (h *SettingsHandler) pageProps(r *http.Request, sc scope.Scope) (gonertia.Props, error) {
	rows, err := h.store.Statuses(r.Context(), sc.OrgID, h.reg)
	if err != nil {
		return nil, err
	}
	byID := map[string]*gatewayView{}
	order := make([]string, 0)
	for _, row := range rows {
		view, ok := byID[row.Gateway]
		if !ok {
			gw, _ := h.configurable(row.Gateway)
			fields := []fieldView{}
			live := true
			if gw != nil {
				for _, f := range gw.(Configurable).CredentialFields() {
					fields = append(fields, fieldView{Key: f.Key, Label: f.Label, Secret: f.Secret})
				}
				live = LiveAvailable(gw)
			}
			view = &gatewayView{
				ID: row.Gateway, Label: row.Label, Fields: fields, LiveAvailable: live,
			}
			byID[row.Gateway] = view
			order = append(order, row.Gateway)
		}
		mode := modeView{Configured: row.Configured, Enabled: row.Enabled, Hint: row.Hint}
		if row.Livemode {
			view.Live = mode
		} else {
			view.Test = mode
		}
	}
	gateways := make([]gatewayView, 0, len(order))
	for _, id := range order {
		gateways = append(gateways, *byID[id])
	}
	return gonertia.Props{
		"gateways":             gateways,
		"secretsKeyConfigured": h.store.SecretsKeyConfigured(),
	}, nil
}

func (h *SettingsHandler) writeSaveError(w http.ResponseWriter, r *http.Request, sc scope.Scope, err error) {
	var invalid *ValidationError
	switch {
	case errors.As(err, &invalid):
		h.validation(w, r, sc, invalid.Fields)
	case errors.Is(err, ErrSecretsKeyMissing):
		h.validation(w, r, sc, map[string]string{"form": "Falta configurar OPENCARRITO_SECRETS_KEY en el servidor."})
	case errors.Is(err, ErrCredentialsMissing):
		h.validation(w, r, sc, map[string]string{"form": "Faltan credenciales."})
	case errors.Is(err, ErrGatewayUnknown):
		inertia.RenderNotFound(w, r)
	default:
		h.fail(w, r, err)
	}
}

func (h *SettingsHandler) validation(w http.ResponseWriter, r *http.Request, sc scope.Scope, fields map[string]string) {
	props, err := h.pageProps(r, sc)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	_ = inertia.ValidationError(w, r, paymentsPage, props, fields)
}

func (h *SettingsHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("pagos", "err", err, "path", r.URL.Path)
	inertia.RenderServerErrorErr(w, r, err)
}
