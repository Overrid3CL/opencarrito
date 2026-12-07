package outbox_test

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/admin"
	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func init() {
	_ = inertia.Init(config.Config{})
}

// userResolver devuelve el rol global tal como está en la tabla users.
type userResolver struct{ e env }

func (r userResolver) Resolve(ctx context.Context, id string) (authctx.User, error) {
	var email, role string
	if err := r.e.db.QueryRowContext(ctx, `SELECT email, role FROM users WHERE id = $1`, id).Scan(&email, &role); err != nil {
		return authctx.User{}, err
	}
	return authctx.User{ID: id, Email: email, Role: role}, nil
}

type adminHarness struct {
	t      *testing.T
	e      env
	router http.Handler
	sess   *session.Store
	jar    map[string]*http.Cookie
	// operador de plataforma y usuario normal
	operatorID string
	memberID   string
}

func newAdminHarness(t *testing.T) *adminHarness {
	t.Helper()
	e := setup(t)
	now := time.Now().UTC()
	mkUser := func(role string) string {
		id := uuid.NewString()
		if _, err := e.db.Exec(`INSERT INTO users (id, email, password_hash, role, created_at) VALUES ($1,$2,'',$3,$4)`,
			id, id+"@test.local", role, now); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = e.db.Exec(`DELETE FROM users WHERE id = $1`, id) })
		return id
	}
	cfg := config.Config{Session: config.SessionConfig{Secret: "test-session-secret-key-32bytes!", TTL: 24 * time.Hour}}
	cfg.Outbox.MaxAttempts = 5
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	adminFeature := admin.New(e.db, cfg, admin.Options{Sessions: sess})
	feat, err := outbox.Build(e.db, cfg, outbox.Options{Audit: audit.NewRecorder(e.db)})
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	admin.RegisterRoutes(r, adminFeature.Handler, sess, userResolver{e}, 0, feat.MountAdmin)
	return &adminHarness{
		t: t, e: e, router: r, sess: sess, jar: map[string]*http.Cookie{},
		operatorID: mkUser("admin"), memberID: mkUser("user"),
	}
}

func (h *adminHarness) loginAs(userID string) {
	h.t.Helper()
	h.jar = map[string]*http.Cookie{}
	rec := httptest.NewRecorder()
	h.sess.Set(rec, httptest.NewRequest(http.MethodGet, "/", nil), userID)
	for _, c := range rec.Result().Cookies() {
		h.jar[c.Name] = c
	}
}

func (h *adminHarness) do(method, path string, form url.Values) *httptest.ResponseRecorder {
	h.t.Helper()
	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, c := range h.jar {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, req)
	return rec
}

var pageRe = regexp.MustCompile(`id="app" data-page="([^"]*)"`)

type inertiaPage struct {
	Component string         `json:"component"`
	Props     map[string]any `json:"props"`
}

func pageOf(t *testing.T, rec *httptest.ResponseRecorder) inertiaPage {
	t.Helper()
	m := pageRe.FindStringSubmatch(rec.Body.String())
	if m == nil {
		t.Fatalf("no inertia page (status %d): %.300s", rec.Code, rec.Body.String())
	}
	var p inertiaPage
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func (h *adminHarness) setStatus(id, status string, attempts int, lastErr string) {
	h.t.Helper()
	if _, err := h.e.db.Exec(`UPDATE outbound_messages SET status=$2, attempts=$3, last_error=$4 WHERE id=$1`, id, status, attempts, lastErr); err != nil {
		h.t.Fatal(err)
	}
}

func TestAdminOutbox_ListMasksRecipientAndHidesBody(t *testing.T) {
	h := newAdminHarness(t)
	id := h.e.enqueue(t, "email")
	h.setStatus(id, "dead", 5, "resend 503: upstream down")
	h.loginAs(h.operatorID)

	rec := h.do(http.MethodGet, "/admin/outbox?status=dead&page_size=100", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %.200s", rec.Code, rec.Body.String())
	}
	p := pageOf(t, rec)
	if p.Component != "Admin/Outbox/Index" {
		t.Fatalf("component %q", p.Component)
	}
	list := p.Props["list"].(map[string]any)
	if list["status"] != "dead" || list["maxAttempts"].(float64) != 5 {
		t.Fatalf("list meta = %+v", list)
	}
	var row map[string]any
	for _, it := range list["items"].([]any) {
		if m := it.(map[string]any); m["id"] == id {
			row = m
		}
	}
	if row == nil {
		t.Fatal("message not listed")
	}
	if row["recipient"] != "a***@example.cl" || row["lastError"] != "resend 503: upstream down" ||
		row["canRetry"] != true || row["subject"] != "Hola" || row["orgName"] == "" {
		t.Fatalf("row = %+v", row)
	}
	body := rec.Body.String()
	if strings.Contains(body, "cuerpo secreto") || strings.Contains(body, "ana@example.cl") {
		t.Fatal("page leaks the message body or the full recipient")
	}
	counts := list["counts"].([]any)
	if len(counts) != len(outbox.AllStatuses()) {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestAdminOutbox_InvalidStatusFilterFallsBackToAll(t *testing.T) {
	h := newAdminHarness(t)
	h.loginAs(h.operatorID)
	rec := h.do(http.MethodGet, "/admin/outbox?status=bogus", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if got := pageOf(t, rec).Props["list"].(map[string]any)["status"]; got != "" {
		t.Fatalf("status = %v, want empty", got)
	}
}

func (h *adminHarness) auditCount(msgID string) int {
	h.t.Helper()
	var n int
	if err := h.e.db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE org_id=$1 AND action=$2 AND entity_id=$3`,
		h.e.orgID, audit.ActionPlatformOutboundMessageRetried, msgID).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n
}

func TestAdminOutbox_RetryRequeuesAndAudits(t *testing.T) {
	h := newAdminHarness(t)
	id := h.e.enqueue(t, "email")
	h.setStatus(id, "dead", 5, "boom")
	h.loginAs(h.operatorID)

	rec := h.do(http.MethodPost, "/admin/outbox/"+id+"/retry", url.Values{"status": {"dead"}, "page": {"2"}})
	if rec.Code != http.StatusFound && rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d: %.200s", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/admin/outbox?page=2&status=dead" {
		t.Fatalf("redirect = %q", loc)
	}
	got := h.e.get(t, id)
	if got.Status != outbox.StatusPending || got.Attempts != 0 {
		t.Fatalf("after retry: %+v", got)
	}
	if h.auditCount(id) != 1 {
		t.Fatalf("audit rows = %d, want 1", h.auditCount(id))
	}
	var actor, meta string
	if err := h.e.db.QueryRow(`SELECT actor_id, metadata::text FROM audit_log WHERE org_id=$1 AND entity_id=$2`, h.e.orgID, id).Scan(&actor, &meta); err != nil {
		t.Fatal(err)
	}
	if actor != h.operatorID || !strings.Contains(meta, `"previous_status": "dead"`) || strings.Contains(meta, "cuerpo secreto") {
		t.Fatalf("audit actor=%q meta=%s", actor, meta)
	}
}

func TestAdminOutbox_RetryOfSentMessageIsRefused(t *testing.T) {
	h := newAdminHarness(t)
	id := h.e.enqueue(t, "email")
	h.setStatus(id, "sent", 1, "")
	h.loginAs(h.operatorID)

	rec := h.do(http.MethodPost, "/admin/outbox/"+id+"/retry", url.Values{})
	if rec.Code != http.StatusFound && rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d", rec.Code)
	}
	if got := h.e.get(t, id).Status; got != outbox.StatusSent {
		t.Fatalf("sent message was requeued: %s", got)
	}
	if h.auditCount(id) != 0 {
		t.Fatal("refused retry must not be audited")
	}
}

func TestAdminOutbox_RetryUnknownIs404(t *testing.T) {
	h := newAdminHarness(t)
	h.loginAs(h.operatorID)
	rec := h.do(http.MethodPost, "/admin/outbox/"+uuid.NewString()+"/retry", url.Values{})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rec.Code)
	}
}

func TestAdminOutbox_RequiresPlatformRole(t *testing.T) {
	h := newAdminHarness(t)
	id := h.e.enqueue(t, "email")
	h.setStatus(id, "dead", 5, "boom")

	// Sin sesión: redirige al login.
	rec := h.do(http.MethodGet, "/admin/outbox", nil)
	if rec.Code != http.StatusFound || !strings.HasPrefix(rec.Header().Get("Location"), "/login") {
		t.Fatalf("anonymous: %d %s", rec.Code, rec.Header().Get("Location"))
	}

	// Usuario sin rol de plataforma: 403 en ambas rutas y sin efectos.
	h.loginAs(h.memberID)
	for _, rt := range []struct{ method, path string }{
		{http.MethodGet, "/admin/outbox"},
		{http.MethodPost, "/admin/outbox/" + id + "/retry"},
	} {
		rec := h.do(rt.method, rt.path, url.Values{})
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s: status %d, want 403", rt.method, rt.path, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "ana@example.cl") || strings.Contains(rec.Body.String(), "a***@example.cl") {
			t.Fatalf("%s: forbidden page leaks data", rt.path)
		}
	}
	if got := h.e.get(t, id).Status; got != outbox.StatusDead {
		t.Fatalf("forbidden retry changed the message: %s", got)
	}
	if h.auditCount(id) != 0 {
		t.Fatal("forbidden retry must not be audited")
	}
}
