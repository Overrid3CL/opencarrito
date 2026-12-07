package database

import (
	"strings"
	"testing"
)

func TestCheckNoRenumber(t *testing.T) {
	tests := []struct {
		name        string
		migration   Migration
		appliedName string
		wantErr     bool
	}{
		{"mismo nombre pasa", Migration{Version: "300", Name: "orders_whatever"}, "orders_whatever", false},
		{"fila sin nombre no bloquea", Migration{Version: "300", Name: "orders_whatever"}, "", false},
		{"colision nueva falla", Migration{Version: "231", Name: "nueva"}, "algo_totalmente_distinto", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := checkNoRenumber(tc.migration, tc.appliedName)
			if tc.wantErr && err == nil {
				t.Fatal("se esperaba error por renumeración y no hubo")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("no se esperaba error: %v", err)
			}
			if tc.wantErr && !strings.Contains(err.Error(), tc.migration.Version) {
				t.Fatalf("el error debe nombrar la versión conflictiva: %v", err)
			}
		})
	}
}

func TestCheckNoRenumber_KnownRenumberedAllowlist(t *testing.T) {
	knownRenumbered["900"] = "nombre_viejo"
	t.Cleanup(func() { delete(knownRenumbered, "900") })

	m := Migration{Version: "900", Name: "nombre_nuevo"}
	if err := checkNoRenumber(m, "nombre_viejo"); err != nil {
		t.Fatalf("la colisión conocida debe tolerarse: %v", err)
	}
	if err := checkNoRenumber(m, "un_tercero"); err == nil {
		t.Fatal("la allowlist no debe cubrir otro nombre en la misma versión")
	}
}

// El opencarrito no tiene colisiones desplegadas: la lista debe seguir vacía.
// Una colisión nueva se arregla con un número libre, no tolerándola aquí.
func TestKnownRenumbered_VaciaEnOpencarrito(t *testing.T) {
	if len(knownRenumbered) != 0 {
		t.Fatalf("knownRenumbered debe estar vacío: %v", knownRenumbered)
	}
}

func TestRunMigrations_FailsWhenAppliedVersionWasRenumbered(t *testing.T) {
	db := openTestDB(t)
	cleanup := func() {
		_, _ = db.Exec(`DELETE FROM schema_migrations WHERE version LIKE 'test-renum-%'`)
		_, _ = db.Exec(`DROP TABLE IF EXISTS renum_a_test, renum_b_test`)
	}
	cleanup()
	t.Cleanup(cleanup)

	original := []Migration{{Version: "test-renum-001", Name: "renum_a", SQL: `CREATE TABLE IF NOT EXISTS renum_a_test (id INT)`}}
	if err := RunMigrations(db, original); err != nil {
		t.Fatalf("primera corrida: %v", err)
	}
	// Re-correr el mismo catálogo sigue siendo idempotente.
	if err := RunMigrations(db, original); err != nil {
		t.Fatalf("re-corrida idempotente: %v", err)
	}

	// Otra migración reutiliza el número 001: nunca correría en esta base.
	renumbered := []Migration{{Version: "test-renum-001", Name: "renum_b", SQL: `CREATE TABLE IF NOT EXISTS renum_b_test (id INT)`}}
	err := RunMigrations(db, renumbered)
	if err == nil {
		t.Fatal("se esperaba error de renumeración")
	}
	for _, want := range []string{"test-renum-001", "renum_a", "renum_b"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("el error debe mencionar %q: %v", want, err)
		}
	}
	var exists bool
	if err := db.QueryRow(`SELECT to_regclass('renum_b_test') IS NOT NULL`).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("la migración renumerada no debe haberse ejecutado")
	}
}
