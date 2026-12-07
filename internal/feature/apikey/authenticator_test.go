package apikey

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type apiErr struct {
	Error struct {
		Code      string            `json:"code"`
		Message   string            `json:"message"`
		Fields    map[string]string `json:"fields"`
		RequestID string            `json:"request_id"`
	} `json:"error"`
}

// authHarness wires an Authenticator in front of a handler that reports what the
// downstream code sees (scope, role, API key) and a write-only endpoint.
type authHarness struct {
	svc     *Service
	repo    *memRepo
	handler http.Handler
}

func newAuthHarness(t *testing.T, opts AuthOptions) *authHarness {
	t.Helper()
	svc, repo, _ := newTestService()
	a := NewAuthenticator(svc, opts)
	mux := http.NewServeMux()
	mux.HandleFunc("/whoami", func(w http.ResponseWriter, r *http.Request) {
		sc, err := scope.RequireOrg(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		m, _ := orgctx.OrgMemberFromContext(r.Context())
		k, _ := authctx.APIKeyFromContext(r.Context())
		_ = json.NewEncoder(w).Encode(map[string]string{
			"user": sc.UserID, "org": sc.OrgID, "apikey": sc.APIKeyID, "role": m.Role, "scope": k.Scope,
		})
	})
	mux.Handle("/write", RequireWrite(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))
	return &authHarness{svc: svc, repo: repo, handler: a.Middleware(mux)}
}

func (h *authHarness) do(path, authz string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = "203.0.113.9:1234"
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	return rec
}

func (h *authHarness) mustKey(t *testing.T, org, user, scopeName string, exp *time.Time) CreatedKey {
	t.Helper()
	c, err := h.svc.Create(ctxFor(org, user, "owner"), CreateInput{Name: "k", Scope: scopeName, ExpiresAt: exp})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func decodeErr(t *testing.T, rec *httptest.ResponseRecorder) apiErr {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("error must be JSON, Content-Type=%q body=%q", ct, rec.Body.String())
	}
	var e apiErr
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("error body is not the standard envelope: %v (%s)", err, rec.Body.String())
	}
	if e.Error.Code == "" {
		t.Fatalf("error without code: %s", rec.Body.String())
	}
	return e
}

func TestAuthenticator_Rejections(t *testing.T) {
	h := newAuthHarness(t, AuthOptions{})
	valid := h.mustKey(t, "org1", "u1", ScopeRead, nil)
	revoked := h.mustKey(t, "org1", "u1", ScopeRead, nil)
	if err := h.svc.Revoke(ctxFor("org1", "u1", "owner"), revoked.Key.ID); err != nil {
		t.Fatal(err)
	}
	soon := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC).Add(time.Minute)
	expiring := h.mustKey(t, "org1", "u1", ScopeRead, &soon)
	h.svc.SetClock(func() time.Time { return soon.Add(time.Hour) })
	unknown, _, _, _ := GenerateKey()

	cases := []struct {
		name, header, code string
		status             int
	}{
		{"no header", "", "missing_api_key", 401},
		{"wrong scheme", "Basic " + valid.Plaintext, "missing_api_key", 401},
		{"empty bearer", "Bearer ", "missing_api_key", 401},
		{"malformed key", "Bearer not-a-key", "invalid_api_key", 401},
		{"session-like token", "Bearer 0123456789abcdef0123456789abcdef", "invalid_api_key", 401},
		{"unknown key", "Bearer " + unknown, "invalid_api_key", 401},
		{"revoked key", "Bearer " + revoked.Plaintext, "api_key_revoked", 401},
		{"expired key", "Bearer " + expiring.Plaintext, "api_key_expired", 401},
	}
	for _, tc := range cases {
		rec := h.do("/whoami", tc.header)
		if rec.Code != tc.status {
			t.Errorf("%s: status %d want %d (%s)", tc.name, rec.Code, tc.status, rec.Body.String())
			continue
		}
		if got := decodeErr(t, rec).Error.Code; got != tc.code {
			t.Errorf("%s: code %q want %q", tc.name, got, tc.code)
		}
		if rec.Header().Get("WWW-Authenticate") == "" {
			t.Errorf("%s: missing WWW-Authenticate", tc.name)
		}
	}
}

func TestAuthenticator_InjectsOrgScopeActorAndKey(t *testing.T) {
	h := newAuthHarness(t, AuthOptions{})
	k := h.mustKey(t, "org1", "creator-1", ScopeRead, nil)

	// Scheme is case-insensitive, key used as-is.
	rec := h.do("/whoami", "bearer "+k.Plaintext)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	want := map[string]string{
		"user": "creator-1", "org": "org1", "apikey": k.Key.ID, "role": orgctx.RoleAPIKey, "scope": ScopeRead,
	}
	for key, w := range want {
		if got[key] != w {
			t.Errorf("%s = %q, want %q (full: %v)", key, got[key], w, got)
		}
	}
}

func TestRequireWrite_ScopeEnforcement(t *testing.T) {
	h := newAuthHarness(t, AuthOptions{})
	ro := h.mustKey(t, "org1", "u1", ScopeRead, nil)
	rw := h.mustKey(t, "org1", "u1", ScopeReadWrite, nil)

	rec := h.do("/write", "Bearer "+ro.Plaintext)
	if rec.Code != http.StatusForbidden || decodeErr(t, rec).Error.Code != "insufficient_scope" {
		t.Fatalf("read key on write route: %d %s", rec.Code, rec.Body.String())
	}
	if rec := h.do("/write", "Bearer "+rw.Plaintext); rec.Code != http.StatusNoContent {
		t.Fatalf("read_write key: status %d", rec.Code)
	}
	// Reads stay allowed for the read-only key.
	if rec := h.do("/whoami", "Bearer "+ro.Plaintext); rec.Code != http.StatusOK {
		t.Fatalf("read key on read route: status %d", rec.Code)
	}
}

func TestAuthenticator_RateLimitPerKeyNotPerIP(t *testing.T) {
	h := newAuthHarness(t, AuthOptions{Limiter: ratelimit.NewMemory(), PerKeyPerMin: 3})
	a := h.mustKey(t, "org1", "u1", ScopeRead, nil)
	b := h.mustKey(t, "org2", "u2", ScopeRead, nil)

	for i := 0; i < 3; i++ {
		if rec := h.do("/whoami", "Bearer "+a.Plaintext); rec.Code != http.StatusOK {
			t.Fatalf("request %d: status %d", i+1, rec.Code)
		}
	}
	rec := h.do("/whoami", "Bearer "+a.Plaintext)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("4th request: status %d want 429", rec.Code)
	}
	if c := decodeErr(t, rec).Error.Code; c != "rate_limited" {
		t.Fatalf("code %q", c)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("429 must carry Retry-After")
	}
	// Same IP, different key: its own budget, untouched by A's exhaustion.
	if rec := h.do("/whoami", "Bearer "+b.Plaintext); rec.Code != http.StatusOK {
		t.Fatalf("other key from the same IP must not be limited: status %d", rec.Code)
	}
}

func TestAuthenticator_IPFloodGuardIsJSON(t *testing.T) {
	h := newAuthHarness(t, AuthOptions{PerKeyPerMin: 100, PerIPPerMin: 2})
	var last *httptest.ResponseRecorder
	for i := 0; i < 3; i++ {
		last = h.do("/whoami", "Bearer nope")
	}
	if last.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d want 429", last.Code)
	}
	if c := decodeErr(t, last).Error.Code; c != "rate_limited" {
		t.Fatalf("code %q", c)
	}
}
