package client_test

// Tests de aislamiento entre tenants (patrón a copiar en cada feature nuevo con
// datos de organización): dos organizaciones A y B, y un usuario de A que intenta
// leer, listar, editar, archivar/restaurar o referenciar datos de B. Todo debe
// responder como "no encontrado" (sin filtrar existencia) y los datos de B deben
// quedar intactos. Requieren la BD de tests (se saltan si no está disponible).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/Overrid3CL/opencarrito/internal/platform/security"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func init() {
	_ = inertia.Init(config.Config{})
}

type twoOrgs struct {
	db      *sql.DB
	repo    *client.PostgresRepository
	ctx     context.Context
	a, b    scope.Scope
	bClient client.ClientDetail // cliente (con sede y contacto) de la org B
}

func setupTwoOrgs(t *testing.T) twoOrgs {
	t.Helper()
	db := openClientTestDB(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgA, userA := testdb.SeedOrg(t, db)
	orgB, userB := testdb.SeedOrg(t, db)
	repo := client.NewPostgresRepository(db)
	ctx := context.Background()
	f := twoOrgs{
		db: db, repo: repo, ctx: ctx,
		a: scope.Scope{UserID: userA, OrgID: orgA},
		b: scope.Scope{UserID: userB, OrgID: orgB},
	}
	bc := client.Client{
		ID: uuid.NewString(), ClientType: "empresa", Name: "Cliente de B " + uuid.NewString()[:6], LegalName: "B SpA",
		PrimaryAddress: "{}", Status: client.StatusActive, InternalNotes: "notas de B", CustomData: "{}",
		PrimaryContactEmail: "b-" + uuid.NewString()[:6] + "@test.local",
	}
	bLoc := client.Location{ID: uuid.NewString(), Name: "Sede B", ServiceAddress: "{}", BillingAddress: "{}", CustomData: "{}"}
	bContact := client.Contact{ID: uuid.NewString(), Name: "Contacto B", Email: bc.PrimaryContactEmail, CustomData: "{}"}
	detail, err := repo.CreateBundle(ctx, f.b, bc, []client.Location{bLoc}, []client.Contact{bContact})
	if err != nil {
		t.Fatalf("seed B client: %v", err)
	}
	f.bClient = detail
	return f
}

func (f twoOrgs) assertBUntouched(t *testing.T) {
	t.Helper()
	got, err := f.repo.GetDetail(f.ctx, f.b, f.bClient.Client.ID)
	if err != nil {
		t.Fatalf("B client must still exist: %v", err)
	}
	if got.Client.Name != f.bClient.Client.Name || got.Client.Status != client.StatusActive ||
		got.Client.InternalNotes != f.bClient.Client.InternalNotes {
		t.Fatalf("B client was modified: %+v", got.Client)
	}
	if len(got.Locations) != len(f.bClient.Locations) || len(got.Contacts) != len(f.bClient.Contacts) {
		t.Fatalf("B locations/contacts were modified: %d locs, %d contacts", len(got.Locations), len(got.Contacts))
	}
	if got.Locations[0].ID != f.bClient.Locations[0].ID || got.Contacts[0].ID != f.bClient.Contacts[0].ID {
		t.Fatal("B location/contact IDs changed")
	}
}

func seedTaxRate(t *testing.T, db *sql.DB, orgID string) string {
	t.Helper()
	id := uuid.NewString()
	now := time.Now().UTC()
	if _, err := db.Exec(`INSERT INTO tax_rates (id, org_id, name, percent, is_default, created_at, updated_at)
		VALUES ($1,$2,$3,19,false,$4,$4)`, id, orgID, "IVA "+id[:6], now); err != nil {
		t.Fatalf("seed tax rate: %v", err)
	}
	return id
}

func bundleFor(from client.ClientDetail) client.BundleInput {
	in := client.BundleInput{
		ClientType: from.Client.ClientType, Name: from.Client.Name, LegalName: from.Client.LegalName,
		TaxID: "76.086.428-5", PrimaryContactEmail: "x-" + uuid.NewString()[:6] + "@test.local", CustomData: "{}",
	}
	for _, l := range from.Locations {
		in.Locations = append(in.Locations, client.LocationInput{ID: l.ID, Name: l.Name, BillingSameAsService: true, CustomData: "{}"})
	}
	for _, c := range from.Contacts {
		in.Contacts = append(in.Contacts, client.ContactInput{ID: c.ID, Name: c.Name, Email: c.Email, CustomData: "{}"})
	}
	return in
}

// ── Nivel repositorio ────────────────────────────────────────────────────────

func TestIsolation_Repo_ReadAndList(t *testing.T) {
	f := setupTwoOrgs(t)
	id := f.bClient.Client.ID

	if _, err := f.repo.GetDetail(f.ctx, f.a, id); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("A GetDetail(B client): want ErrNotFound, got %v", err)
	}
	// A no ve el cliente de B en su listado, ni siquiera buscando por su nombre.
	items, total, err := f.repo.List(f.ctx, f.a, client.Filter{Page: 1, Query: f.bClient.Client.Name})
	if err != nil {
		t.Fatalf("A List: %v", err)
	}
	if total != 0 || len(items) != 0 {
		t.Fatalf("A must not list B's clients: total=%d items=%d", total, len(items))
	}
	// Ni el email principal ni la sede de B son visibles.
	if ok, err := f.repo.ExistsPrimaryEmail(f.ctx, f.a, f.bClient.Client.PrimaryContactEmail, ""); err != nil || ok {
		t.Fatalf("A ExistsPrimaryEmail must not see B: ok=%v err=%v", ok, err)
	}
	if got, err := f.repo.GetLocationTaxRateID(f.ctx, f.a, f.bClient.Locations[0].ID); err != nil || got != "" {
		t.Fatalf("A GetLocationTaxRateID(B location): got %q err=%v", got, err)
	}
	src, err := f.repo.ListLeadSources(f.ctx, f.a)
	if err != nil {
		t.Fatalf("A ListLeadSources: %v", err)
	}
	for _, s := range src {
		if s.OrgID != f.a.OrgID {
			t.Fatalf("A lead source from foreign org %s", s.OrgID)
		}
	}
	f.assertBUntouched(t)
}

func TestIsolation_Repo_Mutations(t *testing.T) {
	f := setupTwoOrgs(t)
	id := f.bClient.Client.ID

	if err := f.repo.Archive(f.ctx, f.a, id); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("A Archive(B): want ErrNotFound, got %v", err)
	}
	if err := f.repo.Restore(f.ctx, f.a, id); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("A Restore(B): want ErrNotFound, got %v", err)
	}
	if err := f.repo.UpdateInternalNotes(f.ctx, f.a, id, "hackeado"); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("A UpdateInternalNotes(B): want ErrNotFound, got %v", err)
	}
	c := f.bClient.Client
	c.Name = "Hackeado"
	if _, err := f.repo.UpdateBundle(f.ctx, f.a, c, nil, nil); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("A UpdateBundle(B): want ErrNotFound, got %v", err)
	}
	f.assertBUntouched(t)
}

func TestIsolation_Repo_RejectsForeignReferences(t *testing.T) {
	f := setupTwoOrgs(t)
	bTax := seedTaxRate(t, f.db, f.b.OrgID)
	if err := f.repo.EnsureLeadSources(f.ctx, f.b.OrgID); err != nil {
		t.Fatalf("EnsureLeadSources: %v", err)
	}
	bSources, err := f.repo.ListLeadSources(f.ctx, f.b)
	if err != nil || len(bSources) == 0 {
		t.Fatalf("B lead sources: %v %v", bSources, err)
	}

	newClient := func() client.Client {
		return client.Client{ID: uuid.NewString(), ClientType: "empresa", Name: "A cliente", PrimaryAddress: "{}",
			Status: client.StatusActive, CustomData: "{}"}
	}
	loc := func(tax string) client.Location {
		return client.Location{ID: uuid.NewString(), Name: "Sede", ServiceAddress: "{}", BillingAddress: "{}", CustomData: "{}", TaxRateID: tax}
	}

	// tax_rate_id de B en una sede de A.
	if _, err := f.repo.CreateBundle(f.ctx, f.a, newClient(), []client.Location{loc(bTax)}, nil); !errors.Is(err, client.ErrInvalidReference) {
		t.Fatalf("foreign tax_rate_id: want ErrInvalidReference, got %v", err)
	}
	// source_id de B en un cliente de A.
	c := newClient()
	c.SourceID = bSources[0].ID
	if _, err := f.repo.CreateBundle(f.ctx, f.a, c, nil, nil); !errors.Is(err, client.ErrInvalidReference) {
		t.Fatalf("foreign source_id: want ErrInvalidReference, got %v", err)
	}
	// client_location_id de B en un contacto de A.
	ct := client.Contact{ID: uuid.NewString(), Name: "Contacto", ClientLocationID: f.bClient.Locations[0].ID, CustomData: "{}"}
	if _, err := f.repo.CreateBundle(f.ctx, f.a, newClient(), nil, []client.Contact{ct}); !errors.Is(err, client.ErrInvalidReference) {
		t.Fatalf("foreign client_location_id: want ErrInvalidReference, got %v", err)
	}
	// Nada se persistió en A.
	if _, total, _ := f.repo.List(f.ctx, f.a, client.Filter{Page: 1}); total != 0 {
		t.Fatalf("rejected bundles must roll back, A has %d clients", total)
	}
	// La misma tasa en la propia org sí es válida.
	aTax := seedTaxRate(t, f.db, f.a.OrgID)
	if _, err := f.repo.CreateBundle(f.ctx, f.a, newClient(), []client.Location{loc(aTax)}, nil); err != nil {
		t.Fatalf("own tax_rate_id must be accepted: %v", err)
	}
	f.assertBUntouched(t)
}

// ── Nivel servicio: IDs de sedes/contactos enviados por el cliente ───────────

func TestIsolation_Service_IgnoresForeignChildIDs(t *testing.T) {
	f := setupTwoOrgs(t)
	svc := client.NewService(f.repo, client.ServiceOptions{})
	ctxA := ctxFor(context.Background(), f.a, "owner")

	// A crea un cliente reutilizando los IDs de la sede y el contacto de B.
	in := bundleFor(f.bClient)
	got, err := svc.Create(ctxA, in)
	if err != nil {
		t.Fatalf("A Create with B's child IDs must succeed with fresh IDs, got %v", err)
	}
	if got.Locations[0].ID == f.bClient.Locations[0].ID || got.Contacts[0].ID == f.bClient.Contacts[0].ID {
		t.Fatal("A must not reuse B's location/contact IDs")
	}
	if got.Client.OrgID != f.a.OrgID {
		t.Fatalf("client must belong to A, got %s", got.Client.OrgID)
	}

	// Lo mismo al editar un cliente propio.
	upd := bundleFor(got)
	upd.Locations[0].ID = f.bClient.Locations[0].ID
	upd.Contacts[0].ID = f.bClient.Contacts[0].ID
	upd.Contacts[0].ClientLocationID = upd.Locations[0].ID // se remapea a la sede nueva
	updated, err := svc.Update(ctxA, got.Client.ID, upd)
	if err != nil {
		t.Fatalf("A Update with B's child IDs: %v", err)
	}
	if updated.Locations[0].ID == f.bClient.Locations[0].ID || updated.Contacts[0].ID == f.bClient.Contacts[0].ID {
		t.Fatal("A update must not adopt B's child IDs")
	}
	if updated.Contacts[0].ClientLocationID != updated.Locations[0].ID {
		t.Fatal("contact must follow the remapped location ID")
	}
	f.assertBUntouched(t)

	// Un contacto que apunta a la sede de B (no incluida en el bundle) se rechaza.
	bad := bundleFor(updated)
	bad.Contacts[0].ClientLocationID = f.bClient.Locations[0].ID
	if _, err := svc.Update(ctxA, got.Client.ID, bad); !errors.Is(err, client.ErrInvalidReference) {
		t.Fatalf("contact pointing to B's location: want ErrInvalidReference, got %v", err)
	}
	f.assertBUntouched(t)
}

func TestIsolation_Service_RequiresActiveOrg(t *testing.T) {
	f := setupTwoOrgs(t)
	svc := client.NewService(f.repo, client.ServiceOptions{})

	noOrg := authctx.WithUser(context.Background(), authctx.User{ID: f.a.UserID})
	if _, _, err := svc.List(noOrg, client.Filter{}); !errors.Is(err, client.ErrOrgRequired) {
		t.Fatalf("List without active org: want ErrOrgRequired, got %v", err)
	}
	if _, err := svc.Get(noOrg, f.bClient.Client.ID); !errors.Is(err, client.ErrOrgRequired) {
		t.Fatalf("Get without active org: want ErrOrgRequired, got %v", err)
	}
	if _, _, err := svc.List(context.Background(), client.Filter{}); !errors.Is(err, client.ErrUnauthorized) {
		t.Fatalf("List without user: want ErrUnauthorized, got %v", err)
	}
}

// ── Nivel handler (chi + contexto de un usuario de A) ────────────────────────

func ctxFor(base context.Context, sc scope.Scope, role string) context.Context {
	ctx := authctx.WithUser(base, authctx.User{ID: sc.UserID})
	ctx = orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: sc.OrgID, UserID: sc.UserID, Role: role})
	return security.ContextWithToken(ctx, "test-token")
}

func handlerAs(f twoOrgs, sc scope.Scope) http.Handler {
	svc := client.NewService(f.repo, client.ServiceOptions{})
	h := client.NewHandler(svc, f.repo, config.Config{})
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(ctxFor(req.Context(), sc, "owner")))
		})
	})
	client.RegisterRoutes(r, h)
	return r
}

func do(h http.Handler, method, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestIsolation_Handler_CrossTenantIsNotFound(t *testing.T) {
	f := setupTwoOrgs(t)
	h := handlerAs(f, f.a) // sesión de un usuario de A
	id := f.bClient.Client.ID

	bundle, _ := json.Marshal(bundleFor(f.bClient))
	cases := []struct {
		name, method, path string
		form               url.Values
	}{
		{"show", http.MethodGet, "/clients/" + id, nil},
		{"edit form", http.MethodGet, "/clients/" + id + "/edit", nil},
		{"update", http.MethodPut, "/clients/" + id, url.Values{"bundle": {string(bundle)}}},
		{"archive", http.MethodPost, "/clients/" + id + "/archive", nil},
		{"restore", http.MethodPost, "/clients/" + id + "/restore", nil},
		{"internal notes", http.MethodPatch, "/clients/" + id + "/internal-notes", url.Values{"internal_notes": {"hackeado"}}},
	}
	for _, tc := range cases {
		if rec := do(h, tc.method, tc.path, tc.form); rec.Code != http.StatusNotFound {
			t.Errorf("%s: want 404, got %d", tc.name, rec.Code)
		}
	}
	// Un cliente inexistente responde exactamente igual (no filtra existencia).
	if rec := do(h, http.MethodGet, "/clients/"+uuid.NewString(), nil); rec.Code != http.StatusNotFound {
		t.Errorf("missing client: want 404, got %d", rec.Code)
	}
	f.assertBUntouched(t)
}

func TestIsolation_Handler_ListShowsOnlyOwnClients(t *testing.T) {
	f := setupTwoOrgs(t)
	rec := do(handlerAs(f, f.a), http.MethodGet, "/clients/", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), f.bClient.Client.Name) || strings.Contains(rec.Body.String(), f.bClient.Client.ID) {
		t.Fatal("list page of A leaked a client of B")
	}
	// B sí ve el suyo.
	recB := do(handlerAs(f, f.b), http.MethodGet, "/clients/", nil)
	if !strings.Contains(recB.Body.String(), f.bClient.Client.ID) {
		t.Fatal("B must see its own client in the list")
	}
}
