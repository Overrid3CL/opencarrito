package db

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/google/uuid"
)

func envOr(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fb
}

// OpenTest opens a connection to the opencarrito_test database, skipping the test
// if the database is unavailable.
func OpenTest(t *testing.T) *sql.DB {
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
		t.Skipf("skipping integration test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// SeedOrg inserts a minimal user and organization row and registers cleanup.
func SeedOrg(t *testing.T, db *sql.DB) (orgID, userID string) {
	t.Helper()
	userID = uuid.NewString()
	orgID = uuid.NewString()
	now := time.Now().UTC()

	if _, err := db.Exec(
		`INSERT INTO users (id, email, password_hash, role, created_at, workos_user_id) VALUES ($1, $2, '', 'user', $3, NULL)`,
		userID, userID+"@test.local", now,
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO organizations (id, name, slug, created_by, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $5)`,
		orgID, "Test Org "+orgID[:8], "slug-"+orgID[:8], userID, now,
	); err != nil {
		t.Fatalf("seed org: %v", err)
	}

	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM organizations WHERE id = $1`, orgID)
		_, _ = db.Exec(`DELETE FROM users WHERE id = $1`, userID)
	})
	return orgID, userID
}
