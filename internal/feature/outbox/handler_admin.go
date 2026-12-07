package outbox

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/clientip"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/listsort"
	"github.com/Overrid3CL/opencarrito/internal/platform/pagination"
	"github.com/go-chi/chi/v5"
	gonertia "github.com/romsar/gonertia/v2"
)

// AdminHandler sirve la pantalla "Mensajes salientes" del panel de plataforma.
// Sus rutas se montan dentro del grupo /admin (ver Feature.MountAdmin), que ya
// exige rol de plataforma, bloquea la impersonación y aplica CSRF global.
type AdminHandler struct {
	svc *Service
	cfg config.Config
}

func NewAdminHandler(svc *Service, cfg config.Config) *AdminHandler {
	return &AdminHandler{svc: svc, cfg: cfg}
}

// MessageDTO es la fila que ve el operador. NO incluye el cuerpo (puede traer
// datos personales) y el destinatario va enmascarado.
type MessageDTO struct {
	ID            string `json:"id"`
	OrgID         string `json:"orgId"`
	OrgName       string `json:"orgName"`
	Channel       string `json:"channel"`
	Recipient     string `json:"recipient"`
	Subject       string `json:"subject"`
	Status        string `json:"status"`
	Attempts      int    `json:"attempts"`
	NextAttemptAt string `json:"nextAttemptAt"`
	LastError     string `json:"lastError"`
	CreatedAt     string `json:"createdAt"`
	SentAt        string `json:"sentAt"`
	CanRetry      bool   `json:"canRetry"`
}

// ListSortDTO es el orden aplicado ({by:"", dir:""} = por defecto).
type ListSortDTO struct {
	By  string `json:"by"`
	Dir string `json:"dir"`
}

// StatusCountDTO es un contador por estado del encabezado.
type StatusCountDTO struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

// ListDTO es el prop "list" de Admin/Outbox/Index.
type ListDTO struct {
	Items       []MessageDTO     `json:"items"`
	Total       int              `json:"total"`
	Page        int              `json:"page"`
	PageSize    int              `json:"pageSize"`
	Query       string           `json:"query"`
	Status      string           `json:"status"`
	Sort        ListSortDTO      `json:"sort"`
	Counts      []StatusCountDTO `json:"counts"`
	MaxAttempts int              `json:"maxAttempts"`
}

const maxErrorShown = 500

func toDTO(r Record) MessageDTO {
	d := MessageDTO{
		ID: r.ID, OrgID: r.OrgID, OrgName: r.OrgName, Channel: r.Channel,
		Recipient: MaskRecipient(r.Recipient), Subject: r.Subject, Status: string(r.Status),
		Attempts: r.Attempts, LastError: truncate(r.LastError, maxErrorShown),
		CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339), CanRetry: r.Status.Retryable(),
	}
	if r.Status == StatusPending {
		d.NextAttemptAt = r.NextAttemptAt.UTC().Format(time.RFC3339)
	}
	if r.SentAt != nil {
		d.SentAt = r.SentAt.UTC().Format(time.RFC3339)
	}
	return d
}

// Index lista los mensajes con filtro por estado, orden y paginación.
func (h *AdminHandler) Index(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	status := strings.TrimSpace(q.Get("status"))
	if status != "" && !Status(status).Valid() {
		status = ""
	}
	f := ListFilter{
		Status:   status,
		Page:     pagination.ParsePage(q.Get("page")),
		PageSize: pagination.ParsePageSize(q.Get("page_size")),
		Sort:     strings.TrimSpace(q.Get("sort")),
		SortDir:  q.Get("dir"),
	}
	items, total, err := h.svc.List(r.Context(), f)
	if err != nil {
		slog.Error("outbox admin: list", "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	counts, err := h.svc.CountByStatus(r.Context())
	if err != nil {
		slog.Error("outbox admin: counts", "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	dto := ListDTO{
		Items: make([]MessageDTO, 0, len(items)), Total: total, Page: f.Page, PageSize: f.PageSize,
		Status: status, MaxAttempts: h.cfg.Outbox.MaxAttempts,
	}
	if SortSpec.Valid(f.Sort) {
		dto.Sort = ListSortDTO{By: f.Sort, Dir: listsort.NormalizeDir(f.SortDir)}
	}
	for _, rec := range items {
		dto.Items = append(dto.Items, toDTO(rec))
	}
	for _, st := range AllStatuses() {
		dto.Counts = append(dto.Counts, StatusCountDTO{Status: string(st), Count: counts[st]})
	}
	_ = inertia.Render(w, r, "Admin/Outbox/Index", gonertia.Props{"list": dto})
}

// Retry reencola un mensaje failed o dead. Lleva CSRF (middleware global) y se
// audita en la organización dueña del mensaje.
func (h *AdminHandler) Retry(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u, _ := authctx.UserFromContext(r.Context())
	err := h.svc.Retry(r.Context(), Actor{ID: u.ID, Email: u.Email, IP: clientip.From(r)}, id)
	back := listURL(r)
	switch {
	case err == nil:
		inertia.SetFlash(w, h.cfg, flash.Success, "Mensaje reencolado", "Se enviará en la próxima pasada del worker.")
	case errors.Is(err, ErrNotFound):
		inertia.RenderNotFound(w, r)
		return
	case errors.Is(err, ErrNotRetryable):
		inertia.SetFlash(w, h.cfg, flash.Danger, "No se pudo reintentar", "Solo se pueden reintentar mensajes fallidos o muertos.")
	default:
		slog.Error("outbox admin: retry", "id", id, "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	inertia.Redirect(w, r, back)
}

// listURL reconstruye el listado (filtro y página) desde el formulario, con
// valores validados: nunca se redirige a una URL arbitraria.
func listURL(r *http.Request) string {
	v := url.Values{}
	if st := strings.TrimSpace(r.FormValue("status")); Status(st).Valid() {
		v.Set("status", st)
	}
	if p := pagination.ParsePage(r.FormValue("page")); p > 1 {
		v.Set("page", strconv.Itoa(p))
	}
	if enc := v.Encode(); enc != "" {
		return "/admin/outbox?" + enc
	}
	return "/admin/outbox"
}
