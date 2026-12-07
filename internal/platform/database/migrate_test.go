package database

import (
	"database/sql"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	cfg := config.Load()
	db, err := sql.Open("pgx", cfg.Database.DSN())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		t.Fatalf("ping postgres (is DB running?): %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestRunMigrations_Idempotent(t *testing.T) {
	db := openTestDB(t)
	if _, err := db.Exec(`DELETE FROM schema_migrations WHERE version LIKE 'test-%'`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM schema_migrations WHERE version LIKE 'test-%'`)
		_, _ = db.Exec(`DROP TABLE IF EXISTS tasks_test`)
	})

	migrations := []Migration{
		{Version: "test-001", Name: "tasks", SQL: `CREATE TABLE IF NOT EXISTS tasks_test (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			done BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL
		)`},
		{Version: "test-002", Name: "add_priority", SQL: `ALTER TABLE tasks_test ADD COLUMN IF NOT EXISTS priority INTEGER NOT NULL DEFAULT 0`},
	}

	for i := 0; i < 2; i++ {
		if err := RunMigrations(db, migrations); err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version LIKE 'test-%'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected 2 applied migrations, got %d", count)
	}
}

func TestRunMigrations_AddColumnWhenColumnAlreadyExists(t *testing.T) {
	db := openTestDB(t)

	t.Cleanup(func() { _, _ = db.Exec(`DROP TABLE IF EXISTS users_test_col`) })
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS users_test_col (id TEXT PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`ALTER TABLE users_test_col ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ`); err != nil {
		t.Fatal(err)
	}

	migrations := []Migration{
		{Version: "test-007", Name: "users_locked_until", Apply: func(q ExecQuerier) error {
			return AddColumnIfNotExists(q, "users_test_col", "locked_until", "TIMESTAMPTZ")
		}},
	}
	if err := RunMigrations(db, migrations); err != nil {
		t.Fatal(err)
	}

	var applied int
	if err := db.QueryRow(`SELECT COUNT(1) FROM schema_migrations WHERE version = 'test-007'`).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if applied != 1 {
		t.Fatalf("expected migration test-007 recorded, got %d", applied)
	}
}
