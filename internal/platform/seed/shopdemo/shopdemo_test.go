package shopdemo_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/seed/shopdemo"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func setup(t *testing.T) (context.Context, *sql.DB, config.Config, string) {
	t.Helper()
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	cfg := config.Load()
	cfg.AppEnv = "development"
	envFile := filepath.Join(t.TempDir(), "astro-basic", ".env")
	return context.Background(), db, cfg, envFile
}

func TestPrimeraEjecucion(t *testing.T) {
	ctx, db, cfg, envFile := setup(t)

	res, err := shopdemo.RunWithOptions(ctx, db, cfg, shopdemo.Options{EnvFile: envFile})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.UserEmail != "demo@opencarrito.test" {
		t.Fatalf("UserEmail=%q", res.UserEmail)
	}
	if res.OrgName != "Tienda Demo" || res.OrgID == "" {
		t.Fatalf("org=%+v", res)
	}
	if !strings.HasPrefix(res.TestKey, "pk_test_") {
		t.Fatalf("TestKey=%q", res.TestKey)
	}
	if res.APIKey == "" {
		t.Fatal("APIKey vacía")
	}

	authRepo := auth.NewPostgresRepository(db)
	user, err := authRepo.FindOrCreateDevUser(ctx, "demo@opencarrito.test", time.Now().UTC())
	if err != nil {
		t.Fatalf("FindOrCreateDevUser: %v", err)
	}
	orgRepo := organization.NewPostgresRepository(db)
	orgs, err := orgRepo.ListOrgsByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("ListOrgsByUser: %v", err)
	}
	found := false
	for _, o := range orgs {
		if o.Name == "Tienda Demo" {
			found = true
		}
	}
	if !found {
		t.Fatalf("falta organización Tienda Demo: %+v", orgs)
	}

	raw, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatalf("leer .env: %v", err)
	}
	body := string(raw)
	for _, key := range []string{"PUBLIC_OPENCARRITO_KEY=", "OPENCARRITO_API_URL=", "OPENCARRITO_SECRET_KEY="} {
		if !strings.Contains(body, key) {
			t.Fatalf(".env sin %s:\n%s", key, body)
		}
	}
	if !strings.Contains(body, res.TestKey) || !strings.Contains(body, res.APIKey) {
		t.Fatalf(".env no contiene las claves generadas")
	}

	info, err := os.Stat(envFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("permisos .env = %v; se esperaba 0600", info.Mode().Perm())
	}
}

func TestSegundaEjecucion(t *testing.T) {
	ctx, db, cfg, envFile := setup(t)

	first, err := shopdemo.RunWithOptions(ctx, db, cfg, shopdemo.Options{EnvFile: envFile})
	if err != nil {
		t.Fatalf("primera: %v", err)
	}
	second, err := shopdemo.RunWithOptions(ctx, db, cfg, shopdemo.Options{EnvFile: envFile})
	if err != nil {
		t.Fatalf("segunda: %v", err)
	}
	if first.OrgID != second.OrgID {
		t.Fatalf("duplicó organización: %s vs %s", first.OrgID, second.OrgID)
	}
	if first.TestKey != second.TestKey {
		t.Fatalf("rotó claves publicables inesperadamente")
	}
	if first.APIKey == second.APIKey {
		t.Fatal("la segunda ejecución debía emitir una API key nueva")
	}

	authRepo := auth.NewPostgresRepository(db)
	user, err := authRepo.FindOrCreateDevUser(ctx, "demo@opencarrito.test", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	var userCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE LOWER(email)=LOWER($1)`, "demo@opencarrito.test").Scan(&userCount); err != nil {
		t.Fatal(err)
	}
	if userCount != 1 {
		t.Fatalf("usuarios duplicados: %d", userCount)
	}
	var orgCount int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM organizations o
		JOIN organization_members m ON m.organization_id = o.id
		WHERE m.user_id = $1 AND o.name = $2`, user.ID, "Tienda Demo").Scan(&orgCount); err != nil {
		t.Fatal(err)
	}
	if orgCount != 1 {
		t.Fatalf("organizaciones duplicadas: %d", orgCount)
	}
	var storeCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM stores WHERE org_id = $1`, first.OrgID).Scan(&storeCount); err != nil {
		t.Fatal(err)
	}
	if storeCount != 1 {
		t.Fatalf("tiendas duplicadas: %d", storeCount)
	}

	raw, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), second.APIKey) {
		t.Fatal(".env no tiene la API key nueva")
	}

	apiSvc := apikey.NewService(apikey.NewPostgresRepository(db))
	principal, err := apiSvc.Authenticate(ctx, second.APIKey)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if principal.OrgID != second.OrgID || !principal.CanWrite() {
		t.Fatalf("principal inesperado: %+v", principal)
	}
}

func TestProduccion(t *testing.T) {
	ctx, db, cfg, envFile := setup(t)
	cfg.AppEnv = "production"

	var usersBefore int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE LOWER(email)=LOWER($1)`, "demo@opencarrito.test").Scan(&usersBefore); err != nil {
		t.Fatal(err)
	}

	_, err := shopdemo.RunWithOptions(ctx, db, cfg, shopdemo.Options{EnvFile: envFile})
	if err == nil {
		t.Fatal("esperaba error en producción")
	}
	if !strings.Contains(err.Error(), "producción") && !strings.Contains(err.Error(), "production") {
		t.Fatalf("mensaje inesperado: %v", err)
	}
	if _, statErr := os.Stat(envFile); !os.IsNotExist(statErr) {
		t.Fatalf(".env no debió crearse: %v", statErr)
	}
	var usersAfter int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE LOWER(email)=LOWER($1)`, "demo@opencarrito.test").Scan(&usersAfter); err != nil {
		t.Fatal(err)
	}
	if usersAfter != usersBefore {
		t.Fatalf("modificó usuarios en producción: antes=%d después=%d", usersBefore, usersAfter)
	}
}
