package auditlog_test

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auditlog"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgcookie"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
)

const cookieKey = "auditlog-test-cookieKey"

func init() {
	_ = inertia.Init(config.Config{Session: config.SessionConfig{Secret: cookieKey}})
}

type roleResolver struct{ role string }

func (r roleResolver) ResolveMember(_ context.Context, userID, orgID string) (orgctx.OrgMember, error) {
	return orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: r.role}, nil
}

type fakeOrgs struct{}

func (fakeOrgs) GetOrgByID(_ context.Context, id string) (organization.Organization, error) {
	return organization.Organization{ID: id, Name: "Org " + id[:6], Slug: "org-" + id[:6]}, nil
}

type env struct {
	db     *sql.DB
	rec    *audit.Recorder
	a, b   string // organizaciones
	ua, ub string // usuarios
}

func setup(t *testing.T) env {
	t.Helper()
	db := testdb.OpenTest(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	a, ua := testdb.SeedOrg(t, db)
	b, ub := testdb.SeedOrg(t, db)
	return env{db: db, rec: audit.NewRecorder(db), a: a, b: b, ua: ua, ub: ub}
}

// serve ejecuta una petición GET como un miembro con rol `role` de la organización orgID.
func (e env) serve(t *testing.T, role, orgID, userID, target string) *httptest.ResponseRecorder {
	t.Helper()
	h := auditlog.NewHandler(e.rec, config.Config{})
	h.SetOrgService(fakeOrgs{})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(authctx.WithUser(req.Context(), authctx.User{ID: userID})))
		})
	})
	auditlog.RegisterSettingsRoutes(r, h, roleResolver{role: role}, []byte(cookieKey), false)

	req := httptest.NewRequest(http.MethodGet, target, nil)
	cookies := httptest.NewRecorder()
	orgcookie.Set(cookies, orgID, []byte(cookieKey), false)
	for _, c := range cookies.Result().Cookies() {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

var dataPageRE = regexp.MustCompile(`data-page="([^"]*)"`)

type pageProps struct {
	List struct {
		Items []struct {
			ID         string `json:"id"`
			Action     string `json:"action"`
			ActorLabel string `json:"actorLabel"`
			ViaSupport bool   `json:"viaSupport"`
			IP         string `json:"ip"`
			EntityID   string `json:"entityId"`
		} `json:"items"`
		Total    int    `json:"total"`
		Page     int    `json:"page"`
		PageSize int    `json:"pageSize"`
		Action   string `json:"action"`
		From     string `json:"from"`
	} `json:"list"`
	Actors []struct {
		ID    string `json:"id"`
		Label string `json:"label"`
	} `json:"actors"`
	Actions []string `json:"actions"`
}

func props(t *testing.T, rec *httptest.ResponseRecorder) pageProps {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	m := dataPageRE.FindStringSubmatch(rec.Body.String())
	if m == nil {
		t.Fatalf("no inertia page in response: %s", rec.Body.String())
	}
	var page struct {
		Component string    `json:"component"`
		Props     pageProps `json:"props"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &page); err != nil {
		t.Fatalf("decode page: %v", err)
	}
	if page.Component != "Settings/Audit" {
		t.Fatalf("component = %q", page.Component)
	}
	return page.Props
}

func (e env) seed(t *testing.T, orgID, actor, label, action, ip string, at time.Time, impersonator string) {
	t.Helper()
	_, err := e.db.Exec(`INSERT INTO audit_log (id, org_id, actor_type, actor_id, actor_label, impersonator_id, action, entity_type, entity_id, ip_address, occurred_at)
		VALUES (gen_random_uuid()::text, $1, 'user', $2, $3, $4, $5, 'client', $6, $7, $8)`,
		orgID, actor, label, impersonator, action, "ent-"+actor+"-"+action, ip, at.UTC())
	if err != nil {
		t.Fatal(err)
	}
}

func TestSettingsAudit_MemberForbidden_AdminAndOwnerAllowed(t *testing.T) {
	e := setup(t)
	for _, target := range []string{"/settings/audit/", "/settings/audit/export.csv"} {
		if rec := e.serve(t, "member", e.a, e.ua, target); rec.Code != http.StatusForbidden {
			t.Errorf("member %s: want 403, got %d", target, rec.Code)
		}
		for _, role := range []string{"admin", "owner"} {
			if rec := e.serve(t, role, e.a, e.ua, target); rec.Code != http.StatusOK {
				t.Errorf("%s %s: want 200, got %d", role, target, rec.Code)
			}
		}
	}
}

func TestSettingsAudit_OnlyShowsActiveOrganization(t *testing.T) {
	e := setup(t)
	now := time.Now()
	e.seed(t, e.a, "ua-actor", "ana@a.cl", audit.ActionClientCreated, "10.0.0.1", now, "")
	e.seed(t, e.b, "ub-actor", "bruno@b.cl", audit.ActionMemberRemoved, "10.9.9.9", now, "")

	p := props(t, e.serve(t, "admin", e.a, e.ua, "/settings/audit/"))
	if p.List.Total != 1 || len(p.List.Items) != 1 || p.List.Items[0].ActorLabel != "ana@a.cl" {
		t.Fatalf("A must only see its own event: %+v", p.List)
	}
	if len(p.Actors) != 1 || p.Actors[0].ID != "ua-actor" {
		t.Fatalf("actor options leaked across tenants: %+v", p.Actors)
	}

	// Parámetros que intentan cambiar de organización o filtrar por un actor de B no filtran nada.
	for _, q := range []string{"?org_id=" + e.b, "?org=" + e.b, "?actor=ub-actor", "?action=member.removed"} {
		p := props(t, e.serve(t, "admin", e.a, e.ua, "/settings/audit/"+q))
		for _, it := range p.List.Items {
			if it.ActorLabel == "bruno@b.cl" || it.IP == "10.9.9.9" {
				t.Fatalf("%s leaked a B event: %+v", q, it)
			}
		}
	}

	// El CSV de A tampoco contiene datos de B.
	csvBody := e.serve(t, "admin", e.a, e.ua, "/settings/audit/export.csv").Body.String()
	if !strings.Contains(csvBody, "ana@a.cl") || strings.Contains(csvBody, "bruno@b.cl") || strings.Contains(csvBody, "10.9.9.9") {
		t.Fatalf("csv isolation broken:\n%s", csvBody)
	}
	// Y B ve lo suyo.
	pb := props(t, e.serve(t, "owner", e.b, e.ub, "/settings/audit/"))
	if pb.List.Total != 1 || pb.List.Items[0].ActorLabel != "bruno@b.cl" {
		t.Fatalf("B must see its own event: %+v", pb.List)
	}
}

func TestSettingsAudit_FiltersAndPagination(t *testing.T) {
	e := setup(t)
	santiago, _ := time.LoadLocation("America/Santiago")
	at := func(day, hour int) time.Time { return time.Date(2026, 3, day, hour, 0, 0, 0, santiago) }
	for i := 1; i <= 12; i++ {
		e.seed(t, e.a, "ana", "ana@a.cl", audit.ActionClientCreated, "10.0.0.1", at(i, 10), "")
	}
	e.seed(t, e.a, "bea", "bea@a.cl", audit.ActionMemberInvited, "10.0.0.2", at(5, 23), "")
	e.seed(t, e.a, "ana", "ana@a.cl", audit.ActionTaxRateCreated, "10.0.0.1", at(20, 9), "admin-soporte")

	base := "/settings/audit/"
	p := props(t, e.serve(t, "admin", e.a, e.ua, base))
	if p.List.Total != 14 || len(p.List.Items) != 10 || p.List.Page != 1 || p.List.PageSize != 10 {
		t.Fatalf("default page: %+v", p.List)
	}
	if p.List.Items[0].Action != audit.ActionTaxRateCreated || !p.List.Items[0].ViaSupport {
		t.Fatalf("newest first, with support flag: %+v", p.List.Items[0])
	}
	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?page=2"))
	if len(p.List.Items) != 4 || p.List.Page != 2 {
		t.Fatalf("page 2: %+v", p.List)
	}
	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?page_size=25"))
	if len(p.List.Items) != 14 || p.List.PageSize != 25 {
		t.Fatalf("page_size=25: %+v", p.List)
	}

	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?action="+audit.ActionMemberInvited))
	if p.List.Total != 1 || p.List.Action != audit.ActionMemberInvited {
		t.Fatalf("action filter: %+v", p.List)
	}
	// Una acción desconocida se ignora (no rompe ni devuelve vacío por error).
	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?action=foo.bar"))
	if p.List.Total != 14 || p.List.Action != "" {
		t.Fatalf("unknown action must be ignored: %+v", p.List)
	}
	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?actor=bea"))
	if p.List.Total != 1 {
		t.Fatalf("actor filter: %+v", p.List)
	}
	// Rango en la zona del tenant: el 5 de marzo a las 23:00 (Santiago) cae en ese día
	// aunque en UTC ya sea el 6. "hasta" incluye el día completo.
	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?from=2026-03-05&to=2026-03-05"))
	if p.List.Total != 2 {
		t.Fatalf("single day range should hold 2 events (10:00 and 23:00): %+v", p.List)
	}
	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?from=2026-03-19&to=2026-03-21"))
	if p.List.Total != 1 || p.List.Items[0].Action != audit.ActionTaxRateCreated {
		t.Fatalf("range filter: %+v", p.List)
	}
	// Fechas inválidas se ignoran.
	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?from=ayer&to=2026-13-45"))
	if p.List.Total != 14 || p.List.From != "" {
		t.Fatalf("invalid dates must be ignored: %+v", p.List)
	}
	// Filtros combinados.
	p = props(t, e.serve(t, "admin", e.a, e.ua, base+"?actor=ana&action="+audit.ActionClientCreated+"&from=2026-03-01&to=2026-03-03"))
	if p.List.Total != 3 {
		t.Fatalf("combined filters: %+v", p.List)
	}
	if len(p.Actions) != len(audit.AllActions()) {
		t.Fatalf("action options: %v", p.Actions)
	}
}

func TestSettingsAudit_ExportCSV(t *testing.T) {
	e := setup(t)
	now := time.Now()
	e.seed(t, e.a, "u1", "=HYPERLINK(\"http://evil\")", audit.ActionClientCreated, "10.0.0.1", now, "")
	e.seed(t, e.a, "u2", "ok@a.cl", audit.ActionMemberRemoved, "+10.0.0.2", now.Add(-time.Hour), "soporte-1")

	rec := e.serve(t, "owner", e.a, e.ua, "/settings/audit/export.csv?action="+audit.ActionClientCreated)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("content type %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, ".csv") {
		t.Errorf("content disposition %q", cd)
	}
	body := strings.TrimPrefix(rec.Body.String(), "\xEF\xBB\xBF")
	rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0][0] != "fecha" || rows[0][4] != "accion" {
		t.Fatalf("header/rows: %v", rows)
	}
	// El filtro por acción se respeta y la fórmula queda neutralizada.
	if rows[1][4] != audit.ActionClientCreated || !strings.HasPrefix(rows[1][1], "'=HYPERLINK") {
		t.Fatalf("row not escaped/filtered: %v", rows[1])
	}

	all := e.serve(t, "owner", e.a, e.ua, "/settings/audit/export.csv").Body.String()
	rowsAll, _ := csv.NewReader(strings.NewReader(strings.TrimPrefix(all, "\xEF\xBB\xBF"))).ReadAll()
	if len(rowsAll) != 3 {
		t.Fatalf("expected header + 2 rows, got %d", len(rowsAll))
	}
	for _, r := range rowsAll[1:] {
		for _, cell := range r {
			if cell != "" && strings.ContainsAny(cell[:1], "=+-@") {
				t.Errorf("unescaped formula cell %q", cell)
			}
		}
	}
	if rowsAll[2][3] != "si" { // el evento hecho vía soporte
		t.Errorf("support flag missing: %v", rowsAll[2])
	}
}

func TestSettingsAudit_ExportCSV_RowCap(t *testing.T) {
	e := setup(t)
	if _, err := e.db.Exec(`INSERT INTO audit_log (id, org_id, actor_type, actor_id, actor_label, action, occurred_at)
		SELECT gen_random_uuid()::text, $1, 'user', 'u', 'u@a.cl', 'client.created', now() - (g || ' seconds')::interval
		FROM generate_series(1, $2) g`, e.a, auditlog.ExportMaxRows+25); err != nil {
		t.Fatal(err)
	}
	rec := e.serve(t, "admin", e.a, e.ua, "/settings/audit/export.csv")
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(rec.Body.String(), "\xEF\xBB\xBF"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != auditlog.ExportMaxRows+1 {
		t.Fatalf("export must be capped at %d rows (+header), got %d", auditlog.ExportMaxRows, len(rows))
	}
	if rec.Header().Get("X-Export-Truncated") != "true" {
		t.Error("truncated exports must be flagged")
	}
}

func TestCSVSafe(t *testing.T) {
	cases := map[string]string{
		"":          "",
		"normal":    "normal",
		"=1+1":      "'=1+1",
		"+34":       "'+34",
		"-2":        "'-2",
		"@SUM(A1)":  "'@SUM(A1)",
		"\tcmd":     "'\tcmd",
		"\rx":       "'\rx",
		"a=b":       "a=b",
		"{\"a\":1}": "{\"a\":1}",
	}
	for in, want := range cases {
		if got := auditlog.CSVSafe(in); got != want {
			t.Errorf("CSVSafe(%q) = %q, want %q", in, got, want)
		}
	}
}

// Cada acción registrada en Go necesita su etiqueta en español en el frontend.
func TestEveryActionHasFrontendLabel(t *testing.T) {
	src, err := os.ReadFile("../../../web/lib/audit.ts")
	if err != nil {
		t.Skipf("frontend sources not available: %v", err)
	}
	for _, a := range audit.AllActions() {
		if !strings.Contains(string(src), fmt.Sprintf("'%s':", a)) {
			t.Errorf("web/lib/audit.ts has no label for action %q", a)
		}
	}
}
