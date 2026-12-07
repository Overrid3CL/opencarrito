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

// SeedClient inserts a client and one location, registers cleanup.
func SeedClient(t *testing.T, db *sql.DB, orgID, userID string) (clientID, locationID string) {
	t.Helper()
	clientID = uuid.NewString()
	locationID = uuid.NewString()
	now := time.Now().UTC()

	if _, err := db.Exec(`
		INSERT INTO clients (id, org_id, client_type, name, legal_name, primary_address, created_by, created_at, updated_at)
		VALUES ($1, $2, 'empresa', $3, $3, '{}', $4, $5, $5)`,
		clientID, orgID, "Cliente Test "+clientID[:8], userID, now,
	); err != nil {
		t.Fatalf("seed client: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO client_locations (id, client_id, org_id, name, service_address, created_at, updated_at)
		VALUES ($1, $2, $3, 'Sede Principal', '{}', $4, $4)`,
		locationID, clientID, orgID, now,
	); err != nil {
		t.Fatalf("seed client_location: %v", err)
	}

	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM client_locations WHERE id = $1`, locationID)
		_, _ = db.Exec(`DELETE FROM clients WHERE id = $1`, clientID)
	})
	return clientID, locationID
}

// SeedResource inserts a resource row and registers cleanup.
func SeedResource(t *testing.T, db *sql.DB, orgID string) string {
	t.Helper()
	resourceID := uuid.NewString()
	now := time.Now().UTC()

	if _, err := db.Exec(`
		INSERT INTO resources (id, org_id, name, kind, created_at, updated_at)
		VALUES ($1, $2, 'Técnico Test', 'person', $3, $3)`,
		resourceID, orgID, now,
	); err != nil {
		t.Fatalf("seed resource: %v", err)
	}

	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM resources WHERE id = $1`, resourceID)
	})
	return resourceID
}

// SeedSubject inserts a subject associated to a client location and registers cleanup.
func SeedSubject(t *testing.T, db *sql.DB, orgID, userID, clientID, locationID string) string {
	t.Helper()
	subjectID := uuid.NewString()
	now := time.Now().UTC()

	if _, err := db.Exec(`
		INSERT INTO subjects (id, org_id, code, name, client_id, client_location_id, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, 'Equipo Test', $4, $5, $6, $7, $7)`,
		subjectID, orgID, "SBJ-"+subjectID[:6], clientID, locationID, userID, now,
	); err != nil {
		t.Fatalf("seed subject: %v", err)
	}

	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM subjects WHERE id = $1`, subjectID)
	})
	return subjectID
}
