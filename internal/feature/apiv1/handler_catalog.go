package apiv1

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type catalogResource struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Price       amount.Minor     `json:"price"`
	Currency    string           `json:"currency"`
	URL         string           `json:"url"`
	ImageURL    string           `json:"image_url"`
	Description string           `json:"description"`
	MaxQuantity *int             `json:"max_quantity"`
	WeightGrams int              `json:"weight_grams"`
	Options     []catalog.Option `json:"options"`
	ArchivedAt  *string          `json:"archived_at"`
	UpdatedAt   string           `json:"updated_at"`
}

type catalogListResponse struct {
	Data  []catalogResource `json:"data"`
	Total int               `json:"total"`
}

type catalogSyncData struct {
	Created   int `json:"created"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Archived  int `json:"archived"`
	Total     int `json:"total"`
}

// GetCatalog devuelve el catálogo de la organización de la API key.
func (h *Handler) GetCatalog(w http.ResponseWriter, r *http.Request) {
	if h.catalog == nil {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		httpx.WriteAPIError(w, r, http.StatusUnauthorized, "missing_api_key", "Falta la API key.")
		return
	}
	include := r.URL.Query().Get("include_archived") == "true"
	products, err := h.catalog.List(r.Context(), sc.OrgID, include)
	if err != nil {
		slog.Error("api catalog list", "err", err)
		httpx.WriteAPIInternalError(w, r)
		return
	}
	data := make([]catalogResource, 0, len(products))
	for _, p := range products {
		data = append(data, toCatalogResource(p))
	}
	httpx.WriteJSON(w, http.StatusOK, catalogListResponse{Data: data, Total: len(data)})
}

// PutCatalog reemplaza el catálogo activo. Exige alcance read_write.
func (h *Handler) PutCatalog(w http.ResponseWriter, r *http.Request) {
	if h.catalog == nil {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	products, err := parseCatalog(w, r)
	if err != nil {
		writeCatalogParseError(w, r, err)
		return
	}
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		httpx.WriteAPIError(w, r, http.StatusUnauthorized, "missing_api_key", "Falta la API key.")
		return
	}
	result, err := h.catalog.Sync(r.Context(), sc, products)
	if err != nil {
		slog.Error("api catalog sync", "err", err)
		httpx.WriteAPIInternalError(w, r)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dataResponse[catalogSyncData]{Data: catalogSyncData{
		Created: result.Created, Updated: result.Updated, Unchanged: result.Unchanged,
		Archived: result.Archived, Total: result.Total,
	}})
}

func writeCatalogParseError(w http.ResponseWriter, r *http.Request, err error) {
	var fields *validationError
	if errors.As(err, &fields) {
		httpx.WriteAPIValidationError(w, r, fields.Fields)
		return
	}
	var be *bodyError
	if errors.As(err, &be) {
		httpx.WriteAPIError(w, r, be.status, be.code, be.message)
		return
	}
	httpx.WriteAPIBadRequest(w, r, "JSON inválido.")
}

func toCatalogResource(p catalog.Product) catalogResource {
	res := catalogResource{
		ID: p.ID, Name: p.Name, Price: p.Price, Currency: "CLP",
		URL: p.URL, ImageURL: p.ImageURL, Description: p.Description,
		MaxQuantity: p.MaxQuantity, WeightGrams: p.WeightGrams, Options: p.Options, UpdatedAt: p.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if res.Options == nil {
		res.Options = []catalog.Option{}
	}
	if p.ArchivedAt != nil {
		s := p.ArchivedAt.UTC().Format(time.RFC3339)
		res.ArchivedAt = &s
	}
	return res
}
