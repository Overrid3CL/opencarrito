package shipping_test

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestMigracionesDeLaFeature(t *testing.T) {
	ms := shipping.Migrations()
	if len(ms) != 1 || ms[0].Version != "366" || ms[0].SQL == "" {
		t.Fatalf("migraciones %+v", ms)
	}
}

func TestNewAplicaMigracionYArmaLaFeature(t *testing.T) {
	db := testdb.Open(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatal(err)
	}
	stores := store.NewService(store.NewPostgresRepository(db))
	f, err := shipping.New(db, config.Config{}, stores)
	if err != nil || f.Service == nil || f.Panel == nil {
		t.Fatalf("%+v %v", f, err)
	}
}
