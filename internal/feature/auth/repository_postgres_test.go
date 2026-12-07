package auth

import (
	"context"
	"database/sql"
	"errors"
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

func openAuthTestDB(t *testing.T) *sql.DB {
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
		t.Skipf("skipping auth integration test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func setupAuthRepo(t *testing.T) (*PostgresRepository, context.Context) {
	t.Helper()
	db := openAuthTestDB(t)
	if err := database.RunMigrations(db, Migrations()); err != nil {
		t.Fatalf("auth migrations: %v", err)
	}
	return NewPostgresRepository(db), context.Background()
}

func makeUser(t *testing.T, r *PostgresRepository, ctx context.Context) User {
	t.Helper()
	email := uuid.NewString() + "@test.local"
	u, err := r.Create(ctx, email, "hash", false)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	t.Cleanup(func() { _ = r.DeleteUser(ctx, u.ID) })
	return u
}

func TestRepository_UserCRUD(t *testing.T) {
	r, ctx := setupAuthRepo(t)
	u := makeUser(t, r, ctx)

	byEmail, err := r.FindByEmail(ctx, u.Email)
	if err != nil || byEmail.ID != u.ID {
		t.Fatalf("FindByEmail: err=%v, got ID %q want %q", err, byEmail.ID, u.ID)
	}

	byID, err := r.FindByID(ctx, u.ID)
	if err != nil || byID.Email != u.Email {
		t.Fatalf("FindByID: err=%v", err)
	}

	if err := r.UpdateDisplayName(ctx, u.ID, "Ada Test"); err != nil {
		t.Fatalf("UpdateDisplayName: %v", err)
	}
	if err := r.UpdateAvatarPath(ctx, u.ID, "/avatars/test.png"); err != nil {
		t.Fatalf("UpdateAvatarPath: %v", err)
	}

	if err := r.DeleteUser(ctx, u.ID); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if _, err := r.FindByID(ctx, u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestRepository_Lockout(t *testing.T) {
	r, ctx := setupAuthRepo(t)
	u := makeUser(t, r, ctx)

	until := time.Now().Add(time.Hour).UTC()
	if err := r.SetLockedUntil(ctx, u.ID, &until); err != nil {
		t.Fatalf("SetLockedUntil: %v", err)
	}
	got, _ := r.FindByID(ctx, u.ID)
	if got.LockedUntil == nil {
		t.Fatal("expected LockedUntil to be set")
	}

	if err := r.SetLockedUntil(ctx, u.ID, nil); err != nil {
		t.Fatalf("SetLockedUntil nil: %v", err)
	}
	got, _ = r.FindByID(ctx, u.ID)
	if got.LockedUntil != nil {
		t.Fatal("expected LockedUntil to be cleared")
	}
}

func TestRepository_Sessions(t *testing.T) {
	r, ctx := setupAuthRepo(t)
	u := makeUser(t, r, ctx)

	expires := time.Now().Add(time.Hour)

	s1, err := r.sessions.Create(ctx, u.ID, uuid.NewString(), "127.0.0.1", "test-ua", expires)
	if err != nil {
		t.Fatalf("session Create 1: %v", err)
	}
	s2, err := r.sessions.Create(ctx, u.ID, uuid.NewString(), "127.0.0.1", "test-ua", expires)
	if err != nil {
		t.Fatalf("session Create 2: %v", err)
	}

	list, err := r.ListSessions(ctx, u.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("ListSessions: expected 2, got %d err=%v", len(list), err)
	}

	if err := r.RevokeSession(ctx, u.ID, s1.ID); err != nil {
		t.Fatalf("RevokeSession: %v", err)
	}
	list, _ = r.ListSessions(ctx, u.ID)
	if len(list) != 1 || list[0].ID != s2.ID {
		t.Fatalf("after revoke one: expected 1 session (s2), got %d", len(list))
	}

	if err := r.RevokeAllSessions(ctx, u.ID); err != nil {
		t.Fatalf("RevokeAllSessions: %v", err)
	}
	list, _ = r.ListSessions(ctx, u.ID)
	if len(list) != 0 {
		t.Fatalf("after revoke all: expected 0, got %d", len(list))
	}
}

func TestRepository_Preferences(t *testing.T) {
	r, ctx := setupAuthRepo(t)
	u := makeUser(t, r, ctx)

	val, ok, err := r.GetPreference(ctx, u.ID, "theme")
	if err != nil || ok || val != "" {
		t.Fatalf("expected missing preference: ok=%v val=%q err=%v", ok, val, err)
	}

	if err := r.SetPreference(ctx, u.ID, "theme", "dark"); err != nil {
		t.Fatalf("SetPreference: %v", err)
	}
	val, ok, err = r.GetPreference(ctx, u.ID, "theme")
	if err != nil || !ok || val != "dark" {
		t.Fatalf("GetPreference after set: ok=%v val=%q err=%v", ok, val, err)
	}

	// Upsert: overwrite.
	if err := r.SetPreference(ctx, u.ID, "theme", "light"); err != nil {
		t.Fatalf("SetPreference overwrite: %v", err)
	}
	val, _, _ = r.GetPreference(ctx, u.ID, "theme")
	if val != "light" {
		t.Fatalf("expected 'light' after overwrite, got %q", val)
	}
}

func TestRepository_AuthEvents(t *testing.T) {
	r, ctx := setupAuthRepo(t)
	u := makeUser(t, r, ctx)
	db := r.db
	logger := NewPostgresAuditLogger(db)

	// No events yet.
	events, err := r.ListAuthEventsByUser(ctx, u.ID, 10)
	if err != nil || len(events) != 0 {
		t.Fatalf("expected 0 events, got %d err=%v", len(events), err)
	}

	for range 3 {
		if err := logger.Log(ctx, EventLoginSuccess, u.ID, u.Email, "127.0.0.1", ""); err != nil {
			t.Fatalf("audit Log: %v", err)
		}
	}

	events, err = r.ListAuthEventsByUser(ctx, u.ID, 2)
	if err != nil {
		t.Fatalf("ListAuthEventsByUser: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected limit=2 to be respected, got %d", len(events))
	}
}

func TestRepository_FindOrCreateDevUser(t *testing.T) {
	r, ctx := setupAuthRepo(t)
	email := uuid.NewString() + "@dev.local"
	now := time.Now().UTC()

	// Primera llamada: crea el usuario
	u1, err := r.FindOrCreateDevUser(ctx, email, now)
	if err != nil {
		t.Fatalf("FindOrCreateDevUser primera llamada: %v", err)
	}
	if u1.Email != email {
		t.Fatalf("email = %q, want %q", u1.Email, email)
	}
	if u1.EmailVerifiedAt == nil {
		t.Fatal("EmailVerifiedAt debería estar marcado")
	}
	if u1.WorkOSUserID != "" {
		t.Fatal("WorkOSUserID debería estar vacío")
	}
	if u1.Role != RoleUser {
		t.Fatalf("role = %q, want %q", u1.Role, RoleUser)
	}
	t.Cleanup(func() { _ = r.DeleteUser(ctx, u1.ID) })

	// Segunda llamada con el mismo email: retorna el existente
	u2, err := r.FindOrCreateDevUser(ctx, email, time.Now().UTC())
	if err != nil {
		t.Fatalf("FindOrCreateDevUser segunda llamada: %v", err)
	}
	if u2.ID != u1.ID {
		t.Fatalf("debería retornar el mismo usuario: ID1=%q, ID2=%q", u1.ID, u2.ID)
	}

	// Verificar que no se creó un duplicado
	count, err := r.Count(ctx)
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	// El count total incluye otros usuarios de otros tests que pueden estar corriendo en paralelo,
	// así que solo verificamos que FindByEmail retorne el mismo usuario
	byEmail, err := r.FindByEmail(ctx, email)
	if err != nil || byEmail.ID != u1.ID {
		t.Fatalf("FindByEmail: err=%v, got ID %q want %q", err, byEmail.ID, u1.ID)
	}
	_ = count
}
