package apikey_test

// Integration tests against PostgreSQL (skipped when the test database is not
// available). They include the cross-tenant isolation checks required for every
// feature with organization data (pattern: internal/feature/client/isolation_test.go).

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

type twoOrgs struct {
	db   *sql.DB
	repo *apikey.PostgresRepository
	svc  *apikey.Service
	a, b scope.Scope
	aKey apikey.CreatedKey
	bKey apikey.CreatedKey
	ctxA context.Context
	ctxB context.Context
}

func addMember(t *testing.T, db *sql.DB, orgID, userID, role string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO organization_members (id, organization_id, user_id, role, created_at)
		VALUES ($1,$2,$3,$4,$5) ON CONFLICT (organization_id, user_id) DO UPDATE SET role = EXCLUDED.role`,
		uuid.NewString(), orgID, userID, role, time.Now().UTC()); err != nil {
		t.Fatalf("add member: %v", err)
	}
}

func setupTwoOrgs(t *testing.T) twoOrgs {
	t.Helper()
	db := testdb.OpenTest(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	orgA, userA := testdb.SeedOrg(t, db)
	orgB, userB := testdb.SeedOrg(t, db)
	addMember(t, db, orgA, userA, "owner")
	addMember(t, db, orgB, userB, "owner")
	repo := apikey.NewPostgresRepository(db)
	svc := apikey.NewService(repo)
	f := twoOrgs{
		db: db, repo: repo, svc: svc,
		a: scope.Scope{UserID: userA, OrgID: orgA}, b: scope.Scope{UserID: userB, OrgID: orgB},
		ctxA: ownerCtx(orgA, userA), ctxB: ownerCtx(orgB, userB),
	}
	var err error
	if f.aKey, err = svc.Create(f.ctxA, apikey.CreateInput{Name: "Key A", Scope: apikey.ScopeReadWrite}); err != nil {
		t.Fatal(err)
	}
	if f.bKey, err = svc.Create(f.ctxB, apikey.CreateInput{Name: "Key B", Scope: apikey.ScopeReadWrite}); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestRepo_CreateListFind(t *testing.T) {
	f := setupTwoOrgs(t)
	exp := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	c, err := f.svc.Create(f.ctxA, apikey.CreateInput{Name: "Con expiración", Scope: apikey.ScopeRead, ExpiresAt: &exp})
	if err != nil {
		t.Fatal(err)
	}

	keys, err := f.svc.List(f.ctxA)
	if err != nil || len(keys) != 2 {
		t.Fatalf("A must list its 2 keys, got %d err=%v", len(keys), err)
	}
	if keys[0].ID != c.Key.ID { // newest first
		t.Fatalf("list must be newest first: %+v", keys)
	}
	if keys[0].ExpiresAt == nil || !keys[0].ExpiresAt.Equal(exp) || keys[0].ExpiresAt.Location() != time.UTC {
		t.Fatalf("expires_at must round-trip in UTC: %v", keys[0].ExpiresAt)
	}
	if keys[0].CreatorName == "" {
		t.Fatal("creator name expected in the listing")
	}
	// Secrets are never stored: neither the key nor anything derived reaches the columns.
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM api_keys WHERE key_hash = $1 OR prefix = $1 OR name = $1`, c.Plaintext).Scan(&n); err != nil || n != 0 {
		t.Fatalf("plaintext found in api_keys: n=%d err=%v", n, err)
	}

	p, err := f.svc.Authenticate(context.Background(), c.Plaintext)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if p.OrgID != f.a.OrgID || p.ActorUserID != f.a.UserID || p.Scope != apikey.ScopeRead || p.KeyID != c.Key.ID {
		t.Fatalf("unexpected principal %+v", p)
	}
}

func TestRepo_AuthenticateStates(t *testing.T) {
	f := setupTwoOrgs(t)
	ctx := context.Background()

	if _, err := f.svc.Authenticate(ctx, f.aKey.Plaintext); err != nil {
		t.Fatalf("active key: %v", err)
	}

	// Revoked.
	if err := f.svc.Revoke(f.ctxA, f.aKey.Key.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Authenticate(ctx, f.aKey.Plaintext); !errors.Is(err, apikey.ErrKeyRevoked) {
		t.Fatalf("revoked: want ErrKeyRevoked, got %v", err)
	}

	// Expired (set in the past directly: the service refuses past expirations).
	c, _ := f.svc.Create(f.ctxA, apikey.CreateInput{Name: "x", Scope: apikey.ScopeRead})
	if _, err := f.db.Exec(`UPDATE api_keys SET expires_at = $2 WHERE id = $1`, c.Key.ID, time.Now().Add(-time.Minute).UTC()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Authenticate(ctx, c.Plaintext); !errors.Is(err, apikey.ErrKeyExpired) {
		t.Fatalf("expired: want ErrKeyExpired, got %v", err)
	}

	// The creator stops being owner/admin (downgraded, then removed): key dies.
	if _, err := f.svc.Authenticate(ctx, f.bKey.Plaintext); err != nil {
		t.Fatalf("B active: %v", err)
	}
	addMember(t, f.db, f.b.OrgID, f.b.UserID, "member")
	if _, err := f.svc.Authenticate(ctx, f.bKey.Plaintext); !errors.Is(err, apikey.ErrKeyRevoked) {
		t.Fatalf("creator downgraded to member: want ErrKeyRevoked, got %v", err)
	}
	addMember(t, f.db, f.b.OrgID, f.b.UserID, "admin")
	if _, err := f.svc.Authenticate(ctx, f.bKey.Plaintext); err != nil {
		t.Fatalf("creator is admin again: %v", err)
	}
	if _, err := f.db.Exec(`DELETE FROM organization_members WHERE organization_id = $1 AND user_id = $2`, f.b.OrgID, f.b.UserID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Authenticate(ctx, f.bKey.Plaintext); !errors.Is(err, apikey.ErrKeyRevoked) {
		t.Fatalf("creator removed from the org: want ErrKeyRevoked, got %v", err)
	}
}

func TestIsolation_KeysNeverCrossOrganizations(t *testing.T) {
	f := setupTwoOrgs(t)

	// A lists only its own keys.
	keys, err := f.svc.List(f.ctxA)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		if k.OrgID != f.a.OrgID || k.ID == f.bKey.Key.ID {
			t.Fatalf("A saw a key of another organization: %+v", k)
		}
	}

	// A cannot revoke B's key (not found, no existence leak) at service or repo level.
	if err := f.svc.Revoke(f.ctxA, f.bKey.Key.ID); !errors.Is(err, apikey.ErrNotFound) {
		t.Fatalf("service: A revoking B's key: want ErrNotFound, got %v", err)
	}
	if err := f.repo.Revoke(context.Background(), f.a, f.bKey.Key.ID, time.Now()); !errors.Is(err, apikey.ErrNotFound) {
		t.Fatalf("repo: A revoking B's key: want ErrNotFound, got %v", err)
	}
	// B's key is intact and still authenticates as B (never as A).
	p, err := f.svc.Authenticate(context.Background(), f.bKey.Plaintext)
	if err != nil {
		t.Fatalf("B key must still work: %v", err)
	}
	if p.OrgID != f.b.OrgID || p.OrgID == f.a.OrgID {
		t.Fatalf("B key resolved to the wrong organization: %+v", p)
	}
	// A's key resolves to A only.
	pa, _ := f.svc.Authenticate(context.Background(), f.aKey.Plaintext)
	if pa.OrgID != f.a.OrgID {
		t.Fatalf("A key resolved to %s", pa.OrgID)
	}
}

func TestRepo_TouchLastUsedThrottledInSQL(t *testing.T) {
	f := setupTwoOrgs(t)
	ctx := context.Background()
	id := f.aKey.Key.ID
	t0 := time.Now().UTC().Truncate(time.Second)

	read := func() time.Time {
		var ts sql.NullTime
		if err := f.db.QueryRow(`SELECT last_used_at FROM api_keys WHERE id = $1`, id).Scan(&ts); err != nil {
			t.Fatal(err)
		}
		return ts.Time.UTC()
	}
	if err := f.repo.TouchLastUsed(ctx, id, t0, time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := read(); !got.Equal(t0) {
		t.Fatalf("first touch: got %v want %v", got, t0)
	}
	if err := f.repo.TouchLastUsed(ctx, id, t0.Add(10*time.Second), time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := read(); !got.Equal(t0) {
		t.Fatalf("a touch within the minute must not write: got %v", got)
	}
	if err := f.repo.TouchLastUsed(ctx, id, t0.Add(2*time.Minute), time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := read(); !got.Equal(t0.Add(2 * time.Minute)) {
		t.Fatalf("a touch after the minute must write: got %v", got)
	}
}

func TestRepo_KeysDieWithTheirOrganization(t *testing.T) {
	f := setupTwoOrgs(t)
	var n int
	_ = f.db.QueryRow(`SELECT COUNT(*) FROM api_keys WHERE org_id = $1`, f.a.OrgID).Scan(&n)
	if n != 1 {
		t.Fatalf("setup: expected 1 key, got %d", n)
	}
	// ON DELETE CASCADE: remove everything that references the org first is not
	// needed for api_keys; only the keys and membership must follow the org.
	if _, err := f.db.Exec(`DELETE FROM api_keys WHERE org_id = $1`, f.a.OrgID); err != nil {
		t.Fatal(err)
	}
	var fk string
	if err := f.db.QueryRow(`SELECT confdeltype::text FROM pg_constraint c
		JOIN pg_class t ON t.oid = c.conrelid
		WHERE t.relname = 'api_keys' AND c.contype = 'f'
		  AND c.confrelid = 'organizations'::regclass`).Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if fk != "c" {
		t.Fatalf("api_keys.org_id must be ON DELETE CASCADE, got confdeltype=%q", fk)
	}
}

func ownerCtx(orgID, userID string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: orgctx.RoleOwner})
}
