package apikey

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	gonertia "github.com/romsar/gonertia/v2"
)

const settingsPath = "/settings/api-keys"

// Handler serves Configuración → API keys (owner/admin only, enforced in routes
// and again in the service).
type Handler struct {
	svc *Service
	cfg config.Config
}

func NewHandler(svc *Service, cfg config.Config) *Handler {
	return &Handler{svc: svc, cfg: cfg}
}

func (h *Handler) pageProps(r *http.Request, created *CreatedKeyDTO) (gonertia.Props, error) {
	keys, err := h.svc.List(r.Context())
	if err != nil {
		return nil, err
	}
	props := gonertia.Props{
		"apiKeys": toKeyDTOs(keys, time.Now()),
		"specUrl": "/api/v1/openapi.yaml",
	}
	if created != nil {
		props["createdKey"] = created
	}
	return props, nil
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		inertia.RenderForbidden(w, r, "Solo propietarios y administradores pueden gestionar las API keys.")
	case errors.Is(err, ErrNotFound):
		inertia.RenderNotFound(w, r)
	case errors.Is(err, ErrOrgRequired), errors.Is(err, ErrUnauthorized):
		inertia.RenderForbidden(w, r, "")
	default:
		slog.Error("api keys settings", "err", err, "path", r.URL.Path)
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// Index lists the organization's keys.
func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	props, err := h.pageProps(r, nil)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	_ = inertia.Render(w, r, "Settings/ApiKeys/Index", props)
}

// Create issues a key and re-renders the page with the plaintext, which is shown
// once: it is not persisted, flashed nor redirected (a redirect would need to
// carry it through a cookie or the session).
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	in := CreateInput{
		Name:  r.FormValue("name"),
		Scope: strings.TrimSpace(r.FormValue("scope")),
	}
	if raw := strings.TrimSpace(r.FormValue("expires_at")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			h.validation(w, r, map[string]string{"expires_at": "La fecha de expiración no es válida."})
			return
		}
		in.ExpiresAt = &t
	}
	created, err := h.svc.Create(r.Context(), in)
	if err != nil {
		if fields := ValidationFieldErrors(err); fields != nil {
			h.validation(w, r, fields)
			return
		}
		h.fail(w, r, err)
		return
	}
	dto := toCreatedDTO(created, time.Now())
	props, err := h.pageProps(r, &dto)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	_ = inertia.Render(w, r, "Settings/ApiKeys/Index", props)
}

func (h *Handler) validation(w http.ResponseWriter, r *http.Request, fields map[string]string) {
	props, err := h.pageProps(r, nil)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	_ = inertia.ValidationError(w, r, "Settings/ApiKeys/Index", props, fields)
}

// Revoke disables a key.
func (h *Handler) Revoke(w http.ResponseWriter, r *http.Request) {
	id := chiParam(r, "id")
	if err := h.svc.Revoke(r.Context(), id); err != nil {
		h.fail(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "API key revocada", "La clave dejó de funcionar de inmediato.")
	inertia.Redirect(w, r, settingsPath, http.StatusSeeOther)
}

// ValidationFieldErrors maps domain errors to form field keys.
func ValidationFieldErrors(err error) map[string]string {
	switch {
	case errors.Is(err, ErrInvalidName):
		return map[string]string{"name": "Ingresa un nombre de hasta 80 caracteres."}
	case errors.Is(err, ErrInvalidScope):
		return map[string]string{"scope": "Selecciona un alcance válido."}
	case errors.Is(err, ErrInvalidExpiry):
		return map[string]string{"expires_at": "La expiración debe ser una fecha futura."}
	}
	return nil
}
