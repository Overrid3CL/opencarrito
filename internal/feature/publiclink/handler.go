package publiclink

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	plink "github.com/Overrid3CL/opencarrito/internal/platform/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
	gonertia "github.com/romsar/gonertia/v2"
)

// maxBodyBytes bounds the JSON bodies of the management endpoints.
const maxBodyBytes = 4 << 10

// Handler serves the public view (GET /p/{token}) and the JSON management
// endpoints used by the "Compartir" dialogs (/public-links).
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// ---- public view ----------------------------------------------------------

// Show resolves /p/{token}. Every dead link answers the same 404 page; the
// response headers (no Referer, no indexing, no cache) are set before anything
// else so they also cover the failure paths.
func (h *Handler) Show(w http.ResponseWriter, r *http.Request) {
	plink.SetResponseHeaders(w)
	page, err := h.svc.Resolve(r.Context(), chi.URLParam(r, "token"))
	if errors.Is(err, ErrUnavailable) {
		w.WriteHeader(http.StatusNotFound)
		_ = inertia.Render(w, r, "PublicLink/Unavailable", gonertia.Props{})
		return
	}
	if err != nil {
		slog.Error("public link resolve", "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_ = inertia.Render(w, r, page.Component, gonertia.Props(page.Props))
}

// ---- management (authenticated, JSON) --------------------------------------

type linkDTO struct {
	ID            string  `json:"id"`
	ResourceType  string  `json:"resourceType"`
	ResourceID    string  `json:"resourceId"`
	CreatedAt     string  `json:"createdAt"`
	ExpiresAt     string  `json:"expiresAt"`
	LastUsedAt    *string `json:"lastUsedAt"`
	UseCount      int     `json:"useCount"`
	CreatedByName string  `json:"createdByName"`
}

type durationDTO struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type listResponse struct {
	Links           []linkDTO     `json:"links"`
	Durations       []durationDTO `json:"durations"`
	DefaultDuration string        `json:"defaultDuration"`
}

type createRequest struct {
	ResourceType string `json:"resourceType"`
	ResourceID   string `json:"resourceId"`
	Duration     string `json:"duration"`
}

type createResponse struct {
	Link linkDTO `json:"link"`
	// URL carries the raw token: it is shown ONCE, never persisted nor listed.
	URL string `json:"url"`
}

func toLinkDTO(l Link) linkDTO {
	d := linkDTO{
		ID: l.ID, ResourceType: l.ResourceType, ResourceID: l.ResourceID,
		CreatedAt: l.CreatedAt.UTC().Format(time.RFC3339), ExpiresAt: l.ExpiresAt.UTC().Format(time.RFC3339),
		UseCount: l.UseCount, CreatedByName: l.CreatedByName,
	}
	if l.LastUsedAt != nil {
		s := l.LastUsedAt.UTC().Format(time.RFC3339)
		d.LastUsedAt = &s
	}
	return d
}

// List answers GET /public-links?type=&id= with the live links of one resource
// plus the duration options the creator may pick.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	links, err := h.svc.ListForResource(r.Context(), r.URL.Query().Get("type"), r.URL.Query().Get("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := listResponse{Links: make([]linkDTO, 0, len(links)), DefaultDuration: DefaultDuration(h.svc.MaxDays())}
	for _, l := range links {
		out.Links = append(out.Links, toLinkDTO(l))
	}
	for _, o := range DurationOptions(h.svc.MaxDays()) {
		out.Durations = append(out.Durations, durationDTO{Value: o.Key, Label: o.Label})
	}
	writeJSON(w, http.StatusOK, out)
}

// Create answers POST /public-links. The raw URL is only in this response.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	// The global httpx.FormMiddleware has already consumed a JSON body into
	// r.Form by the time the request gets here, so decoding r.Body again would
	// always see an empty body. EnsureForm is a no-op in that case and parses
	// the JSON itself when the handler is mounted without the middleware.
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := httpx.EnsureForm(r); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "La solicitud no es válida.")
		return
	}
	req := createRequest{
		ResourceType: r.PostFormValue("resourceType"),
		ResourceID:   r.PostFormValue("resourceId"),
		Duration:     r.PostFormValue("duration"),
	}
	created, err := h.svc.Create(r.Context(), CreateInput{
		ResourceType: req.ResourceType, ResourceID: req.ResourceID, Duration: req.Duration,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, createResponse{Link: toLinkDTO(created.Link), URL: created.URL})
}

// Revoke answers POST /public-links/{id}/revoke.
func (h *Handler) Revoke(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Revoke(r.Context(), chi.URLParam(r, "id")); err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "No tienes permiso para administrar enlaces públicos.")
	case errors.Is(err, scope.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "unauthorized", "Inicia sesión para continuar.")
	case errors.Is(err, scope.ErrNoActiveOrg):
		writeError(w, http.StatusForbidden, "organization_required", "Selecciona una organización.")
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No encontramos el recurso.")
	case errors.Is(err, ErrUnknownResourceType):
		writeError(w, http.StatusBadRequest, "unknown_resource_type", "Este recurso no se puede compartir.")
	case errors.Is(err, ErrInvalidDuration):
		writeError(w, http.StatusUnprocessableEntity, "invalid_duration", "Elige una duración válida.")
	case errors.Is(err, ErrTooManyLinks):
		writeError(w, http.StatusConflict, "too_many_links", "Ya hay demasiados enlaces activos. Revoca alguno antes de crear otro.")
	default:
		slog.Error("public links", "err", err, "method", r.Method)
		writeError(w, http.StatusInternalServerError, "internal", "No pudimos completar la acción.")
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	// The create response carries a credential and the list is per organization:
	// nothing here may live in an intermediary cache or the back/forward cache.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("public links: encode response", "err", err)
	}
}
