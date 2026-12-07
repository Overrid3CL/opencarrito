package organization

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	gonertia "github.com/romsar/gonertia/v2"
)

// sameOriginPath returns a safe same-origin relative path from a Referer-style
// URL, falling back to def for cross-origin, absolute or malformed values so a
// redirect cannot be steered off-site (AC-07).
func sameOriginPath(ref string, r *http.Request, def string) string {
	if ref == "" {
		return def
	}
	u, err := url.Parse(ref)
	if err != nil {
		return def
	}
	if u.Host != "" && u.Host != r.Host {
		return def
	}
	p := u.Path
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
		return def
	}
	if u.RawQuery != "" {
		p += "?" + u.RawQuery
	}
	return p
}

type Handler struct {
	svc *Service
	cfg config.Config
}

func NewHandler(svc *Service, cfg config.Config, deps HandlerDeps) *Handler {
	return &Handler{svc: svc, cfg: cfg}
}

// HandlerDeps wires optional cross-feature dependencies into the organization handler.
type HandlerDeps struct{}

func (h *Handler) secret() []byte { return []byte(h.cfg.Session.Secret) }

func (h *Handler) ShowOnboardingOrganization(w http.ResponseWriter, r *http.Request) {
	user, _ := authctx.UserFromContext(r.Context())
	orgs, err := h.svc.ListOrgsByUser(r.Context(), user.ID)
	if err != nil {
		slog.Error("onboarding list orgs", "err", err, "user", user.ID)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if len(orgs) > 0 {
		inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
		return
	}
	if err := inertia.Render(w, r, "Onboarding/CreateOrganization", onboardingProps("", industry.Default)); err != nil {
		slog.Error("onboarding render", "err", err, "user", user.ID)
		inertia.RenderServerErrorErr(w, r, err)
	}
}

// onboardingProps are the props of the create-organization page: the name and
// the preselected industry (repeated when the page repaints after an error) plus
// the registered industries for the selector.
func onboardingProps(name, industryCode string) gonertia.Props {
	return gonertia.Props{
		"name":         name,
		"industryCode": industryCode,
		"industries":   IndustryOptions(),
	}
}

func (h *Handler) CreateOnboardingOrganization(w http.ResponseWriter, r *http.Request) {
	user, _ := authctx.UserFromContext(r.Context())
	orgs, err := h.svc.ListOrgsByUser(r.Context(), user.ID)
	if err != nil {
		slog.Error("onboarding create list orgs", "err", err, "user", user.ID)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	if len(orgs) > 0 {
		inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
		return
	}
	name := r.FormValue("name")
	industryCode := strings.TrimSpace(r.FormValue("industry_code"))
	org, err := h.svc.CreateOrg(r.Context(), name, industryCode, user.ID)
	if err != nil {
		field := "name"
		if errors.Is(err, ErrInvalidIndustry) {
			field = "industry_code"
		}
		// Repaint with what the user picked so a failed submit keeps the choice.
		_ = inertia.ValidationError(w, r, "Onboarding/CreateOrganization",
			onboardingProps(name, industry.Get(industryCode).Code),
			map[string]string{field: err.Error()})
		return
	}
	orgcookie.Set(w, org.ID, h.secret(), h.cfg.CookiesSecure())
	inertia.SetFlash(w, h.cfg, flash.Success, "Espacio de trabajo creado", "La nueva organización está lista para usar.")
	slog.Info("onboarding org created", "org", org.ID, "user", user.ID)
	inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
}

func (h *Handler) SwitchActiveOrg(w http.ResponseWriter, r *http.Request) {
	user, _ := authctx.UserFromContext(r.Context())
	orgID := r.FormValue("org_id")
	if orgID == "" {
		orgcookie.Clear(w, h.cfg.CookiesSecure())
		inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
		return
	}
	if _, err := h.svc.repo.ResolveMember(r.Context(), user.ID, orgID); err != nil {
		inertia.SetFlash(w, h.cfg, flash.Danger, "Sin acceso", "No tienes permiso para unirte a esa organización.")
		inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
		return
	}
	orgcookie.Set(w, orgID, h.secret(), h.cfg.CookiesSecure())
	inertia.Redirect(w, r, sameOriginPath(r.Referer(), r, "/clients"), http.StatusSeeOther)
}

func (h *Handler) ShowAcceptInvitation(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		inertia.RenderNotFound(w, r)
		return
	}
	inv, err := h.svc.FindInvitationByToken(r.Context(), token)
	if err != nil {
		inertia.RenderNotFound(w, r)
		return
	}
	_ = inertia.Render(w, r, "Orgs/AcceptInvite", gonertia.Props{
		"orgName": inv.OrgName, "role": inv.Role, "token": token,
	})
}

func (h *Handler) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	user, _ := authctx.UserFromContext(r.Context())
	token := r.FormValue("token")
	org, err := h.svc.AcceptInvitation(r.Context(), token, user.ID, user.Email)
	if err != nil {
		inv, _ := h.svc.FindInvitationByToken(r.Context(), token)
		_ = inertia.ValidationError(w, r, "Orgs/AcceptInvite", gonertia.Props{
			"orgName": inv.OrgName, "role": inv.Role, "token": token,
		}, map[string]string{"token": err.Error()})
		return
	}
	orgcookie.Set(w, org.ID, h.secret(), h.cfg.CookiesSecure())
	inertia.SetFlash(w, h.cfg, flash.Success, "¡Bienvenido!", "Te has unido a "+org.Name+".")
	inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
}
