package catalog

import (
	"net/http"
	"strconv"

	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

const pageComponent = "Catalog/Index"

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Index muestra el catálogo, solo lectura.
func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	q := r.URL.Query()
	page := 1
	if raw := q.Get("page"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			page = n
		}
	}
	out, err := h.svc.Search(r.Context(), sc.OrgID, q.Get("q"), q.Get("status"), page)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if err := inertia.Render(w, r, pageComponent, map[string]any{"list": toPageDTO(out)}); err != nil {
		inertia.RenderServerErrorErr(w, r, err)
	}
}
