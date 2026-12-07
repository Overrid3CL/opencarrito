package home

import (
	"errors"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	gonertia "github.com/romsar/gonertia/v2"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	sc, err := scope.RequireOrg(r.Context())
	if err != nil {
		if errors.Is(err, scope.ErrNoActiveOrg) {
			http.Redirect(w, r, "/onboarding/organization", http.StatusSeeOther)
			return
		}
		inertia.RenderServerErrorErr(w, r, err)
		return
	}

	member, _ := orgctx.OrgMemberFromContext(r.Context())
	orgName := member.OrgName
	if orgName == "" {
		orgName = "Tu organización"
	}

	dashboard, err := h.svc.Dashboard(r.Context(), sc, orgName)
	if err != nil {
		inertia.RenderServerErrorErr(w, r, err)
		return
	}

	_ = inertia.Render(w, r, "Home/Index", gonertia.Props{
		"dashboard": dashboard,
	})
}
