package auth

import (
	"testing"

	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestOpenRepository_ColumnExistsWithoutMigrationRecord(t *testing.T) {
	db := testdb.Open(t)

	t.Cleanup(func() { _, _ = db.Exec(`DROP TABLE IF EXISTS users_legacy_test`) })
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS users_legacy_test (
		id TEXT PRIMARY KEY,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL,
		locked_until TIMESTAMPTZ
	)`); err != nil {
		t.Fatal(err)
	}

	if _, err := OpenRepository(db); err != nil {
		t.Fatalf("OpenRepository: %v", err)
	}
}
