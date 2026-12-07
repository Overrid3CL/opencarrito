package admin_test

import (
	"context"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/admin"
	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/go-chi/chi/v5"
)

func init() {
	_ = inertia.Init(config.Config{})
}

// ---- fakes ----

type fakeRepo struct {
	mu         sync.Mutex
	users      map[string]admin.UserBrief
	orgFilter  admin.ListFilter
	userFilter admin.ListFilter
	unlocked   []string

	platformActions []admin.PlatformAction
}

func (f *fakeRepo) Overview(context.Context, time.Time, int) (admin.Overview, error) {
	return admin.Overview{
		Organizations: 12, Users: 34, LockedUsers: 1, NewOrganizations: 3, NewUsers: 5,
		RecentOrganizations: []admin.OrgRow{{ID: "o1", Name: "Acme SpA", Slug: "acme", CreatedAt: time.Now()}},
	}, nil
}

func (f *fakeRepo) ListOrganizations(_ context.Context, flt admin.ListFilter) ([]admin.OrgRow, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.orgFilter = flt
	return []admin.OrgRow{{ID: "o1", Name: "Acme SpA", Slug: "acme", MemberCount: 2, CreatedAt: time.Now()}}, 42, nil
}

func (f *fakeRepo) GetOrganization(_ context.Context, id string) (admin.OrgDetail, error) {
	if id != "o1" {
		return admin.OrgDetail{}, admin.ErrNotFound
	}
	return admin.OrgDetail{
		Org:             admin.OrgRow{ID: "o1", Name: "Acme SpA", Slug: "acme", CreatedAt: time.Now()},
		PlatformActions: f.platformActions,
		Members:         []admin.OrgMember{{UserID: "boss", Email: "boss@x.cl", Role: "owner", PlatformRole: "admin"}, {UserID: "u-1", Email: "u1@x.cl", Role: "member", PlatformRole: "user"}},
	}, nil
}

func (f *fakeRepo) ListUsers(_ context.Context, flt admin.ListFilter) ([]admin.UserRow, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.userFilter = flt
	now := time.Now()
	lock := now.Add(time.Hour)
	return []admin.UserRow{
		{ID: "boss", Email: "boss@x.cl", Role: "admin", CreatedAt: now},
		{ID: "root2", Email: "root2@x.cl", Role: "admin", CreatedAt: now},
		{ID: "u-1", Email: "u1@x.cl", Role: "user", LockedUntil: &lock, CreatedAt: now},
	}, 3, nil
}

func (f *fakeRepo) GetUser(_ context.Context, id string) (admin.UserBrief, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[id]
	if !ok {
		return admin.UserBrief{}, admin.ErrNotFound
	}
	return u, nil
}

func (f *fakeRepo) IsPlatformAdmin(ctx context.Context, id string) (bool, error) {
	u, err := f.GetUser(ctx, id)
	return err == nil && u.Role == authctx.RoleAdmin, nil
}

func (f *fakeRepo) UnlockUser(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.users[id]; !ok {
		return admin.ErrNotFound
	}
	f.unlocked = append(f.unlocked, id)
	return nil
}

type auditEvent struct {
	ev                         auth.EventType
	userID, email, ip, rawMeta string
}

func (e auditEvent) meta(t *testing.T) map[string]string {
	t.Helper()
	m := map[string]string{}
	if err := json.Unmarshal([]byte(e.rawMeta), &m); err != nil {
		t.Fatalf("audit metadata is not JSON: %q", e.rawMeta)
	}
	return m
}

type fakeAudit struct {
	mu     sync.Mutex
	events []auditEvent
}

func (a *fakeAudit) Log(_ context.Context, ev auth.EventType, userID, email, ip, meta string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, auditEvent{ev, userID, email, ip, meta})
	return nil
}

func (a *fakeAudit) byType(ev auth.EventType) []auditEvent {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []auditEvent
	for _, e := range a.events {
		if e.ev == ev {
			out = append(out, e)
		}
	}
	return out
}

// staleResolver mimics the cached user resolver: the role it reports comes from
// its own map, which tests can leave out of sync with the repository.
type staleResolver struct{ roles map[string]string }

func (r staleResolver) Resolve(_ context.Context, id string) (authctx.User, error) {
	return authctx.User{ID: id, Email: id + "@x.cl", Role: r.roles[id]}, nil
}

// ---- harness ----

type harness struct {
	t      *testing.T
	router http.Handler
	sess   *session.Store
	repo   *fakeRepo
	audit  *fakeAudit
	jar    map[string]*http.Cookie
}

func newHarness(t *testing.T, freshAge time.Duration, opts ...func(*admin.Service)) *harness {
	t.Helper()
	repo := &fakeRepo{users: map[string]admin.UserBrief{
		"boss":    {ID: "boss", Email: "boss@x.cl", Role: "admin"},
		"root2":   {ID: "root2", Email: "root2@x.cl", Role: "admin"},
		"u-1":     {ID: "u-1", Email: "u1@x.cl", DisplayName: "Uno", Role: "user"},
		"orgboss": {ID: "orgboss", Email: "orgboss@x.cl", Role: "user"}, // owner of an org, NOT a platform admin
	}}
	resolver := staleResolver{roles: map[string]string{"boss": "admin", "root2": "admin", "u-1": "user", "orgboss": "user"}}
	cfg := config.Config{Session: config.SessionConfig{Secret: "test-session-secret-key-32bytes!", TTL: 24 * time.Hour}}
	sess := session.NewStore(cfg, session.NewMemoryBackend())
	audit := &fakeAudit{}
	svc := admin.NewService(repo, audit)
	for _, opt := range opts {
		opt(svc)
	}
	h := admin.NewHandler(svc, sess, cfg)

	r := chi.NewRouter()
	admin.RegisterRoutes(r, h, sess, resolver, freshAge)
	// A tenant-style route behind plain RequireAuth, to observe who the session acts as.
	r.Group(func(r chi.Router) {
		r.Use(appmw.RequireAuth(sess, resolver))
		r.Get("/app", func(w http.ResponseWriter, req *http.Request) {
			u, _ := authctx.UserFromContext(req.Context())
			imp, _ := authctx.ImpersonationFromContext(req.Context())
			_ = json.NewEncoder(w).Encode(map[string]string{"user": u.ID, "impersonator": imp.ImpersonatorID})
		})
	})
	// The real auth routes: sensitive account actions must be blocked in support sessions.
	auth.RegisterRoutes(r, &auth.Handler{}, sess, cfg, resolver, nil)

	return &harness{t: t, router: r, sess: sess, repo: repo, audit: audit, jar: map[string]*http.Cookie{}}
}

func (h *harness) loginAs(userID string) {
	h.t.Helper()
	h.jar = map[string]*http.Cookie{}
	rec := httptest.NewRecorder()
	h.sess.Set(rec, httptest.NewRequest(http.MethodGet, "/", nil), userID)
	h.absorb(rec)
}

func (h *harness) absorb(rec *httptest.ResponseRecorder) {
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(h.jar, c.Name)
		} else {
			h.jar[c.Name] = c
		}
	}
}

func (h *harness) do(method, path string, form url.Values) *httptest.ResponseRecorder {
	h.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req := httptest.NewRequest(method, path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("CF-Connecting-IP", "203.0.113.7")
	for _, c := range h.jar {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, req)
	h.absorb(rec)
	return rec
}

var pageRe = regexp.MustCompile(`id="app" data-page="([^"]*)"`)

type page struct {
	Component string         `json:"component"`
	Props     map[string]any `json:"props"`
}

func pageOf(t *testing.T, rec *httptest.ResponseRecorder) page {
	t.Helper()
	m := pageRe.FindStringSubmatch(rec.Body.String())
	if m == nil {
		t.Fatalf("no inertia page in response (status %d): %.300s", rec.Code, rec.Body.String())
	}
	var p page
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &p); err != nil {
		t.Fatalf("page json: %v", err)
	}
	return p
}

func whoami(t *testing.T, h *harness) (user, impersonator string) {
	t.Helper()
	rec := h.do(http.MethodGet, "/app", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("/app status %d", rec.Code)
	}
	var out map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out["user"], out["impersonator"]
}

// ---- access control ----

func TestAdminRoutes_AnonymousRedirectsToLogin(t *testing.T) {
	h := newHarness(t, 0)
	rec := h.do(http.MethodGet, "/admin", nil)
	if rec.Code != http.StatusFound || !strings.HasPrefix(rec.Header().Get("Location"), "/login") {
		t.Fatalf("anonymous: %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

func TestAdminRoutes_ForbiddenWithoutPlatformRole(t *testing.T) {
	routes := []struct{ method, path string }{
		{http.MethodGet, "/admin"},
		{http.MethodGet, "/admin/organizations"},
		{http.MethodGet, "/admin/organizations/o1"},
		{http.MethodGet, "/admin/users"},
		{http.MethodPost, "/admin/users/u-1/unlock"},
		{http.MethodPost, "/admin/users/u-1/revoke-sessions"},
		{http.MethodPost, "/admin/users/u-1/impersonate"},
	}
	// "orgboss" owns an organization (organization_members.role = owner) but has
	// users.role = user: the organization role must not open the platform panel.
	for _, who := range []string{"orgboss", "u-1"} {
		for _, rt := range routes {
			h := newHarness(t, 0)
			h.loginAs(who)
			rec := h.do(rt.method, rt.path, nil)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s %s: status %d, want 403", who, rt.method, rt.path, rec.Code)
			}
			if p := pageOf(t, rec); p.Component != "Errors/Forbidden" {
				t.Fatalf("%s %s: component %q", who, rt.path, p.Component)
			}
			if strings.Contains(rec.Body.String(), "Acme") || strings.Contains(rec.Body.String(), "root2@x.cl") {
				t.Fatalf("%s %s: forbidden page leaks platform data", who, rt.path)
			}
		}
	}
	h := newHarness(t, 0)
	h.loginAs("orgboss")
	if len(h.repo.unlocked) != 0 || len(h.audit.events) != 0 {
		t.Fatal("no side effects expected")
	}
}

func TestAdminRoutes_RevokedRoleIsHonouredImmediately(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	if rec := h.do(http.MethodGet, "/admin", nil); rec.Code != http.StatusOK {
		t.Fatalf("admin before revoke: %d", rec.Code)
	}
	// The (cached) resolver still reports "admin" but the database no longer does.
	h.repo.users["boss"] = admin.UserBrief{ID: "boss", Email: "boss@x.cl", Role: "user"}
	if rec := h.do(http.MethodGet, "/admin", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("revoked admin must be rejected despite a stale cache, got %d", rec.Code)
	}
}

func TestAdmin_Overview200(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	rec := h.do(http.MethodGet, "/admin", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	p := pageOf(t, rec)
	if p.Component != "Admin/Index" {
		t.Fatalf("component %q", p.Component)
	}
	ov := p.Props["overview"].(map[string]any)
	if ov["organizations"].(float64) != 12 || ov["users"].(float64) != 34 {
		t.Fatalf("overview: %v", ov)
	}
}

func TestAdmin_Organizations_SearchAndPagination(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	rec := h.do(http.MethodGet, "/admin/organizations?q=%20acme%20&page=3&page_size=25", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if f := h.repo.orgFilter; f.Query != "acme" || f.Page != 3 || f.PageSize != 25 {
		t.Fatalf("filter passed to repository: %+v", f)
	}
	p := pageOf(t, rec)
	list := p.Props["list"].(map[string]any)
	if p.Component != "Admin/Organizations/Index" || list["total"].(float64) != 42 || list["page"].(float64) != 3 || list["pageSize"].(float64) != 25 || list["query"] != "acme" {
		t.Fatalf("page: %s %v", p.Component, list)
	}

	// Invalid values fall back to defaults.
	h.do(http.MethodGet, "/admin/organizations?page=abc&page_size=17", nil)
	if f := h.repo.orgFilter; f.Page != 1 || f.PageSize != 10 {
		t.Fatalf("defaults: %+v", f)
	}
}

func TestAdmin_OrganizationDetail(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	rec := h.do(http.MethodGet, "/admin/organizations/o1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	o := pageOf(t, rec).Props["organization"].(map[string]any)
	members := o["members"].([]any)
	if len(members) != 2 {
		t.Fatalf("members: %v", members)
	}
	// Platform admin member is not impersonable; regular member is.
	if members[0].(map[string]any)["canImpersonate"] != false || members[1].(map[string]any)["canImpersonate"] != true {
		t.Fatalf("canImpersonate flags: %v", members)
	}
	if rec := h.do(http.MethodGet, "/admin/organizations/nope", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("missing org: %d", rec.Code)
	}
}

func TestAdmin_Users_ListAndFlags(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	rec := h.do(http.MethodGet, "/admin/users?q=u1&page=2&page_size=50", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if f := h.repo.userFilter; f.Query != "u1" || f.Page != 2 || f.PageSize != 50 {
		t.Fatalf("filter: %+v", f)
	}
	items := pageOf(t, rec).Props["list"].(map[string]any)["items"].([]any)
	byID := map[string]map[string]any{}
	for _, it := range items {
		m := it.(map[string]any)
		byID[m["id"].(string)] = m
	}
	if byID["boss"]["canImpersonate"] != false || byID["root2"]["canImpersonate"] != false || byID["u-1"]["canImpersonate"] != true {
		t.Fatalf("canImpersonate: %v", byID)
	}
	if byID["u-1"]["locked"] != true || byID["boss"]["isPlatformAdmin"] != true {
		t.Fatalf("flags: %v", byID)
	}
}

// ---- support actions ----

func TestAdmin_UnlockUser(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	rec := h.do(http.MethodPost, "/admin/users/u-1/unlock", url.Values{})
	if rec.Code != http.StatusFound && rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d", rec.Code)
	}
	if len(h.repo.unlocked) != 1 || h.repo.unlocked[0] != "u-1" {
		t.Fatalf("unlocked: %v", h.repo.unlocked)
	}
	ev := h.audit.byType(auth.EventAdminAccountUnlocked)
	if len(ev) != 1 || ev[0].userID != "u-1" || ev[0].meta(t)["admin_id"] != "boss" || ev[0].ip != "203.0.113.7" {
		t.Fatalf("audit: %+v", ev)
	}
	if rec := h.do(http.MethodPost, "/admin/users/ghost/unlock", url.Values{}); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown user: %d", rec.Code)
	}
}

func TestAdmin_RevokeUserSessions(t *testing.T) {
	h := newHarness(t, 0)
	// A live session of the target user.
	targetJar := map[string]*http.Cookie{}
	rec := httptest.NewRecorder()
	h.sess.Set(rec, httptest.NewRequest(http.MethodGet, "/", nil), "u-1")
	for _, c := range rec.Result().Cookies() {
		targetJar[c.Name] = c
	}
	targetReq := func() *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		for _, c := range targetJar {
			r.AddCookie(c)
		}
		return r
	}
	if _, ok := h.sess.Get(targetReq()); !ok {
		t.Fatal("target session should be valid before")
	}

	h.loginAs("boss")
	out := h.do(http.MethodPost, "/admin/users/u-1/revoke-sessions", url.Values{})
	if out.Code != http.StatusFound && out.Code != http.StatusSeeOther {
		t.Fatalf("status %d", out.Code)
	}
	if _, ok := h.sess.Get(targetReq()); ok {
		t.Fatal("target session must be revoked")
	}
	// The admin's own session is untouched.
	if rec := h.do(http.MethodGet, "/admin", nil); rec.Code != http.StatusOK {
		t.Fatalf("admin session should survive: %d", rec.Code)
	}
	if ev := h.audit.byType(auth.EventAdminSessionsRevoked); len(ev) != 1 || ev[0].userID != "u-1" {
		t.Fatalf("audit: %+v", ev)
	}
}

// ---- impersonation ----

func TestImpersonation_FullFlow(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	adminCookie := h.jar["opencarrito_session"].Value

	rec := h.do(http.MethodPost, "/admin/users/u-1/impersonate", url.Values{})
	if rec.Code != http.StatusFound && rec.Code != http.StatusSeeOther {
		t.Fatalf("start status %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Fatalf("redirect %q", loc)
	}
	if h.jar["opencarrito_session"].Value == adminCookie {
		t.Fatal("the browser must carry a NEW session")
	}

	// Acting as the target, flagged as impersonated by the admin.
	if u, imp := whoami(t, h); u != "u-1" || imp != "boss" {
		t.Fatalf("whoami: user=%q impersonator=%q", u, imp)
	}
	rc, _ := h.sess.Get(requestWith(h))
	if rc.ImpersonatorID != "boss" || time.Until(rc.ExpiresAt) > admin.ImpersonationTTL || time.Until(rc.ExpiresAt) < admin.ImpersonationTTL-time.Minute {
		t.Fatalf("support session record: %+v", rc)
	}

	// Start was audited with admin, target and IP.
	started := h.audit.byType(auth.EventImpersonationStarted)
	if len(started) != 1 {
		t.Fatalf("start events: %+v", started)
	}
	m := started[0].meta(t)
	if started[0].userID != "u-1" || started[0].ip != "203.0.113.7" || m["admin_id"] != "boss" || m["admin_email"] != "boss@x.cl" || m["target_id"] != "u-1" || m["ip"] != "203.0.113.7" {
		t.Fatalf("start audit: %+v meta=%v", started[0], m)
	}

	// The panel is closed while impersonating, even though boss is an admin.
	for _, p := range []string{"/admin", "/admin/users", "/admin/organizations"} {
		if r := h.do(http.MethodGet, p, nil); r.Code != http.StatusForbidden {
			t.Fatalf("%s while impersonating: %d", p, r.Code)
		}
	}
	if r := h.do(http.MethodPost, "/admin/users/root2/impersonate", url.Values{}); r.Code != http.StatusForbidden {
		t.Fatalf("chaining impersonation: %d", r.Code)
	}

	// Stop: back to the admin's original session.
	rec = h.do(http.MethodPost, "/impersonation/stop", url.Values{})
	if rec.Code != http.StatusFound && rec.Code != http.StatusSeeOther {
		t.Fatalf("stop status %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/admin/users" {
		t.Fatalf("stop redirect %q", loc)
	}
	if h.jar["opencarrito_session"].Value != adminCookie {
		t.Fatal("the original admin cookie must be restored")
	}
	if u, imp := whoami(t, h); u != "boss" || imp != "" {
		t.Fatalf("after stop: user=%q impersonator=%q", u, imp)
	}
	if r := h.do(http.MethodGet, "/admin", nil); r.Code != http.StatusOK {
		t.Fatalf("admin panel after stop: %d", r.Code)
	}
	ended := h.audit.byType(auth.EventImpersonationEnded)
	if len(ended) != 1 || ended[0].userID != "u-1" || ended[0].meta(t)["admin_id"] != "boss" || ended[0].meta(t)["admin_email"] != "boss@x.cl" || ended[0].ip != "203.0.113.7" {
		t.Fatalf("end audit: %+v", ended)
	}
}

func requestWith(h *harness) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range h.jar {
		r.AddCookie(c)
	}
	return r
}

func TestImpersonation_StoppedSupportSessionCannotBeReplayed(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	h.do(http.MethodPost, "/admin/users/u-1/impersonate", url.Values{})
	supportCookie := *h.jar["opencarrito_session"]
	h.do(http.MethodPost, "/impersonation/stop", url.Values{})

	r := httptest.NewRequest(http.MethodGet, "/app", nil)
	r.AddCookie(&supportCookie)
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, r)
	if rec.Code == http.StatusOK {
		t.Fatal("a stopped support session must be dead")
	}
}

func TestImpersonation_Rules(t *testing.T) {
	cases := []struct {
		name, target string
		want         int
	}{
		{"cannot impersonate yourself", "boss", http.StatusForbidden},
		{"cannot impersonate another platform admin", "root2", http.StatusForbidden},
		{"unknown user", "ghost", http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, 0)
			h.loginAs("boss")
			before := h.jar["opencarrito_session"].Value
			rec := h.do(http.MethodPost, "/admin/users/"+tc.target+"/impersonate", url.Values{})
			if rec.Code != tc.want {
				t.Fatalf("status %d want %d", rec.Code, tc.want)
			}
			if h.jar["opencarrito_session"].Value != before || h.jar["opencarrito_admin_return"] != nil {
				t.Fatal("no support session may be created")
			}
			if len(h.audit.byType(auth.EventImpersonationStarted)) != 0 {
				t.Fatal("rejected attempts must not log a start event")
			}
		})
	}
}

func TestImpersonation_RequiresFreshSession(t *testing.T) {
	h := newHarness(t, time.Nanosecond) // any real session is "stale"
	h.loginAs("boss")
	time.Sleep(2 * time.Millisecond)
	rec := h.do(http.MethodPost, "/admin/users/u-1/impersonate", url.Values{})
	if rec.Code != http.StatusFound || !strings.Contains(rec.Header().Get("Location"), "stale_session") {
		t.Fatalf("stale session must be sent to re-authenticate: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if h.jar["opencarrito_admin_return"] != nil {
		t.Fatal("no support session may be created")
	}

	fresh := newHarness(t, time.Hour)
	fresh.loginAs("boss")
	if rec := fresh.do(http.MethodPost, "/admin/users/u-1/impersonate", url.Values{}); rec.Code == http.StatusForbidden || rec.Code >= 500 {
		t.Fatalf("fresh session should be allowed: %d", rec.Code)
	}
}

func TestImpersonation_BlocksSensitiveAccountActions(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	h.do(http.MethodPost, "/admin/users/u-1/impersonate", url.Values{})
	if u, imp := whoami(t, h); u != "u-1" || imp != "boss" {
		t.Fatalf("setup: %q %q", u, imp)
	}

	sensitive := []struct{ method, path string }{
		{http.MethodGet, "/account/export"},
		{http.MethodPost, "/account/delete"},
		{http.MethodPost, "/account/sessions/revoke-all"},
		{http.MethodPost, "/account/sessions/abc/revoke"},
	}
	for _, s := range sensitive {
		rec := h.do(s.method, s.path, url.Values{})
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s while impersonating: %d, want 403", s.method, s.path, rec.Code)
		}
	}
}

func TestImpersonation_StopWhenAdminSessionIsGone(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	adminRec, _ := h.sess.Get(requestWith(h))
	h.do(http.MethodPost, "/admin/users/u-1/impersonate", url.Values{})
	h.sess.RevokeSession(context.Background(), adminRec.ID) // admin logged out elsewhere

	rec := h.do(http.MethodPost, "/impersonation/stop", url.Values{})
	if loc := rec.Header().Get("Location"); loc != "/login" {
		t.Fatalf("redirect %q, want /login", loc)
	}
	if _, ok := h.sess.Get(requestWith(h)); ok {
		t.Fatal("no session should remain")
	}
	if len(h.audit.byType(auth.EventImpersonationEnded)) != 1 {
		t.Fatal("the end of the support session must still be audited")
	}
}

func TestImpersonation_StopWithoutSupportSessionIsNoop(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("u-1")
	before := h.jar["opencarrito_session"].Value
	rec := h.do(http.MethodPost, "/impersonation/stop", url.Values{})
	if rec.Header().Get("Location") != "/" || h.jar["opencarrito_session"].Value != before {
		t.Fatalf("should leave a normal session alone: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if len(h.audit.events) != 0 {
		t.Fatal("no events expected")
	}
}

func TestImpersonation_StartRequiresPost(t *testing.T) {
	h := newHarness(t, 0)
	h.loginAs("boss")
	if rec := h.do(http.MethodGet, "/admin/users/u-1/impersonate", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET must not start an impersonation: %d", rec.Code)
	}
}
