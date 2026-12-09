package apiv1_test

// End-to-end tests of /api/v1 against PostgreSQL: real API-key middleware, real
// client service and repository, two organizations. Skipped without a database.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/apiv1"
	"github.com/Overrid3CL/opencarrito/internal/feature/client"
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
	repo    *client.PostgresRepository
	a, b    scope.Scope
	keyRW   string // org A, read_write
	keyRO   string // org A, read
	keyB    string // org B, read_write
	bClient client.ClientDetail
	aClient client.ClientDetail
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
	orgB, userB := testdb.SeedOrg(t, db)
	for _, m := range [][2]string{{orgA, userA}, {orgB, userB}} {
		if _, err := db.Exec(`INSERT INTO organization_members (id, organization_id, user_id, role, created_at) VALUES ($1,$2,$3,'owner',$4)`,
			uuid.NewString(), m[0], m[1], time.Now().UTC()); err != nil {
			t.Fatal(err)
		}
	}
	keys := apikey.NewService(apikey.NewPostgresRepository(db))
	mk := func(org, user, sc string) string {
		c, err := keys.Create(ownerCtx(org, user), apikey.CreateInput{Name: "t", Scope: sc})
		if err != nil {
			t.Fatal(err)
		}
		return c.Plaintext
	}
	repo := client.NewPostgresRepository(db)
	svc := client.NewService(repo, client.ServiceOptions{})
	auth := apikey.NewAuthenticator(keys, apikey.AuthOptions{PerKeyPerMin: 10000, PerIPPerMin: 100000})

	r := chi.NewRouter()
	r.Use(appmw.RequestID)
	r.Use(httpx.FormMiddleware) // as in production: must not eat /api bodies
	apiv1.RegisterRoutes(r, apiv1.NewHandler(svc, nil), auth.Middleware)

	e := &env{
		db: db, handler: r, repo: repo,
		a: scope.Scope{UserID: userA, OrgID: orgA}, b: scope.Scope{UserID: userB, OrgID: orgB},
		keyRW: mk(orgA, userA, apikey.ScopeReadWrite), keyRO: mk(orgA, userA, apikey.ScopeRead), keyB: mk(orgB, userB, apikey.ScopeReadWrite),
	}
	seed := func(sc scope.Scope, name, notes string) client.ClientDetail {
		email := "c-" + uuid.NewString()[:6] + "@test.local"
		d, err := repo.CreateBundle(context.Background(), sc,
			client.Client{ID: uuid.NewString(), ClientType: "empresa", Name: name, LegalName: name + " SpA", TaxID: "76086428-5",
				PrimaryAddress: "{}", Status: client.StatusActive, InternalNotes: notes, CustomData: "{}", PrimaryContactEmail: email},
			[]client.Location{{ID: uuid.NewString(), Name: "Sede " + name, ServiceAddress: "{}", BillingAddress: "{}", InternalNotes: "nota sede " + notes, CustomData: "{}", BillingSameAsService: true}},
			[]client.Contact{{ID: uuid.NewString(), Name: "Contacto " + name, Email: email, CustomData: "{}"}})
		if err != nil {
			t.Fatalf("seed client: %v", err)
		}
		return d
	}
	e.aClient = seed(e.a, "Cliente A "+uuid.NewString()[:6], "SECRETO-INTERNO-A")
	e.bClient = seed(e.b, "Cliente B "+uuid.NewString()[:6], "SECRETO-INTERNO-B")
	return e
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

func (r resp) errFields(t *testing.T) map[string]any {
	t.Helper()
	e, _ := r.json(t)["error"].(map[string]any)
	f, _ := e["fields"].(map[string]any)
	return f
}

func newClientBody(name string) map[string]any {
	return map[string]any{
		"type": "empresa", "name": name, "legal_name": name + " SpA", "tax_id": "76.086.428-5",
		"address":         map[string]any{"street_1": "Av. Providencia 123", "city": "Santiago", "country": "cl"},
		"primary_contact": map[string]any{"name": "Ana", "email": "ana@empresa.cl", "phone": "+56911112222"},
		"locations": []map[string]any{{
			"name": "Casa matriz", "address": map[string]any{"street_1": "Av. Providencia 123", "country": "CL"},
		}},
	}
}

func TestAPI_Unauthenticated(t *testing.T) {
	e := setup(t)
	for _, p := range []string{"/api/v1/me", "/api/v1/clients", "/api/v1/clients/" + e.aClient.Client.ID, "/api/v1/nope", "/api/v1/openapi.yaml"} {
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
	// A browser session cookie is not a credential for the API.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.AddCookie(&http.Cookie{Name: "opencarrito_session", Value: "whatever"})
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("cookie-only request: status %d want 401", rec.Code)
	}
	// Mutations without a key are rejected before touching any handler.
	e.call(http.MethodPost, "/api/v1/clients", "", newClientBody("X")).wantStatus(t, 401)
}

func TestAPI_NotFoundAndMethodNotAllowedAreJSON(t *testing.T) {
	e := setup(t)
	r := e.call(http.MethodGet, "/api/v1/nope", e.keyRW, nil)
	r.wantStatus(t, 404)
	if c := r.errCode(t); c != "not_found" {
		t.Errorf("code %q", c)
	}
	r = e.call(http.MethodDelete, "/api/v1/clients/"+e.aClient.Client.ID, e.keyRW, nil)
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

func TestAPI_ClientLifecycle(t *testing.T) {
	e := setup(t)

	// Create.
	r := e.call(http.MethodPost, "/api/v1/clients", e.keyRW, newClientBody("Acme API"))
	r.wantStatus(t, 201)
	created := r.json(t)["data"].(map[string]any)
	id := created["id"].(string)
	if r.Header().Get("Location") != "/api/v1/clients/"+id {
		t.Errorf("Location header %q", r.Header().Get("Location"))
	}
	if created["name"] != "Acme API" || created["type"] != "empresa" || created["status"] != "active" || created["tax_id"] == "" {
		t.Errorf("unexpected created client: %v", created)
	}
	if addr := created["address"].(map[string]any); addr["country"] != "CL" {
		t.Errorf("country must be normalized to upper case: %v", addr)
	}
	if locs := created["locations"].([]any); len(locs) != 1 {
		t.Errorf("locations: %v", locs)
	}

	// The effective actor is the key's creator and the client belongs to org A.
	var orgID, createdBy string
	if err := e.db.QueryRow(`SELECT org_id, created_by FROM clients WHERE id = $1`, id).Scan(&orgID, &createdBy); err != nil {
		t.Fatal(err)
	}
	if orgID != e.a.OrgID || createdBy != e.a.UserID {
		t.Errorf("client org/actor = %s/%s, want %s/%s", orgID, createdBy, e.a.OrgID, e.a.UserID)
	}

	// Get.
	r = e.call(http.MethodGet, "/api/v1/clients/"+id, e.keyRO, nil)
	r.wantStatus(t, 200)

	// List with search + pagination meta.
	r = e.call(http.MethodGet, "/api/v1/clients?q=Acme+API&per_page=5", e.keyRO, nil)
	r.wantStatus(t, 200)
	body := r.json(t)
	items := body["data"].([]any)
	meta := body["meta"].(map[string]any)
	if len(items) != 1 || meta["total"].(float64) != 1 || meta["per_page"].(float64) != 5 || meta["page"].(float64) != 1 || meta["total_pages"].(float64) != 1 {
		t.Errorf("list: items=%d meta=%v", len(items), meta)
	}
	r = e.call(http.MethodGet, "/api/v1/clients?per_page=1&page=2", e.keyRO, nil)
	r.wantStatus(t, 200)
	if m := r.json(t)["meta"].(map[string]any); m["total"].(float64) != 2 || m["total_pages"].(float64) != 2 {
		t.Errorf("pagination meta: %v", m)
	}
	r = e.call(http.MethodGet, "/api/v1/clients?type=persona_natural", e.keyRO, nil)
	r.wantStatus(t, 200)
	if n := len(r.json(t)["data"].([]any)); n != 0 {
		t.Errorf("type filter: %d items, want 0", n)
	}

	// Partial update: only the name; everything else is preserved.
	r = e.call(http.MethodPatch, "/api/v1/clients/"+id, e.keyRW, map[string]any{"name": "Acme Renombrada"})
	r.wantStatus(t, 200)
	upd := r.json(t)["data"].(map[string]any)
	if upd["name"] != "Acme Renombrada" || upd["tax_id"] != created["tax_id"] || upd["legal_name"] != created["legal_name"] {
		t.Errorf("PATCH must keep omitted fields: %v", upd)
	}
	if len(upd["locations"].([]any)) != 1 || upd["primary_contact"].(map[string]any)["email"] != "ana@empresa.cl" {
		t.Errorf("PATCH lost nested data: %v", upd)
	}

	// Locations/contacts, when sent, replace the list.
	r = e.call(http.MethodPatch, "/api/v1/clients/"+id, e.keyRW, map[string]any{"locations": []any{}})
	r.wantStatus(t, 200)
	if n := len(r.json(t)["data"].(map[string]any)["locations"].([]any)); n != 0 {
		t.Errorf("locations should have been replaced by an empty list, got %d", n)
	}

	// Archive -> excluded from the list, editing is a 409, restore brings it back.
	r = e.call(http.MethodPost, "/api/v1/clients/"+id+"/archive", e.keyRW, nil)
	r.wantStatus(t, 200)
	if r.json(t)["data"].(map[string]any)["status"] != "archived" {
		t.Error("archive must return the archived client")
	}
	e.call(http.MethodPost, "/api/v1/clients/"+id+"/archive", e.keyRW, nil).wantStatus(t, 200) // idempotent
	r = e.call(http.MethodGet, "/api/v1/clients?q=Renombrada", e.keyRO, nil)
	if n := len(r.json(t)["data"].([]any)); n != 0 {
		t.Errorf("archived client must not be listed, got %d", n)
	}
	e.call(http.MethodGet, "/api/v1/clients/"+id, e.keyRO, nil).wantStatus(t, 200)
	r = e.call(http.MethodPatch, "/api/v1/clients/"+id, e.keyRW, map[string]any{"name": "No debería"})
	r.wantStatus(t, 409)
	if c := r.errCode(t); c != "client_archived" {
		t.Errorf("code %q", c)
	}
	r = e.call(http.MethodPost, "/api/v1/clients/"+id+"/restore", e.keyRW, nil)
	r.wantStatus(t, 200)
	if r.json(t)["data"].(map[string]any)["status"] != "active" {
		t.Error("restore must return the active client")
	}
}

func TestAPI_ReadScopeCannotWrite(t *testing.T) {
	e := setup(t)
	id := e.aClient.Client.ID
	before := e.aClient.Client.Name
	cases := []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/api/v1/clients", newClientBody("Intruso")},
		{http.MethodPatch, "/api/v1/clients/" + id, map[string]any{"name": "Hackeado"}},
		{http.MethodPost, "/api/v1/clients/" + id + "/archive", nil},
		{http.MethodPost, "/api/v1/clients/" + id + "/restore", nil},
	}
	for _, tc := range cases {
		r := e.call(tc.method, tc.path, e.keyRO, tc.body)
		r.wantStatus(t, 403)
		if c := r.errCode(t); c != "insufficient_scope" {
			t.Errorf("%s %s: code %q", tc.method, tc.path, c)
		}
	}
	got, err := e.repo.GetDetail(context.Background(), e.a, id)
	if err != nil || got.Client.Name != before || got.Client.Status != client.StatusActive {
		t.Fatalf("a read key changed data: %+v %v", got.Client, err)
	}
	if _, total, _ := e.repo.List(context.Background(), e.a, client.Filter{Page: 1, Query: "Intruso"}); total != 0 {
		t.Fatal("a read key created a client")
	}
}

func TestAPI_ValidationAndBadRequests(t *testing.T) {
	e := setup(t)

	r := e.call(http.MethodPost, "/api/v1/clients", e.keyRW, map[string]any{"type": "empresa"})
	r.wantStatus(t, 422)
	if c := r.errCode(t); c != "validation_failed" {
		t.Errorf("code %q", c)
	}
	if _, ok := r.errFields(t)["name"]; !ok {
		t.Errorf("fields must include name: %v", r.errFields(t))
	}

	bad := newClientBody("Sin rut")
	delete(bad, "tax_id")
	r = e.call(http.MethodPost, "/api/v1/clients", e.keyRW, bad)
	r.wantStatus(t, 422)
	if _, ok := r.errFields(t)["tax_id"]; !ok {
		t.Errorf("fields must include tax_id: %v", r.errFields(t))
	}

	wrongType := newClientBody("Tipo")
	wrongType["type"] = "fundacion"
	r = e.call(http.MethodPost, "/api/v1/clients", e.keyRW, wrongType)
	r.wantStatus(t, 422)
	if _, ok := r.errFields(t)["type"]; !ok {
		t.Errorf("fields must use API names (type): %v", r.errFields(t))
	}

	for _, q := range []string{"page=0", "page=abc", "per_page=1000", "type=otro"} {
		r = e.call(http.MethodGet, "/api/v1/clients?"+q, e.keyRO, nil)
		r.wantStatus(t, 422)
		r.errCode(t)
	}

	// Unknown fields are rejected, notably the internal ones that are not exposed.
	withNotes := newClientBody("Notas")
	withNotes["internal_notes"] = "x"
	r = e.call(http.MethodPost, "/api/v1/clients", e.keyRW, withNotes)
	r.wantStatus(t, 400)
	if c := r.errCode(t); c != "bad_request" {
		t.Errorf("code %q", c)
	}

	e.call(http.MethodPost, "/api/v1/clients", e.keyRW, "{not json").wantStatus(t, 400)
	empty := e.call(http.MethodPost, "/api/v1/clients", e.keyRW, "")
	empty.wantStatus(t, 400)
	empty.errCode(t)
	e.call(http.MethodPost, "/api/v1/clients", e.keyRW, `{"name":"a"} {"name":"b"}`).wantStatus(t, 400)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/clients", strings.NewReader("name=x"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+e.keyRW)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	if rec.Code != 415 {
		t.Errorf("form content type: status %d want 415", rec.Code)
	}

	huge := `{"name":"` + strings.Repeat("a", 2<<20) + `"}`
	e.call(http.MethodPost, "/api/v1/clients", e.keyRW, huge).wantStatus(t, 413)
}

func TestAPI_InternalNotesAreNeverExposed(t *testing.T) {
	e := setup(t)
	id := e.aClient.Client.ID
	for _, p := range []string{"/api/v1/clients/" + id, "/api/v1/clients?q=" + url.QueryEscape(e.aClient.Client.Name)} {
		r := e.call(http.MethodGet, p, e.keyRW, nil)
		r.wantStatus(t, 200)
		body := r.Body.String()
		for _, leak := range []string{"SECRETO-INTERNO-A", "nota sede", "internal_notes", "custom_data", "created_by", "tax_rate"} {
			if strings.Contains(body, leak) {
				t.Errorf("%s leaks %q: %s", p, leak, body)
			}
		}
	}
	// PATCH keeps the stored internal notes it cannot see.
	e.call(http.MethodPatch, "/api/v1/clients/"+id, e.keyRW, map[string]any{"name": "Renombrado " + uuid.NewString()[:4]}).wantStatus(t, 200)
	got, _ := e.repo.GetDetail(context.Background(), e.a, id)
	if got.Client.InternalNotes != "SECRETO-INTERNO-A" || !strings.Contains(got.Locations[0].InternalNotes, "nota sede") {
		t.Errorf("PATCH wiped internal notes: %q / %q", got.Client.InternalNotes, got.Locations[0].InternalNotes)
	}
}

// Cross-tenant isolation (pattern of client/isolation_test.go): a key of
// organization A never sees nor modifies data of organization B.
func TestAPI_Isolation_KeyOfAcannotTouchB(t *testing.T) {
	e := setup(t)
	bID := e.bClient.Client.ID
	bName := e.bClient.Client.Name

	r := e.call(http.MethodGet, "/api/v1/clients/"+bID, e.keyRW, nil)
	r.wantStatus(t, 404)
	if c := r.errCode(t); c != "not_found" {
		t.Errorf("code %q", c)
	}
	// Same answer as a client that does not exist at all.
	miss := e.call(http.MethodGet, "/api/v1/clients/"+uuid.NewString(), e.keyRW, nil)
	miss.wantStatus(t, 404)
	if miss.Body.String() == "" || strings.Contains(miss.Body.String(), bID) {
		t.Error("missing client response must not reference B")
	}

	e.call(http.MethodPatch, "/api/v1/clients/"+bID, e.keyRW, map[string]any{"name": "Hackeado"}).wantStatus(t, 404)
	e.call(http.MethodPost, "/api/v1/clients/"+bID+"/archive", e.keyRW, nil).wantStatus(t, 404)
	e.call(http.MethodPost, "/api/v1/clients/"+bID+"/restore", e.keyRW, nil).wantStatus(t, 404)

	// Not in A's listing, not even searching its exact name.
	r = e.call(http.MethodGet, "/api/v1/clients?q="+url.QueryEscape(bName), e.keyRW, nil)
	r.wantStatus(t, 200)
	if strings.Contains(r.Body.String(), bID) || r.json(t)["meta"].(map[string]any)["total"].(float64) != 0 {
		t.Errorf("A's list leaked B: %s", r.Body.String())
	}
	r = e.call(http.MethodGet, "/api/v1/clients?per_page=100", e.keyRW, nil)
	if strings.Contains(r.Body.String(), bID) || strings.Contains(r.Body.String(), "SECRETO-INTERNO-B") {
		t.Error("A's full list leaked B")
	}

	// A creating a client reusing B's child ids gets fresh rows in A.
	body := newClientBody("Reusa ids")
	body["locations"] = []map[string]any{{"id": e.bClient.Locations[0].ID, "name": "Sede", "address": map[string]any{"country": "CL"}}}
	r = e.call(http.MethodPost, "/api/v1/clients", e.keyRW, body)
	r.wantStatus(t, 201)
	if r.json(t)["data"].(map[string]any)["locations"].([]any)[0].(map[string]any)["id"] == e.bClient.Locations[0].ID {
		t.Error("A adopted B's location id")
	}

	// B's data is intact...
	got, err := e.repo.GetDetail(context.Background(), e.b, bID)
	if err != nil || got.Client.Name != bName || got.Client.Status != client.StatusActive || got.Client.InternalNotes != "SECRETO-INTERNO-B" {
		t.Fatalf("B was modified: %+v %v", got.Client, err)
	}
	if len(got.Locations) != 1 || got.Locations[0].ID != e.bClient.Locations[0].ID {
		t.Fatalf("B locations were modified: %+v", got.Locations)
	}
	// ...and B's own key sees it.
	e.call(http.MethodGet, "/api/v1/clients/"+bID, e.keyB, nil).wantStatus(t, 200)
	// And B cannot see A's.
	e.call(http.MethodGet, "/api/v1/clients/"+e.aClient.Client.ID, e.keyB, nil).wantStatus(t, 404)
}

func TestAPI_RevokedKeyStopsWorkingImmediately(t *testing.T) {
	e := setup(t)
	keys := apikey.NewService(apikey.NewPostgresRepository(e.db))
	list, err := keys.List(ownerCtx(e.a.OrgID, e.a.UserID))
	if err != nil || len(list) == 0 {
		t.Fatal(err)
	}
	e.call(http.MethodGet, "/api/v1/me", e.keyRW, nil).wantStatus(t, 200)
	for _, k := range list {
		if err := keys.Revoke(ownerCtx(e.a.OrgID, e.a.UserID), k.ID); err != nil {
			t.Fatal(err)
		}
	}
	r := e.call(http.MethodGet, "/api/v1/me", e.keyRW, nil)
	r.wantStatus(t, 401)
	if c := r.errCode(t); c != "api_key_revoked" {
		t.Errorf("code %q", c)
	}
}
