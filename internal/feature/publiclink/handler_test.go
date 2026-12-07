package publiclink

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	plink "github.com/Overrid3CL/opencarrito/internal/platform/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
)

func init() {
	_ = inertia.Init(config.Config{})
}

// publicRouter mounts the real public route (with the real rate limiter) and
// NO session middleware, exactly like server.New does.
func publicRouter(f *fixture) http.Handler {
	r := chi.NewRouter()
	RegisterPublicRoutes(r, NewHandler(f.svc), ratelimit.NewMemory())
	return r
}

func getPublic(h http.Handler, token, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/p/"+token, nil)
	req.Header.Set("X-Inertia", "true")
	if ip != "" {
		req.RemoteAddr = ip + ":4321"
	}
	// A browser that happens to be logged in must not change what the page shows.
	req.AddCookie(&http.Cookie{Name: "opencarrito_session", Value: "some-user-session"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type inertiaPage struct {
	Component string         `json:"component"`
	Props     map[string]any `json:"props"`
	URL       string         `json:"url"`
}

func decodePage(t *testing.T, rec *httptest.ResponseRecorder) inertiaPage {
	t.Helper()
	var p inertiaPage
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("not an inertia page (%d): %v\n%s", rec.Code, err, rec.Body.String())
	}
	return p
}

func assertPublicHeaders(t *testing.T, rec *httptest.ResponseRecorder, label string) {
	t.Helper()
	h := rec.Header()
	if h.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("%s: Referrer-Policy = %q", label, h.Get("Referrer-Policy"))
	}
	if !strings.Contains(h.Get("X-Robots-Tag"), "noindex") {
		t.Errorf("%s: X-Robots-Tag = %q", label, h.Get("X-Robots-Tag"))
	}
	if h.Get("Cache-Control") != "no-store" {
		t.Errorf("%s: Cache-Control = %q", label, h.Get("Cache-Control"))
	}
}

func TestShow_ValidLinkRendersThePageWithSafeHeaders(t *testing.T) {
	f := newFixture(t)
	c := f.create(t, "docA", "7d")
	rec := getPublic(publicRouter(f), c.Token, "10.0.0.1")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	assertPublicHeaders(t, rec, "valid")
	p := decodePage(t, rec)
	if p.Component != "PublicLink/Doc" || p.Props["title"] != "Doc docA" {
		t.Fatalf("page = %+v", p)
	}
	// No visitor/session data rides along with the public page.
	if auth, _ := p.Props["auth"].(map[string]any); auth != nil && auth["user"] != nil {
		t.Fatalf("public page leaks a user: %v", auth)
	}
	if nav, ok := p.Props["nav"].(map[string]any); ok {
		if perms, _ := nav["permissions"].([]any); len(perms) != 0 {
			t.Fatalf("public page leaks permissions: %v", perms)
		}
	}
}

func TestShow_EveryDeadLinkLooksIdentical(t *testing.T) {
	f := newFixture(t)
	ctxA := ctxFor("orgA", "u1", "admin")
	expired := f.create(t, "docA", "1d")
	revoked := f.create(t, "docA", "7d")
	if err := f.svc.Revoke(ctxA, revoked.Link.ID); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(48 * time.Hour)
	unknown, _, _ := plink.Mint()
	h := publicRouter(f)

	var firstBody string
	for name, tok := range map[string]string{
		"expired": expired.Token, "revoked": revoked.Token, "unknown": unknown, "garbage": "garbage",
	} {
		rec := getPublic(h, tok, "10.0.0.2")
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", name, rec.Code)
		}
		assertPublicHeaders(t, rec, name)
		p := decodePage(t, rec)
		if p.Component != "PublicLink/Unavailable" {
			t.Errorf("%s: component %q", name, p.Component)
		}
		// The echoed URL is the only thing allowed to differ.
		body := strings.ReplaceAll(rec.Body.String(), "/p/"+tok, "/p/X")
		if firstBody == "" {
			firstBody = body
		} else if body != firstBody {
			t.Errorf("%s: body differs from the other dead links:\n%s\nvs\n%s", name, body, firstBody)
		}
	}
}

func TestShow_RateLimitPerIP(t *testing.T) {
	f := newFixture(t)
	h := publicRouter(f)
	unknown, _, _ := plink.Mint()
	for i := 0; i < plink.RateLimitPerMin; i++ {
		if rec := getPublic(h, unknown, "10.9.9.9"); rec.Code != http.StatusNotFound {
			t.Fatalf("request %d: %d", i+1, rec.Code)
		}
	}
	if rec := getPublic(h, unknown, "10.9.9.9"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request over the budget: %d, want 429", rec.Code)
	}
	// Another IP has its own budget.
	if rec := getPublic(h, unknown, "10.9.9.10"); rec.Code != http.StatusNotFound {
		t.Fatalf("other IP: %d", rec.Code)
	}
}

// ---- management ------------------------------------------------------------

func manageRouter(f *fixture, role string) http.Handler {
	r := chi.NewRouter()
	// Same order as the real router: the global FormMiddleware consumes JSON
	// bodies into r.Form before any handler runs.
	r.Use(httpx.FormMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: "u1"})
			ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "orgA", UserID: "u1", Role: role})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	RegisterRoutes(r, NewHandler(f.svc))
	return r
}

func manageReq(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// The handler must also work when it is mounted without the FormMiddleware
// (the body is still unread): it parses the JSON itself.
func TestManagement_CreateWithoutFormMiddleware(t *testing.T) {
	f := newFixture(t)
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := authctx.WithUser(req.Context(), authctx.User{ID: "u1"})
			ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "orgA", UserID: "u1", Role: orgctx.RoleAdmin})
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	RegisterRoutes(r, NewHandler(f.svc))

	rec := manageReq(r, http.MethodPost, "/public-links/", `{"resourceType":"doc","resourceId":"docA","duration":"7d"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create without FormMiddleware: %d %s", rec.Code, rec.Body.String())
	}
	if rec := manageReq(r, http.MethodPost, "/public-links/", `{not json`); rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed body: %d, want 400", rec.Code)
	}
}

func TestManagement_MemberGets403OnEveryRoute(t *testing.T) {
	f := newFixture(t)
	c := f.create(t, "docA", "7d")
	h := manageRouter(f, orgctx.RoleMember)
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodGet, "/public-links/?type=doc&id=docA", ""},
		{http.MethodPost, "/public-links/", `{"resourceType":"doc","resourceId":"docA","duration":"7d"}`},
		{http.MethodPost, "/public-links/" + c.Link.ID + "/revoke", ""},
	} {
		if rec := manageReq(h, tc.method, tc.path, tc.body); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: member got %d, want 403", tc.method, tc.path, rec.Code)
		}
	}
	if len(f.repo.links) != 1 {
		t.Fatal("a forbidden request changed data")
	}
}

func TestManagement_AdminCreatesListsAndRevokes(t *testing.T) {
	f := newFixture(t)
	h := manageRouter(f, orgctx.RoleAdmin)

	rec := manageReq(h, http.MethodPost, "/public-links/", `{"resourceType":"doc","resourceId":"docA","duration":"1d"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("create response must not be cacheable: %q", rec.Header().Get("Cache-Control"))
	}
	var created createResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(created.URL, "https://app.test/p/") || created.Link.ID == "" {
		t.Fatalf("created = %+v", created)
	}
	token := strings.TrimPrefix(created.URL, "https://app.test/p/")

	// The listing never carries the token or the URL again.
	rec = manageReq(h, http.MethodGet, "/public-links/?type=doc&id=docA", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), token) || strings.Contains(rec.Body.String(), plink.Hash(token)) ||
		strings.Contains(strings.ToLower(rec.Body.String()), "\"url\"") {
		t.Fatalf("the listing leaks the credential: %s", rec.Body.String())
	}
	var list listResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list.Links) != 1 || list.Links[0].ID != created.Link.ID || list.DefaultDuration != "7d" || len(list.Durations) != 3 {
		t.Fatalf("list = %+v", list)
	}

	if rec = manageReq(h, http.MethodPost, "/public-links/"+created.Link.ID+"/revoke", ""); rec.Code != http.StatusOK {
		t.Fatalf("revoke: %d", rec.Code)
	}
	if _, err := f.svc.Resolve(context.Background(), token); err != ErrUnavailable {
		t.Fatalf("revoked link still resolves: %v", err)
	}
}

func TestManagement_ErrorMapping(t *testing.T) {
	f := newFixture(t)
	h := manageRouter(f, orgctx.RoleOwner)
	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"bad json", http.MethodPost, "/public-links/", `{`, http.StatusBadRequest},
		{"unknown type", http.MethodPost, "/public-links/", `{"resourceType":"x","resourceId":"docA","duration":"1d"}`, http.StatusBadRequest},
		{"bad duration", http.MethodPost, "/public-links/", `{"resourceType":"doc","resourceId":"docA","duration":"forever"}`, http.StatusUnprocessableEntity},
		{"resource of another org", http.MethodPost, "/public-links/", `{"resourceType":"doc","resourceId":"docB","duration":"1d"}`, http.StatusNotFound},
		{"revoke unknown id", http.MethodPost, "/public-links/nope/revoke", ``, http.StatusNotFound},
		{"list unknown type", http.MethodGet, "/public-links/?type=x&id=1", ``, http.StatusBadRequest},
	}
	for _, tc := range cases {
		if rec := manageReq(h, tc.method, tc.path, tc.body); rec.Code != tc.want {
			t.Errorf("%s: %d, want %d (%s)", tc.name, rec.Code, tc.want, rec.Body.String())
		}
	}
}
