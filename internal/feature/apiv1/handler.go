package apiv1

import (
	"context"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// CatalogService es la parte del catálogo que usa esta API.
type CatalogService interface {
	Sync(ctx context.Context, sc scope.Scope, products []catalog.Product) (catalog.SyncResult, error)
	List(ctx context.Context, orgID string, includeArchived bool) ([]catalog.Product, error)
}

// Handler serves /api/v1. The request context (organization, actor) is injected
// by the apikey middleware.
type Handler struct {
	catalog CatalogService
}

func NewHandler(catalog CatalogService) *Handler {
	return &Handler{catalog: catalog}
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
