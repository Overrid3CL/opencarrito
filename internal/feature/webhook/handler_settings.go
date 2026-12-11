package webhook

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
	gonertia "github.com/romsar/gonertia/v2"
)

const (
	settingsPath = "/settings/webhooks"
	settingsPage = "Settings/Webhooks"
)

// SettingsHandler sirve Configuración → Webhooks.
type SettingsHandler struct {
	store   *Store
	deliver *Deliverer
	outbox  *outbox.Service
	cfg     config.Config
	audit   *audit.Recorder
}

// NewSettingsHandler arma el handler del panel.
func NewSettingsHandler(store *Store, deliver *Deliverer, ob *outbox.Service, cfg config.Config, rec *audit.Recorder) *SettingsHandler {
	return &SettingsHandler{store: store, deliver: deliver, outbox: ob, cfg: cfg, audit: rec}
}

func parseMode(raw string) (livemode bool, ok bool) {
	switch strings.TrimSpace(raw) {
	case "test":
		return false, true
	case "live":
		return true, true
	default:
		return false, false
	}
}

func (h *SettingsHandler) allowInsecure() bool {
	return !h.cfg.IsProduction() || h.cfg.WebhookAllowPrivateHosts
}

func (h *SettingsHandler) Show(w http.ResponseWriter, r *http.Request) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar webhooks.")
		return
	}
	props, err := h.pageProps(r, sc, nil, "")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.renderPage(w, r, props)
}

// renderPage pinta Settings/Webhooks con url canónica /settings/webhooks para que
// un POST a /{mode} o /{mode}/test no deje al navegador en una ruta sin GET.
func (h *SettingsHandler) renderPage(w http.ResponseWriter, r *http.Request, props gonertia.Props) {
	r2 := r.Clone(r.Context())
	u := *r.URL
	u.Path = settingsPath
	u.RawPath = ""
	u.RawQuery = ""
	r2.URL = &u
	r2.RequestURI = settingsPath
	_ = inertia.Render(w, r2, settingsPage, props)
}

func (h *SettingsHandler) Save(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	livemode, ok := parseMode(chi.URLParam(r, "mode"))
	if !ok {
		inertia.RenderNotFound(w, r)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar webhooks.")
		return
	}
	rawURL := strings.TrimSpace(r.PostFormValue("url"))
	enabled := parseEnabled(r.PostFormValue("enabled"))
	if err := ValidateURL(rawURL, h.allowInsecure()); err != nil {
		h.validation(w, r, sc, map[string]string{"url": err.Error()})
		return
	}
	plain, created, err := h.store.Save(r.Context(), sc.OrgID, livemode, rawURL, enabled)
	if err != nil {
		if errors.Is(err, ErrSecretsKeyMissing) {
			h.validation(w, r, sc, map[string]string{"form": "Falta configurar OPENCARRITO_SECRETS_KEY en el servidor."})
			return
		}
		h.fail(w, r, err)
		return
	}
	h.record(r, sc.OrgID, audit.ActionWebhookEndpointUpdated, ModeName(livemode), enabled, rawURL)
	if created {
		props, err := h.pageProps(r, sc, &plain, ModeName(livemode))
		if err != nil {
			h.fail(w, r, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h.renderPage(w, r, props)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Webhook guardado", "Quedó actualizado el destino del "+modeLabel(livemode)+".")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

func (h *SettingsHandler) RotateSecret(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	livemode, ok := parseMode(chi.URLParam(r, "mode"))
	if !ok {
		inertia.RenderNotFound(w, r)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar webhooks.")
		return
	}
	plain, err := h.store.RotateSecret(r.Context(), sc.OrgID, livemode)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		if errors.Is(err, ErrSecretsKeyMissing) {
			h.validation(w, r, sc, map[string]string{"form": "Falta configurar OPENCARRITO_SECRETS_KEY en el servidor."})
			return
		}
		h.fail(w, r, err)
		return
	}
	h.record(r, sc.OrgID, audit.ActionWebhookSecretRotated, ModeName(livemode), false, "")
	props, err := h.pageProps(r, sc, &plain, ModeName(livemode))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	h.renderPage(w, r, props)
}

func (h *SettingsHandler) SendTest(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	livemode, ok := parseMode(chi.URLParam(r, "mode"))
	if !ok {
		inertia.RenderNotFound(w, r)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar webhooks.")
		return
	}
	ep, ok, err := h.store.Get(r.Context(), sc.OrgID, livemode)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if !ok {
		h.validation(w, r, sc, map[string]string{"form": "Guarda primero la dirección del destino."})
		return
	}
	id, body, err := NewTestEvent(livemode, h.deliver.Now())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	status, err := h.deliver.Deliver(r.Context(), ep, id, body)
	result := testResultMessage(status, err)
	props, err := h.pageProps(r, sc, nil, "")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	props["testResult"] = testResultDTO{Mode: ModeName(livemode), Message: result}
	h.renderPage(w, r, props)
}

func (h *SettingsHandler) RetryDelivery(w http.ResponseWriter, r *http.Request) {
	if err := httpx.EnsureForm(r); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		inertia.RenderForbidden(w, r, "No tienes permisos para gestionar webhooks.")
		return
	}
	id := chi.URLParam(r, "id")
	if h.outbox == nil {
		h.fail(w, r, errors.New("webhook: outbox no configurado"))
		return
	}
	if err := h.outbox.RetryByOrg(r.Context(), sc.OrgID, "webhook", id); err != nil {
		if errors.Is(err, outbox.ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		if errors.Is(err, outbox.ErrNotRetryable) {
			inertia.SetFlash(w, h.cfg, flash.Danger, "No se puede reenviar", "Solo se reenvían entregas fallidas.")
			inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
			return
		}
		h.fail(w, r, err)
		return
	}
	h.audit.Record(r.Context(), audit.Entry{
		OrgID:      sc.OrgID,
		Action:     audit.ActionWebhookDeliveryRetried,
		EntityType: audit.EntityOutboundMessage,
		EntityID:   id,
		Metadata:   map[string]any{"channel": "webhook"},
	})
	inertia.SetFlash(w, h.cfg, flash.Success, "Entrega reenviada", "Volverá a intentarse en breve.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

func (h *SettingsHandler) pageProps(r *http.Request, sc scope.Scope, revealed *string, revealedMode string) (gonertia.Props, error) {
	test, _, err := h.endpointDTO(r, sc.OrgID, false)
	if err != nil {
		return nil, err
	}
	live, _, err := h.endpointDTO(r, sc.OrgID, true)
	if err != nil {
		return nil, err
	}
	deliveries, err := h.deliveryDTOs(r, sc.OrgID)
	if err != nil {
		return nil, err
	}
	props := gonertia.Props{
		"test":                 test,
		"live":                 live,
		"deliveries":           deliveries,
		"secretsKeyConfigured": h.store.SecretsKeyConfigured(),
		"allowPrivateHosts":    h.allowInsecure(),
	}
	if revealed != nil {
		props["revealedSecret"] = *revealed
		props["revealedMode"] = revealedMode
	}
	return props, nil
}

func (h *SettingsHandler) endpointDTO(r *http.Request, orgID string, livemode bool) (endpointDTO, bool, error) {
	ep, ok, err := h.store.Get(r.Context(), orgID, livemode)
	if err != nil {
		return endpointDTO{}, false, err
	}
	if !ok {
		return endpointDTO{Mode: ModeName(livemode)}, false, nil
	}
	return endpointDTO{
		Mode:     ModeName(livemode),
		URL:      ep.URL,
		Enabled:  ep.Enabled,
		Configured: true,
	}, true, nil
}

func (h *SettingsHandler) deliveryDTOs(r *http.Request, orgID string) ([]deliveryDTO, error) {
	if h.outbox == nil {
		return []deliveryDTO{}, nil
	}
	recs, err := h.outbox.ListByOrg(r.Context(), orgID, "webhook", 25)
	if err != nil {
		return nil, err
	}
	out := make([]deliveryDTO, 0, len(recs))
	for _, rec := range recs {
		out = append(out, toDeliveryDTO(rec))
	}
	return out, nil
}

func (h *SettingsHandler) validation(w http.ResponseWriter, r *http.Request, sc scope.Scope, fields map[string]string) {
	props, err := h.pageProps(r, sc, nil, "")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	r2 := r.Clone(r.Context())
	u := url.URL{Path: settingsPath}
	r2.URL = &u
	r2.RequestURI = settingsPath
	_ = inertia.ValidationError(w, r2, settingsPage, props, fields)
}

func (h *SettingsHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("webhooks settings", "err", err, "path", r.URL.Path)
	inertia.RenderServerErrorErr(w, r, err)
}

func (h *SettingsHandler) record(r *http.Request, orgID, action, mode string, enabled bool, rawURL string) {
	if h.audit == nil {
		return
	}
	meta := map[string]any{"mode": mode}
	if action == audit.ActionWebhookEndpointUpdated {
		meta["enabled"] = enabled
		if host := requestHost(rawURL); host != "" {
			meta["host"] = host
		}
	}
	h.audit.Record(r.Context(), audit.Entry{
		OrgID:      orgID,
		Action:     action,
		EntityType: audit.EntityWebhookEndpoint,
		EntityID:   mode,
		Metadata:   meta,
	})
}

func parseEnabled(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "on", "yes":
		return true
	default:
		v, _ := strconv.ParseBool(raw)
		return v
	}
}

func modeLabel(livemode bool) string {
	if livemode {
		return "modo real"
	}
	return "modo de prueba"
}

func testResultMessage(status int, err error) string {
	if err != nil {
		return "No pudimos conectar: " + RetryableNetMessage(err)
	}
	return "Tu servidor respondió " + strconv.Itoa(status)
}
