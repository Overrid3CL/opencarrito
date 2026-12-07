package client_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	platformaudit "github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

func envOr(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fb
}

func openClientTestDB(t *testing.T) *sql.DB {
	t.Helper()
	cfg := config.DatabaseConfig{
		Host:     envOr("DB_HOST", "127.0.0.1"),
		Port:     envOr("DB_PORT", "5432"),
		Name:     envOr("DB_DATABASE", "opencarrito_test"),
		User:     envOr("DB_USERNAME", "postgres"),
		Password: envOr("DB_PASSWORD", ""),
		SSLMode:  envOr("DB_SSLMODE", "disable"),
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Skipf("skipping client integration test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func setupClientRepo(t *testing.T) (*client.PostgresRepository, scope.Scope, context.Context) {
	t.Helper()
	db := openClientTestDB(t)

	all := append(auth.Migrations(), organization.Migrations(db)...)
	all = append(all, platformaudit.Migrations()...)
	all = append(all, client.Migrations()...)
	all = append(all, organization.PostClientMigrations(db)...)
	if err := database.RunMigrations(db, all); err != nil {
		t.Fatalf("client migrations: %v", err)
	}

	orgID, userID := testdb.SeedOrg(t, db)
	sc := scope.Scope{UserID: userID, OrgID: orgID}
	return client.NewPostgresRepository(db), sc, context.Background()
}

func makeClient(t *testing.T, r *client.PostgresRepository, sc scope.Scope, ctx context.Context) client.ClientDetail {
	t.Helper()
	loc := client.Location{
		ID:             uuid.NewString(),
		Name:           "Sede Principal",
		ServiceAddress: "{}",
		BillingAddress: "{}",
		CustomData:     "{}",
	}
	contact := client.Contact{
		ID:         uuid.NewString(),
		Name:       "Juan Pérez",
		Email:      "juan-" + uuid.NewString()[:6] + "@test.local",
		Role:       "owner",
		CustomData: "{}",
	}
	c := client.Client{
		ID:             uuid.NewString(),
		ClientType:     "empresa",
		Name:           "Empresa Test",
		LegalName:      "Empresa Test SpA",
		PrimaryAddress: "{}",
		Status:         client.StatusActive,
		CustomData:     "{}",
	}
	detail, err := r.CreateBundle(ctx, sc, c, []client.Location{loc}, []client.Contact{contact})
	if err != nil {
		t.Fatalf("CreateBundle: %v", err)
	}
	return detail
}

func TestRepository_ClientBundle_CreateAndGet(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)

	loc := client.Location{
		ID:             uuid.NewString(),
		Name:           "Oficina Central",
		ServiceAddress: "{}",
		BillingAddress: "{}",
		CustomData:     "{}",
	}
	contact := client.Contact{
		ID:         uuid.NewString(),
		Name:       "Ana García",
		Email:      "ana-" + uuid.NewString()[:6] + "@test.local",
		Role:       "admin",
		CustomData: "{}",
	}
	c := client.Client{
		ID:                  uuid.NewString(),
		ClientType:          "empresa",
		Name:                "Empresa ACME",
		LegalName:           "ACME SpA",
		PrimaryAddress:      "{}",
		Status:              client.StatusActive,
		PrimaryContactName:  "Ana García",
		PrimaryContactEmail: "ana@acme.local",
		CustomData:          "{}",
	}

	detail, err := r.CreateBundle(ctx, sc, c, []client.Location{loc}, []client.Contact{contact})
	if err != nil {
		t.Fatalf("CreateBundle: %v", err)
	}
	if detail.Client.Name != "Empresa ACME" {
		t.Fatalf("expected name=Empresa ACME, got %q", detail.Client.Name)
	}
	if len(detail.Locations) != 1 {
		t.Fatalf("expected 1 location, got %d", len(detail.Locations))
	}
	if len(detail.Contacts) != 1 {
		t.Fatalf("expected 1 contact, got %d", len(detail.Contacts))
	}

	got, err := r.GetDetail(ctx, sc, c.ID)
	if err != nil {
		t.Fatalf("GetDetail: %v", err)
	}
	if got.Client.LegalName != "ACME SpA" {
		t.Fatalf("expected LegalName=ACME SpA, got %q", got.Client.LegalName)
	}

	// Non-existent client returns ErrNotFound.
	if _, err := r.GetDetail(ctx, sc, uuid.NewString()); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unknown ID, got %v", err)
	}
}

func TestRepository_ClientBundle_Update(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)
	detail := makeClient(t, r, sc, ctx)
	c := detail.Client

	c.Name = "Empresa Renombrada"
	c.LegalName = "Renombrada SpA"

	newLoc := client.Location{
		ID:             uuid.NewString(),
		Name:           "Sucursal Norte",
		ServiceAddress: "{}",
		BillingAddress: "{}",
		CustomData:     "{}",
	}

	updated, err := r.UpdateBundle(ctx, sc, c, []client.Location{newLoc}, detail.Contacts)
	if err != nil {
		t.Fatalf("UpdateBundle: %v", err)
	}
	if updated.Client.Name != "Empresa Renombrada" {
		t.Fatalf("expected updated name, got %q", updated.Client.Name)
	}
	if len(updated.Locations) != 1 || updated.Locations[0].Name != "Sucursal Norte" {
		t.Fatalf("expected replaced location, got %+v", updated.Locations)
	}
}

func TestRepository_List(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)

	makeClient(t, r, sc, ctx)
	makeClient(t, r, sc, ctx)

	items, total, err := r.List(ctx, sc, client.Filter{Page: 1})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total < 2 {
		t.Fatalf("expected total >= 2, got %d", total)
	}
	if len(items) == 0 {
		t.Fatal("expected items, got none")
	}
}

func TestRepository_ArchiveRestore(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)
	detail := makeClient(t, r, sc, ctx)
	id := detail.Client.ID

	if err := r.Archive(ctx, sc, id); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	got, err := r.GetDetail(ctx, sc, id)
	if err != nil {
		t.Fatalf("GetDetail after archive: %v", err)
	}
	if got.Client.Status != client.StatusArchived {
		t.Fatalf("expected status=archived, got %q", got.Client.Status)
	}

	if err := r.Restore(ctx, sc, id); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	got, err = r.GetDetail(ctx, sc, id)
	if err != nil {
		t.Fatalf("GetDetail after restore: %v", err)
	}
	if got.Client.Status != client.StatusActive {
		t.Fatalf("expected status=active, got %q", got.Client.Status)
	}
}

func TestRepository_UpdateInternalNotes(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)
	detail := makeClient(t, r, sc, ctx)

	if err := r.UpdateInternalNotes(ctx, sc, detail.Client.ID, "Nota importante"); err != nil {
		t.Fatalf("UpdateInternalNotes: %v", err)
	}
	got, err := r.GetDetail(ctx, sc, detail.Client.ID)
	if err != nil {
		t.Fatalf("GetDetail: %v", err)
	}
	if got.Client.InternalNotes != "Nota importante" {
		t.Fatalf("expected notes=Nota importante, got %q", got.Client.InternalNotes)
	}
}

func TestRepository_ExistsPrimaryEmail(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)

	email := "exist-" + uuid.NewString()[:8] + "@test.local"
	loc := client.Location{ID: uuid.NewString(), Name: "Loc", ServiceAddress: "{}", BillingAddress: "{}", CustomData: "{}"}
	c := client.Client{
		ID: uuid.NewString(), ClientType: "empresa", Name: "Email Client",
		PrimaryAddress: "{}", Status: client.StatusActive, PrimaryContactEmail: email, CustomData: "{}",
	}
	if _, err := r.CreateBundle(ctx, sc, c, []client.Location{loc}, nil); err != nil {
		t.Fatalf("CreateBundle: %v", err)
	}

	// Same org, same email → exists.
	exists, err := r.ExistsPrimaryEmail(ctx, sc, email, "")
	if err != nil || !exists {
		t.Fatalf("ExistsPrimaryEmail: err=%v exists=%v", err, exists)
	}

	// Exclude the same client → does not exist.
	exists, err = r.ExistsPrimaryEmail(ctx, sc, email, c.ID)
	if err != nil || exists {
		t.Fatalf("ExistsPrimaryEmail with exclusion: err=%v exists=%v", err, exists)
	}

	// Unknown email → does not exist.
	exists, err = r.ExistsPrimaryEmail(ctx, sc, "nobody@test.local", "")
	if err != nil || exists {
		t.Fatalf("ExistsPrimaryEmail unknown: err=%v exists=%v", err, exists)
	}
}


func createNamedClient(t *testing.T, r *client.PostgresRepository, sc scope.Scope, ctx context.Context, name string) {
	t.Helper()
	loc := client.Location{ID: uuid.NewString(), Name: "Sede", ServiceAddress: "{}", BillingAddress: "{}", CustomData: "{}"}
	c := client.Client{
		ID: uuid.NewString(), ClientType: "empresa", Name: name,
		PrimaryAddress: "{}", Status: client.StatusActive, CustomData: "{}",
	}
	if _, err := r.CreateBundle(ctx, sc, c, []client.Location{loc}, nil); err != nil {
		t.Fatalf("CreateBundle(%s): %v", name, err)
	}
}

func listNames(t *testing.T, r *client.PostgresRepository, sc scope.Scope, ctx context.Context, f client.Filter) []string {
	t.Helper()
	f.Page = 1
	items, _, err := r.List(ctx, sc, f)
	if err != nil {
		t.Fatalf("List(%+v): %v", f, err)
	}
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = it.Client.Name
	}
	return names
}

func TestRepository_List_Sort(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)
	// La comparación es sin distinguir mayúsculas: "alfa" va antes que "Bravo".
	for _, n := range []string{"Bravo", "alfa", "Charlie"} {
		createNamedClient(t, r, sc, ctx, n)
	}

	asc := listNames(t, r, sc, ctx, client.Filter{Sort: "name", SortDir: "asc"})
	if len(asc) != 3 || asc[0] != "alfa" || asc[1] != "Bravo" || asc[2] != "Charlie" {
		t.Fatalf("name asc = %v", asc)
	}
	desc := listNames(t, r, sc, ctx, client.Filter{Sort: "name", SortDir: "desc"})
	if len(desc) != 3 || desc[0] != "Charlie" || desc[2] != "alfa" {
		t.Fatalf("name desc = %v", desc)
	}
}

func TestRepository_List_SortColumnaNoPermitida(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)
	for _, n := range []string{"Uno", "Dos", "Tres"} {
		createNamedClient(t, r, sc, ctx, n)
	}

	want := listNames(t, r, sc, ctx, client.Filter{})
	// Un intento de inyección o una columna inexistente no falla ni altera el
	// orden: cae al orden por defecto.
	for _, bad := range []string{"password", "name; DROP TABLE clients", "c.name DESC--", "1"} {
		got := listNames(t, r, sc, ctx, client.Filter{Sort: bad, SortDir: "asc"})
		if len(got) != len(want) {
			t.Fatalf("sort=%q: %v, want %v", bad, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("sort=%q: %v, want %v", bad, got, want)
			}
		}
	}
}

func TestRepository_List_SortRespetaOrganizacionYPaginacion(t *testing.T) {
	r, sc, ctx := setupClientRepo(t)
	for _, n := range []string{"Delta", "Alfa", "Charlie", "Bravo"} {
		createNamedClient(t, r, sc, ctx, n)
	}
	// Otra organización: sus clientes no aparecen aunque ordenen primero.
	_, sc2, ctx2 := setupClientRepo(t)
	createNamedClient(t, r, sc2, ctx2, "Aaa Ajena")

	f := client.Filter{Sort: "name", SortDir: "asc", Page: 1, PageSize: 2}
	items, total, err := r.List(ctx, sc, f)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 4 {
		t.Fatalf("total = %d, want 4 (solo la organización propia)", total)
	}
	if len(items) != 2 || items[0].Client.Name != "Alfa" || items[1].Client.Name != "Bravo" {
		t.Fatalf("página 1 = %v", items)
	}
	f.Page = 2
	items, _, err = r.List(ctx, sc, f)
	if err != nil {
		t.Fatalf("List p2: %v", err)
	}
	if len(items) != 2 || items[0].Client.Name != "Charlie" || items[1].Client.Name != "Delta" {
		t.Fatalf("página 2 = %v", items)
	}
}
