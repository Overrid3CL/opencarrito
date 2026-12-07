package auditlog

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	_ "time/tzdata" // zona America/Santiago disponible aunque la imagen no traiga tzdata

	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/pagination"
	gonertia "github.com/romsar/gonertia/v2"
)

// ExportMaxRows es el tope de filas de una exportación CSV.
const ExportMaxRows = 10000

// tenantZone es la zona horaria con la que se interpretan las fechas del filtro y
// se muestran las del CSV (igual que el resto de la UI).
const tenantZone = "America/Santiago"

// OrgLookup resuelve la organización activa para las props de Configuración.
type OrgLookup interface {
	GetOrgByID(ctx context.Context, id string) (organization.Organization, error)
}

// Handler sirve Configuración -> Auditoría.
type Handler struct {
	rec    *audit.Recorder
	orgSvc OrgLookup
	cfg    config.Config
	loc    *time.Location
}

func NewHandler(rec *audit.Recorder, cfg config.Config) *Handler {
	loc, err := time.LoadLocation(tenantZone)
	if err != nil {
		loc = time.UTC
	}
	return &Handler{rec: rec, cfg: cfg, loc: loc}
}

// SetOrgService entrega el servicio de organizaciones (props `org` de Configuración).
func (h *Handler) SetOrgService(o OrgLookup) { h.orgSvc = o }

// query son los filtros ya validados de la URL.
type query struct {
	Action, Actor string
	From, To      string // YYYY-MM-DD tal como llegaron (vacío si inválidos)
	Page, Size    int
}

func parseQuery(r *http.Request) query {
	v := r.URL.Query()
	q := query{
		Actor: strings.TrimSpace(v.Get("actor")),
		Page:  pagination.ParsePage(v.Get("page")),
		Size:  pagination.ParsePageSize(v.Get("page_size")),
	}
	if a := strings.TrimSpace(v.Get("action")); isKnownAction(a) {
		q.Action = a
	}
	if d := strings.TrimSpace(v.Get("from")); validDay(d) {
		q.From = d
	}
	if d := strings.TrimSpace(v.Get("to")); validDay(d) {
		q.To = d
	}
	return q
}

func isKnownAction(a string) bool {
	for _, k := range audit.AllActions() {
		if k == a {
			return true
		}
	}
	return false
}

func validDay(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// filter arma el filtro de BD. Las fechas son días calendario en la zona del tenant:
// "desde" incluye el día entero y "hasta" también (límite superior exclusivo = día+1).
func (h *Handler) filter(orgID string, q query) audit.Filter {
	f := audit.Filter{OrgID: orgID, Action: q.Action, ActorID: q.Actor, Page: q.Page, PageSize: q.Size}
	if q.From != "" {
		if d, err := time.ParseInLocation("2006-01-02", q.From, h.loc); err == nil {
			f.From = d
		}
	}
	if q.To != "" {
		if d, err := time.ParseInLocation("2006-01-02", q.To, h.loc); err == nil {
			f.To = d.AddDate(0, 0, 1)
		}
	}
	return f
}

func (h *Handler) member(w http.ResponseWriter, r *http.Request) (orgctx.OrgMember, bool) {
	m, ok := orgctx.OrgMemberFromContext(r.Context())
	if !ok || m.OrgID == "" {
		inertia.Redirect(w, r, "/clients", http.StatusSeeOther)
		return orgctx.OrgMember{}, false
	}
	return m, true
}

// Show renderiza /settings/audit.
func (h *Handler) Show(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	q := parseQuery(r)
	rows, total, err := h.rec.List(r.Context(), h.filter(m.OrgID, q))
	if err != nil {
		slog.Error("auditlog: list", "org_id", m.OrgID, "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	actors, err := h.rec.ListActors(r.Context(), m.OrgID)
	if err != nil {
		slog.Error("auditlog: list actors", "org_id", m.OrgID, "err", err)
		actors = nil
	}
	props := gonertia.Props{
		"viewer": organization.ViewerRoleDTO{OrgID: m.OrgID, UserID: m.UserID, Role: m.Role},
		"list": ListDTO{
			Items: toEntryDTOs(rows), Total: total, Page: q.Page, PageSize: q.Size,
			Action: q.Action, Actor: q.Actor, From: q.From, To: q.To,
		},
		"actions":       audit.AllActions(),
		"actors":        toActorDTOs(actors),
		"exportMaxRows": ExportMaxRows,
	}
	if h.orgSvc != nil {
		if org, err := h.orgSvc.GetOrgByID(r.Context(), m.OrgID); err == nil {
			props["org"] = organization.OrgSettingsDTO{
				ID: org.ID, Name: org.Name, LegalName: org.LegalName, Slug: org.Slug, Currency: org.Currency,
			}
		}
	}
	_ = inertia.Render(w, r, "Settings/Audit", props)
}

var csvHeader = []string{"fecha", "actor", "tipo_actor", "via_soporte", "accion", "entidad", "id_entidad", "ip", "detalle"}

// ExportCSV descarga el registro filtrado (hasta ExportMaxRows filas).
func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	m, ok := h.member(w, r)
	if !ok {
		return
	}
	q := parseQuery(r)
	rows, err := h.rec.Export(r.Context(), h.filter(m.OrgID, q), ExportMaxRows)
	if err != nil {
		slog.Error("auditlog: export", "org_id", m.OrgID, "err", err)
		inertia.RenderServerErrorErr(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="auditoria-%s.csv"`, time.Now().In(h.loc).Format("20060102")))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if len(rows) >= ExportMaxRows {
		w.Header().Set("X-Export-Truncated", "true")
	}
	_, _ = w.Write([]byte("\xEF\xBB\xBF")) // BOM: Excel abre el UTF-8 correctamente
	cw := csv.NewWriter(w)
	_ = cw.Write(csvHeader)
	for _, row := range rows {
		meta := ""
		if len(row.Metadata) > 0 {
			if b, err := json.Marshal(row.Metadata); err == nil {
				meta = string(b)
			}
		}
		support := ""
		if row.ImpersonatorID != "" {
			support = "si"
		}
		_ = cw.Write(csvRow(
			row.OccurredAt.In(h.loc).Format("2006-01-02 15:04:05"),
			row.ActorLabel, row.ActorType, support, row.Action,
			row.EntityType, row.EntityID, row.IP, meta,
		))
	}
	cw.Flush()
}

// csvRow neutraliza cada celda contra inyección de fórmulas.
func csvRow(cells ...string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		out[i] = CSVSafe(c)
	}
	return out
}

// CSVSafe antepone una comilla simple a los valores que Excel/Sheets interpretarían
// como fórmula (empiezan con = + - @, tab o retorno de carro).
func CSVSafe(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}
