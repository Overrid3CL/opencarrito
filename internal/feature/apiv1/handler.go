package apiv1

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/go-chi/chi/v5"
)

const (
	defaultPerPage = 25
	maxPerPage     = 100
)

// Handler serves /api/v1. It reuses client.Service for every business rule; the
// request context (organization, actor) is injected by the apikey middleware.
// CatalogService es la parte del catálogo que usa esta API.
type CatalogService interface {
	Sync(ctx context.Context, sc scope.Scope, products []catalog.Product) (catalog.SyncResult, error)
	List(ctx context.Context, orgID string, includeArchived bool) ([]catalog.Product, error)
}

type Handler struct {
	clients *client.Service
	catalog CatalogService
}

func NewHandler(clients *client.Service, catalog CatalogService) *Handler {
	return &Handler{clients: clients, catalog: catalog}
}

// Me returns the organization and key behind the credential.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	p, ok := apikey.PrincipalFromContext(r.Context())
	if !ok {
		httpx.WriteAPIError(w, r, http.StatusUnauthorized, "missing_api_key", "Falta la API key.")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dataResponse[meResource]{Data: toMe(p)})
}

// ListClients lists active clients with search and pagination.
func (h *Handler) ListClients(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fields := map[string]string{}
	page, perPage := 1, defaultPerPage
	if raw := q.Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100000 {
			fields["page"] = "Debe ser un entero entre 1 y 100000."
		} else {
			page = n
		}
	}
	if raw := q.Get("per_page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxPerPage {
			fields["per_page"] = "Debe ser un entero entre 1 y 100."
		} else {
			perPage = n
		}
	}
	typ := q.Get("type")
	if typ != "" && typ != client.ClientTypePersona && typ != client.ClientTypeEmpresa {
		fields["type"] = "Debe ser persona_natural o empresa."
	}
	if len(fields) > 0 {
		httpx.WriteAPIValidationError(w, r, fields)
		return
	}
	items, total, err := h.clients.List(r.Context(), client.Filter{
		Query: q.Get("q"), Type: typ, Page: page, PageSize: perPage,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]clientSummary, len(items))
	for i, it := range items {
		out[i] = toSummary(it)
	}
	pages := (total + perPage - 1) / perPage
	httpx.WriteJSON(w, http.StatusOK, listResponse{
		Data: out, Meta: listMeta{Page: page, PerPage: perPage, Total: total, TotalPages: pages},
	})
}

// GetClient returns one client (active or archived).
func (h *Handler) GetClient(w http.ResponseWriter, r *http.Request) {
	d, err := h.clients.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dataResponse[clientResource]{Data: toResource(d)})
}

// CreateClient creates a client (scope read_write).
func (h *Handler) CreateClient(w http.ResponseWriter, r *http.Request) {
	var body clientBody
	if err := decodeBody(w, r, &body); err != nil {
		h.failBody(w, r, err)
		return
	}
	in := client.BundleInput{CustomData: "{}"}
	applyBody(&in, nil, body)
	d, err := h.clients.Create(r.Context(), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/clients/"+d.Client.ID)
	httpx.WriteJSON(w, http.StatusCreated, dataResponse[clientResource]{Data: toResource(d)})
}

// UpdateClient applies a partial update (scope read_write): omitted fields keep
// their stored value. locations/contacts, when sent, replace the whole list.
func (h *Handler) UpdateClient(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body clientBody
	if err := decodeBody(w, r, &body); err != nil {
		h.failBody(w, r, err)
		return
	}
	existing, err := h.clients.Get(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	in := client.BundleFromDetail(existing)
	applyBody(&in, &existing, body)
	d, err := h.clients.Update(r.Context(), id, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dataResponse[clientResource]{Data: toResource(d)})
}

// ArchiveClient archives a client (idempotent, scope read_write).
func (h *Handler) ArchiveClient(w http.ResponseWriter, r *http.Request) {
	h.setArchived(w, r, true)
}

// RestoreClient restores an archived client (idempotent, scope read_write).
func (h *Handler) RestoreClient(w http.ResponseWriter, r *http.Request) {
	h.setArchived(w, r, false)
}

func (h *Handler) setArchived(w http.ResponseWriter, r *http.Request, archive bool) {
	id := chi.URLParam(r, "id")
	var err error
	if archive {
		err = h.clients.Archive(r.Context(), id)
	} else {
		err = h.clients.Restore(r.Context(), id)
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	d, err := h.clients.Get(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dataResponse[clientResource]{Data: toResource(d)})
}

func (h *Handler) failBody(w http.ResponseWriter, r *http.Request, err error) {
	var be *bodyError
	if errors.As(err, &be) {
		httpx.WriteAPIError(w, r, be.status, be.code, be.message)
		return
	}
	httpx.WriteAPIInternalError(w, r)
}

// apiFieldNames maps the field keys of client.ValidationFieldErrors to API names.
var apiFieldNames = map[string]string{
	"client_type":           "type",
	"primary_country":       "address.country",
	"primary_contact_email": "primary_contact.email",
	"_contact":              "primary_contact",
	"_error":                "references",
}

// fail maps domain errors to the standard error envelope.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, client.ErrNotFound):
		httpx.WriteAPINotFound(w, r)
		return
	case errors.Is(err, client.ErrArchived):
		httpx.WriteAPIError(w, r, http.StatusConflict, "client_archived", "El cliente está archivado; restáuralo antes de editarlo.")
		return
	case errors.Is(err, client.ErrUnauthorized), errors.Is(err, client.ErrOrgRequired):
		httpx.WriteAPIError(w, r, http.StatusUnauthorized, "invalid_api_key", "API key inválida.")
		return
	}
	if fields := client.ValidationFieldErrors(err); fields != nil {
		out := make(map[string]string, len(fields))
		for k, v := range fields {
			if name, ok := apiFieldNames[k]; ok {
				k = name
			}
			out[k] = v
		}
		httpx.WriteAPIValidationError(w, r, out)
		return
	}
	slog.Error("api v1", "err", err, "path", r.URL.Path, "method", r.Method)
	httpx.WriteAPIInternalError(w, r)
}
