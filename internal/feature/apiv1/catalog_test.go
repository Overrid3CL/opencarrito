package apiv1_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/apiv1"
	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestSoloClavesConPermisoDeEscritura_ClaveDeSoloLectura(t *testing.T) {
	e := newCatalogEnv(t)
	res := e.call(http.MethodPut, "/api/v1/catalog", e.read, `{"products":[{"id":"a","name":"A","price":1000}]}`)
	if res.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403: %s", res.Code, res.Body.String())
	}
}

func TestSoloClavesConPermisoDeEscritura_SinClave(t *testing.T) {
	e := newCatalogEnv(t)
	res := e.call(http.MethodPut, "/api/v1/catalog", "", `{"products":[{"id":"a","name":"A","price":1000}]}`)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401: %s", res.Code, res.Body.String())
	}
	res = e.call(http.MethodGet, "/api/v1/catalog", "", nil)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("GET sin clave status %d: %s", res.Code, res.Body.String())
	}
}

func TestLecturaDelCatalogo_SoloActivos(t *testing.T) {
	e := newCatalogEnv(t)
	put := e.call(http.MethodPut, "/api/v1/catalog", e.write, twoProducts())
	if put.Code != http.StatusOK {
		t.Fatalf("put %d %s", put.Code, put.Body.String())
	}
	e.call(http.MethodPut, "/api/v1/catalog", e.write, `{"products":[{"id":"polera-negra","name":"Polera negra","price":13990}]}`)
	res := e.call(http.MethodGet, "/api/v1/catalog", e.read, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("status %d %s", res.Code, res.Body.String())
	}
	var body struct {
		Data  []map[string]any `json:"data"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 1 || len(body.Data) != 1 || body.Data[0]["id"] != "polera-negra" {
		t.Fatalf("activos = %+v", body)
	}
}

func TestLecturaDelCatalogo_ConArchivados(t *testing.T) {
	e := newCatalogEnv(t)
	e.call(http.MethodPut, "/api/v1/catalog", e.write, twoProducts())
	e.call(http.MethodPut, "/api/v1/catalog", e.write, `{"products":[{"id":"polera-negra","name":"Polera negra","price":13990}]}`)
	res := e.call(http.MethodGet, "/api/v1/catalog?include_archived=true", e.read, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("status %d %s", res.Code, res.Body.String())
	}
	var body struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Data) != 2 {
		t.Fatalf("quiere ambos, got %d", len(body.Data))
	}
	var archived any
	for _, p := range body.Data {
		if p["id"] == "polera-blanca" {
			archived = p["archived_at"]
		}
	}
	if archived == nil || archived == "" {
		t.Fatalf("el archivado no trae archived_at: %+v", body.Data)
	}
}

func TestValidacionTodoONada_NoModificaElCatalogo(t *testing.T) {
	e := newCatalogEnv(t)
	if res := e.call(http.MethodPut, "/api/v1/catalog", e.write, twoProducts()); res.Code != http.StatusOK {
		t.Fatal(res.Body.String())
	}
	bad := e.call(http.MethodPut, "/api/v1/catalog", e.write, `{"products":[
		{"id":"a","name":"A","price":1000},
		{"id":"b","name":"B","price":"12.990"},
		{"id":"c","name":"C","price":1000}
	]}`)
	if bad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d %s", bad.Code, bad.Body.String())
	}
	res := e.call(http.MethodGet, "/api/v1/catalog", e.read, nil)
	var body struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 2 {
		t.Fatalf("el catálogo cambió: total %d", body.Total)
	}
}

func twoProducts() string {
	return `{"products":[
		{"id":"polera-negra","name":"Polera negra","price":12990},
		{"id":"polera-blanca","name":"Polera blanca","price":11990}
	]}`
}

type catalogEnv struct {
	handler http.Handler
	read    string
	write   string
}

func newCatalogEnv(t *testing.T) *catalogEnv {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	orgID, userID := testdb.SeedOrg(t, db)
	if _, err := db.Exec(`INSERT INTO organization_members (id, organization_id, user_id, role, created_at) VALUES ($1,$2,$3,'owner',$4)`,
		uuid.NewString(), orgID, userID, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleOwner})
	keys := apikey.NewService(apikey.NewPostgresRepository(db))
	mk := func(scope string) string {
		c, err := keys.Create(ctx, apikey.CreateInput{Name: scope, Scope: scope})
		if err != nil {
			t.Fatal(err)
		}
		return c.Plaintext
	}
	cat := catalog.NewService(catalog.NewPostgresRepository(db))
	auth := apikey.NewAuthenticator(keys, apikey.AuthOptions{PerKeyPerMin: 10000, PerIPPerMin: 100000})
	r := chi.NewRouter()
	r.Use(appmw.RequestID)
	r.Use(httpx.FormMiddleware)
	apiv1.RegisterRoutes(r, apiv1.NewHandler(nil, cat), auth.Middleware)
	return &catalogEnv{handler: r, read: mk(apikey.ScopeRead), write: mk(apikey.ScopeReadWrite)}
}

func (e *catalogEnv) call(method, path, key string, body any) *httptest.ResponseRecorder {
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
	return rec
}
