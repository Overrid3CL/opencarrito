package apiv1_test

// End-to-end tests of /api/v1 against PostgreSQL: real API-key middleware.
// Skipped without a database.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/apiv1"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type env struct {
	db      *sql.DB
	handler http.Handler
	a       scope.Scope
	keyRW   string
	keyRO   string
}

func ownerCtx(orgID, userID string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleOwner})
}

func setup(t *testing.T) *env {
	t.Helper()
	db := testdb.OpenTest(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgA, userA := testdb.SeedOrg(t, db)
	if _, err := db.Exec(`INSERT INTO organization_members (id, organization_id, user_id, role, created_at) VALUES ($1,$2,$3,'owner',$4)`,
		uuid.NewString(), orgA, userA, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	keys := apikey.NewService(apikey.NewPostgresRepository(db))
	mk := func(org, user, sc string) string {
		c, err := keys.Create(ownerCtx(org, user), apikey.CreateInput{Name: "t", Scope: sc})
		if err != nil {
			t.Fatal(err)
		}
		return c.Plaintext
	}
	auth := apikey.NewAuthenticator(keys, apikey.AuthOptions{PerKeyPerMin: 10000, PerIPPerMin: 100000})

	r := chi.NewRouter()
	r.Use(appmw.RequestID)
	r.Use(httpx.FormMiddleware)
	apiv1.RegisterRoutes(r, apiv1.NewHandler(nil), auth.Middleware)

	return &env{
		db: db, handler: r,
		a:     scope.Scope{UserID: userA, OrgID: orgA},
		keyRW: mk(orgA, userA, apikey.ScopeReadWrite),
		keyRO: mk(orgA, userA, apikey.ScopeRead),
	}
}

type resp struct {
	*httptest.ResponseRecorder
}

func (e *env) call(method, path, key string, body any) resp {
	var rd *bytes.Reader
	switch b := body.(type) {
	case nil:
		rd = bytes.NewReader(nil)
	case string:
		rd = bytes.NewReader([]byte(b))
	default:
		raw, _ := json.Marshal(b)
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return resp{rec}
}

func (r resp) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &m); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, r.Body.String())
	}
	return m
}

func (r resp) wantStatus(t *testing.T, want int) {
	t.Helper()
	if r.Code != want {
		t.Fatalf("status %d, want %d: %s", r.Code, want, r.Body.String())
	}
}

func (r resp) errCode(t *testing.T) string {
	t.Helper()
	if ct := r.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("error must be JSON, got Content-Type %q: %s", ct, r.Body.String())
	}
	e, _ := r.json(t)["error"].(map[string]any)
	code, _ := e["code"].(string)
	if code == "" {
		t.Fatalf("not the standard error envelope: %s", r.Body.String())
	}
	return code
}

func TestAPI_Unauthenticated(t *testing.T) {
	e := setup(t)
	for _, p := range []string{"/api/v1/me", "/api/v1/catalog", "/api/v1/nope", "/api/v1/openapi.yaml"} {
		r := e.call(http.MethodGet, p, "", nil)
		r.wantStatus(t, 401)
		if c := r.errCode(t); c != "missing_api_key" {
			t.Errorf("%s: code %q", p, c)
		}
	}
	r := e.call(http.MethodGet, "/api/v1/me", "ak_"+strings.Repeat("A", 43), nil)
	r.wantStatus(t, 401)
	if c := r.errCode(t); c != "invalid_api_key" {
		t.Errorf("unknown key: code %q", c)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.AddCookie(&http.Cookie{Name: "opencarrito_session", Value: "whatever"})
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("cookie-only request: status %d want 401", rec.Code)
	}
	e.call(http.MethodPut, "/api/v1/catalog", "", `{"products":[]}`).wantStatus(t, 401)
}

func TestAPI_NotFoundAndMethodNotAllowedAreJSON(t *testing.T) {
	e := setup(t)
	r := e.call(http.MethodGet, "/api/v1/nope", e.keyRW, nil)
	r.wantStatus(t, 404)
	if c := r.errCode(t); c != "not_found" {
		t.Errorf("code %q", c)
	}
	r = e.call(http.MethodDelete, "/api/v1/catalog", e.keyRW, nil)
	r.wantStatus(t, 405)
	if c := r.errCode(t); c != "method_not_allowed" {
		t.Errorf("code %q", c)
	}
	if rid := r.json(t)["error"].(map[string]any)["request_id"]; rid == "" || rid == nil {
		t.Error("errors must echo the request id")
	}
}

func TestAPI_MeAndSpec(t *testing.T) {
	e := setup(t)
	r := e.call(http.MethodGet, "/api/v1/me", e.keyRO, nil)
	r.wantStatus(t, 200)
	data := r.json(t)["data"].(map[string]any)
	org := data["organization"].(map[string]any)
	key := data["api_key"].(map[string]any)
	if org["id"] != e.a.OrgID {
		t.Errorf("organization id %v want %s", org["id"], e.a.OrgID)
	}
	if key["scope"] != "read" || !strings.HasPrefix(key["prefix"].(string), "ak_") {
		t.Errorf("api_key data: %v", key)
	}
	if strings.Contains(r.Body.String(), e.keyRO) {
		t.Error("/me must never echo the secret")
	}

	r = e.call(http.MethodGet, "/api/v1/openapi.yaml", e.keyRO, nil)
	r.wantStatus(t, 200)
	if !strings.Contains(r.Body.String(), "openapi: 3.1") {
		t.Error("spec not served")
	}
}
