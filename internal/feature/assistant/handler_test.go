package assistant

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/go-chi/chi/v5"
)

func memberCtxReq(role, body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/assistant/generate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := authctx.WithUser(req.Context(), authctx.User{ID: "u1"})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: "o1", UserID: "u1", Role: role})
	return req.WithContext(ctx)
}

func routerFor(f fixture, limiter ratelimit.Limiter, perMin int) http.Handler {
	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(f.svc), limiter, perMin)
	return r
}

func do(h http.Handler, req *http.Request) (*httptest.ResponseRecorder, map[string]any) {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

const goodBody = `{"useCase":"client_summary","referenceId":"c1"}`

func TestHandler_GenerateOK(t *testing.T) {
	f := newFixture(t, nil)
	rec, out := do(routerFor(f, nil, 0), memberCtxReq(orgctx.RoleAdmin, goodBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if out["text"] != "borrador" || out["disclaimer"] == "" {
		t.Fatalf("body: %v", out)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("headers: %v", rec.Header())
	}
}

func TestHandler_PermissionRequired(t *testing.T) {
	f := newFixture(t, nil)
	h := routerFor(f, nil, 0)
	// El rol member no tiene assistant.use; el 403 es JSON, no la página de Inertia.
	rec, out := do(h, memberCtxReq(orgctx.RoleMember, goodBody))
	if rec.Code != http.StatusForbidden || out["error"] != "forbidden" {
		t.Fatalf("member: %d %v", rec.Code, out)
	}
	rec, _ = do(h, memberCtxReq(orgctx.RoleAPIKey, goodBody))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("api key role: %d", rec.Code)
	}
	rec, _ = do(h, memberCtxReq(orgctx.RoleOwner, goodBody))
	if rec.Code != http.StatusOK {
		t.Fatalf("owner: %d", rec.Code)
	}
	noMember := httptest.NewRequest(http.MethodPost, "/assistant/generate", strings.NewReader(goodBody))
	if rec, _ = do(h, noMember); rec.Code != http.StatusForbidden {
		t.Fatalf("no member: %d", rec.Code)
	}
	if f.llm.calls != 1 {
		t.Errorf("provider calls = %d, want only the owner's", f.llm.calls)
	}
}

func TestHandler_ErrorMapping(t *testing.T) {
	type tc struct {
		name   string
		setup  func(f fixture)
		body   string
		status int
		code   string
	}
	cases := []tc{
		{"invalid use case", nil, `{"useCase":"x","referenceId":"c1"}`, 400, "invalid_use_case"},
		{"missing reference", nil, `{"useCase":"client_summary"}`, 400, "reference_required"},
		{"bad json", nil, `{nope`, 400, "invalid_body"},
		{"not found", func(f fixture) { f.src.err = ErrNotFound }, goodBody, 404, "not_found"},
		{"cap reached", func(f fixture) {
			f.svc.caps = FixedCap(1)
			f.repo.rows = []UsageRecord{{OrgID: "o1", CreatedAt: fixedNow}}
		}, goodBody, 429, "monthly_cap_reached"},
		{"provider retryable", func(f fixture) { f.llm.err = NewRetryableError(errors.New("x")) }, goodBody, 503, "provider_unavailable"},
		{"provider permanent", func(f fixture) { f.llm.err = NewPermanentError(errors.New("x")) }, goodBody, 502, "provider_rejected"},
		{"internal", func(f fixture) { f.src.err = errors.New("boom") }, goodBody, 500, "internal"},
	}
	for _, c := range cases {
		f := newFixture(t, nil)
		if c.setup != nil {
			c.setup(f)
		}
		rec, out := do(routerFor(f, nil, 0), memberCtxReq(orgctx.RoleAdmin, c.body))
		if rec.Code != c.status || out["error"] != c.code || out["message"] == "" {
			t.Errorf("%s: %d %v", c.name, rec.Code, out)
		}
		if strings.Contains(rec.Body.String(), "boom") {
			t.Errorf("%s: internal error text leaked", c.name)
		}
	}
}

func TestHandler_DisabledModuleRegistersNoRoutes(t *testing.T) {
	svc := NewService(&memRepo{}, ServiceOptions{}) // sin driver
	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(svc), nil, 0)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, memberCtxReq(orgctx.RoleAdmin, goodBody))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rec.Code)
	}
	RegisterRoutes(r, nil, nil, 0) // handler nil no debe entrar en pánico
}

func TestHandler_Generate_DisabledServiceAnswers404JSON(t *testing.T) {
	svc := NewService(&memRepo{}, ServiceOptions{})
	rec, out := do(http.HandlerFunc(NewHandler(svc).Generate), memberCtxReq(orgctx.RoleAdmin, goodBody))
	if rec.Code != http.StatusNotFound || out["error"] != "assistant_disabled" {
		t.Fatalf("%d %v", rec.Code, out)
	}
}

func TestHandler_RateLimitPerUser(t *testing.T) {
	f := newFixture(t, nil)
	h := routerFor(f, ratelimit.NewMemory(), 2)
	for i := 0; i < 2; i++ {
		if rec, _ := do(h, memberCtxReq(orgctx.RoleAdmin, goodBody)); rec.Code != http.StatusOK {
			t.Fatalf("request %d: %d", i, rec.Code)
		}
	}
	rec, out := do(h, memberCtxReq(orgctx.RoleAdmin, goodBody))
	if rec.Code != http.StatusTooManyRequests || out["error"] != "too_many_requests" {
		t.Fatalf("third request: %d %v", rec.Code, out)
	}
	// Otro usuario tiene su propio presupuesto.
	other := memberCtxReq(orgctx.RoleAdmin, goodBody)
	ctx := authctx.WithUser(other.Context(), authctx.User{ID: "u2"})
	if rec, _ := do(h, other.WithContext(ctx)); rec.Code != http.StatusOK {
		t.Fatalf("other user: %d", rec.Code)
	}
}
