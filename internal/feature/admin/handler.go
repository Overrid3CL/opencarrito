package admin

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/clientip"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/listsort"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/pagination"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/go-chi/chi/v5"
	gonertia "github.com/romsar/gonertia/v2"
)

// Sessions is the part of *session.Store used by the admin area.
type Sessions interface {
	Get(r *http.Request) (session.Record, bool)
	RevokeAllForUser(ctx context.Context, userID string) error
	StartImpersonation(w http.ResponseWriter, r *http.Request, admin session.Record, targetUserID string, ttl time.Duration) (session.Record, error)
	StopImpersonation(w http.ResponseWriter, r *http.Request) (session.Record, bool, error)
}

type Handler struct {
	svc  *Service
	sess Sessions
	cfg  config.Config
}

func NewHandler(svc *Service, sess Sessions, cfg config.Config) *Handler {
	return &Handler{svc: svc, sess: sess, cfg: cfg}
}

func (h *Handler) actor(r *http.Request) Actor {
	u, _ := authctx.UserFromContext(r.Context())
	return Actor{ID: u.ID, Email: u.Email, IP: clientip.From(r)}
}

// RequireCurrentPlatformAdmin re-checks users.role in the database on every
// request. The resolver behind authctx caches users for minutes, so relying on
// it alone would let a just-revoked operator keep using the panel.
func (h *Handler) RequireCurrentPlatformAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := authctx.UserFromContext(r.Context())
		if !ok || u.ID == "" {
			inertia.RenderForbidden(w, r, forbiddenMessage)
			return
		}
		isAdmin, err := h.svc.IsPlatformAdmin(r.Context(), u.ID)
		if err != nil {
			slog.Error("admin: role check failed", "err", err)
			inertia.RenderServerErrorErr(w, r, err)
			return
		}
		if !isAdmin {
			inertia.RenderForbidden(w, r, forbiddenMessage)
			return
		}
		next.ServeHTTP(w, r)
	})
}

const forbiddenMessage = "No tienes permisos para acceder a esta sección."

func parseFilter(r *http.Request) ListFilter {
	q := r.URL.Query()
	return ListFilter{
		Query:    strings.TrimSpace(q.Get("q")),
		Page:     pagination.ParsePage(q.Get("page")),
		PageSize: pagination.ParsePageSize(q.Get("page_size")),
		Sort:     strings.TrimSpace(q.Get("sort")),
		SortDir:  q.Get("dir"),
	}
}

// appliedSort devuelve el orden que el repositorio aplicará según su lista
// blanca: una clave desconocida cae al orden por defecto y la cabecera no
// marca una columna que no se ordenó.
func appliedSort(spec listsort.Spec, f ListFilter) ListSortDTO {
	if !spec.Valid(f.Sort) {
		return ListSortDTO{}
	}
	return ListSortDTO{By: f.Sort, Dir: listsort.NormalizeDir(f.SortDir)}
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	ov, err := h.svc.Overview(r.Context())
	if err != nil {
		slog.Error("admin: overview", "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	viewer := h.actor(r)
	_ = inertia.Render(w, r, "Admin/Index", gonertia.Props{
		"overview": toOverviewDTO(ov, viewer.ID, time.Now().UTC()),
	})
}

func (h *Handler) Organizations(w http.ResponseWriter, r *http.Request) {
	f := parseFilter(r)
	items, total, err := h.svc.ListOrganizations(r.Context(), f)
	if err != nil {
		slog.Error("admin: list organizations", "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_ = inertia.Render(w, r, "Admin/Organizations/Index", gonertia.Props{
		"list": OrgListPageDTO{
			Items: toOrgListDTOs(items), Total: total, Page: f.Page, PageSize: f.PageSize,
			Query: f.Query, Sort: appliedSort(orgSortSpec, f),
		},
	})
}

func (h *Handler) Organization(w http.ResponseWriter, r *http.Request) {
	d, err := h.svc.GetOrganization(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			inertia.RenderNotFound(w, r)
			return
		}
		slog.Error("admin: get organization", "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	dto := toOrgDetailDTO(d, h.actor(r).ID)
	// Subscription feature removed - no org actions or plans
	_ = inertia.Render(w, r, "Admin/Organizations/Show", gonertia.Props{
		"organization": dto,
	})
}

func (h *Handler) Users(w http.ResponseWriter, r *http.Request) {
	f := parseFilter(r)
	items, total, err := h.svc.ListUsers(r.Context(), f)
	if err != nil {
		slog.Error("admin: list users", "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	_ = inertia.Render(w, r, "Admin/Users/Index", gonertia.Props{
		"list": UserListPageDTO{
			Items: toUserListDTOs(items, h.actor(r).ID, time.Now().UTC()), Total: total,
			Page: f.Page, PageSize: f.PageSize, Query: f.Query, Sort: appliedSort(userSortSpec, f),
		},
	})
}

func (h *Handler) UnlockUser(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.UnlockUser(r.Context(), h.actor(r), chi.URLParam(r, "id")); err != nil {
		h.actionError(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Cuenta desbloqueada", "El usuario ya puede iniciar sesión.")
	inertia.Redirect(w, r, "/admin/users")
}

func (h *Handler) RevokeUserSessions(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.RevokeUserSessions(r.Context(), h.actor(r), chi.URLParam(r, "id"), h.sess.RevokeAllForUser); err != nil {
		h.actionError(w, r, err)
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Sesiones revocadas", "Se cerraron todas las sesiones del usuario.")
	inertia.Redirect(w, r, "/admin/users")
}

func (h *Handler) actionError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNotFound) {
		inertia.RenderNotFound(w, r)
		return
	}
	slog.Error("admin: action failed", "err", err)
	inertia.RenderServerErrorErr(w, r, err)
}

// Impersonate starts a support session as the target user ("Entrar como este
// usuario"). Freshness of the admin session is enforced by the route
// middleware; target rules (not self, not another platform admin) by the service.
func (h *Handler) Impersonate(w http.ResponseWriter, r *http.Request) {
	actor := h.actor(r)
	target, err := h.svc.AuthorizeImpersonation(r.Context(), actor, chi.URLParam(r, "id"))
	switch {
	case errors.Is(err, ErrSelfImpersonation):
		inertia.RenderForbidden(w, r, "No puedes entrar como tu propio usuario.")
		return
	case errors.Is(err, ErrTargetIsPlatformAdmin):
		inertia.RenderForbidden(w, r, "No se puede entrar como otro administrador de la plataforma.")
		return
	case err != nil:
		h.actionError(w, r, err)
		return
	}
	adminRec, ok := h.sess.Get(r)
	if !ok || adminRec.ImpersonatorID != "" {
		inertia.RenderForbidden(w, r, forbiddenMessage)
		return
	}
	if _, err := h.sess.StartImpersonation(w, r, adminRec, target.ID, ImpersonationTTL); err != nil {
		slog.Error("admin: start impersonation", "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	h.svc.ImpersonationStarted(r.Context(), actor, target)
	// The admin's active-org cookie is meaningless for the target user.
	orgcookie.Clear(w, h.cfg.CookiesSecure())
	inertia.Redirect(w, r, "/")
}

// StopImpersonation ends the current support session and returns the admin to
// their own session (or to /login when it no longer exists).
func (h *Handler) StopImpersonation(w http.ResponseWriter, r *http.Request) {
	cur, ok := h.sess.Get(r)
	if !ok || cur.ImpersonatorID == "" {
		inertia.Redirect(w, r, "/")
		return
	}
	ended, restored, err := h.sess.StopImpersonation(w, r)
	if err != nil {
		inertia.Redirect(w, r, "/login")
		return
	}
	admin, err := h.svc.User(r.Context(), ended.ImpersonatorID)
	if err != nil {
		admin = UserBrief{ID: ended.ImpersonatorID}
	}
	h.svc.ImpersonationEnded(r.Context(), Actor{ID: admin.ID, Email: admin.Email, IP: clientip.From(r)}, ended.UserID)
	orgcookie.Clear(w, h.cfg.CookiesSecure())
	if !restored {
		inertia.Redirect(w, r, "/login")
		return
	}
	inertia.SetFlash(w, h.cfg, flash.Success, "Volviste a tu sesión", "Terminó la vista como otro usuario.")
	inertia.Redirect(w, r, "/admin/users")
}
