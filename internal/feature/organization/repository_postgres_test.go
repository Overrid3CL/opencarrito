package organization

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	_ "github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	_ "github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	_ "github.com/Overrid3CL/opencarrito/internal/feature/payment"
	_ "github.com/Overrid3CL/opencarrito/internal/feature/publiclink"
	_ "github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/google/uuid"
)

func envOr(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fb
}

func openOrgTestDB(t *testing.T) *sql.DB {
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
		t.Skipf("skipping org integration test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func setupOrgRepo(t *testing.T) (Repository, *sql.DB, context.Context) {
	t.Helper()
	db := openOrgTestDB(t)

	// Order matches migrateall.Catalog: auth → org → audit → client migrations → PostClient
	all := append(auth.Migrations(), Migrations(db)...)
	all = append(all, audit.Migrations()...)
	all = append(all, client.Migrations()...)
	all = append(all, PostClientMigrations(db)...)
	if err := database.RunMigrations(db, all); err != nil {
		t.Fatalf("org migrations: %v", err)
	}
	return NewPostgresRepository(db), db, context.Background()
}

// seedUser inserts a bare user row and registers cleanup.
func seedUser(t *testing.T, db *sql.DB) string {
	t.Helper()
	userID := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(
		`INSERT INTO users (id, email, password_hash, role, created_at) VALUES ($1, $2, '', 'user', $3)`,
		userID, userID+"@test.local", now,
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id = $1`, userID) })
	return userID
}

func makeOrg(t *testing.T, r Repository, db *sql.DB, ctx context.Context) (Organization, string) {
	t.Helper()
	userID := seedUser(t, db)
	org, err := r.CreateOrg(ctx, uuid.NewString(), "Test Org", "slug-"+uuid.NewString()[:8], "general", userID)
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM organizations WHERE id = $1`, org.ID) })
	return org, userID
}

func TestRepository_OrgCRUD(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, _ := makeOrg(t, r, db, ctx)

	byID, err := r.GetOrgByID(ctx, org.ID)
	if err != nil || byID.Name != "Test Org" {
		t.Fatalf("GetOrgByID: err=%v org=%+v", err, byID)
	}

	bySlug, err := r.GetOrgBySlug(ctx, org.Slug)
	if err != nil || bySlug.ID != org.ID {
		t.Fatalf("GetOrgBySlug: err=%v", err)
	}

	updated, err := r.UpdateOrg(ctx, org.ID, OrgUpdate{Name: "Renamed Org", LegalName: "Legal SA"}, org.Slug)
	if err != nil || updated.Name != "Renamed Org" || updated.LegalName != "Legal SA" {
		t.Fatalf("UpdateOrg: err=%v org=%+v", err, updated)
	}

	if err := r.DeleteOrg(ctx, org.ID); err != nil {
		t.Fatalf("DeleteOrg: %v", err)
	}
	if _, err := r.GetOrgByID(ctx, org.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestRepository_ListOrgsByUser(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, userID := makeOrg(t, r, db, ctx)

	if _, err := r.AddMember(ctx, uuid.NewString(), org.ID, userID, "owner"); err != nil {
		t.Fatalf("AddMember for list: %v", err)
	}

	orgs, err := r.ListOrgsByUser(ctx, userID)
	if err != nil {
		t.Fatalf("ListOrgsByUser: %v", err)
	}
	found := false
	for _, o := range orgs {
		if o.ID == org.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected org %q in list, got %v", org.ID, orgs)
	}
}

func TestRepository_EnabledModules(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, _ := makeOrg(t, r, db, ctx)

	updated, err := r.UpdateEnabledModules(ctx, org.ID, []string{"billing", "inventory"})
	if err != nil {
		t.Fatalf("UpdateEnabledModules: %v", err)
	}
	if len(updated.EnabledModules) != 2 {
		t.Fatalf("expected 2 modules, got %v", updated.EnabledModules)
	}

	settings := modules.ModuleSettings{"billing": {"enabled": true}}
	updated2, err := r.UpdateModuleSettings(ctx, org.ID, settings)
	if err != nil {
		t.Fatalf("UpdateModuleSettings: %v", err)
	}
	if !updated2.ModuleSettings["billing"]["enabled"] {
		t.Fatalf("module settings not persisted: %+v", updated2.ModuleSettings)
	}
}

func TestRepository_Members(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, creatorID := makeOrg(t, r, db, ctx)
	memberID := seedUser(t, db)

	// Add creator as owner.
	if _, err := r.AddMember(ctx, uuid.NewString(), org.ID, creatorID, "owner"); err != nil {
		t.Fatalf("AddMember owner: %v", err)
	}
	// Add second member.
	if _, err := r.AddMember(ctx, uuid.NewString(), org.ID, memberID, "member"); err != nil {
		t.Fatalf("AddMember member: %v", err)
	}

	m, err := r.GetMember(ctx, org.ID, memberID)
	if err != nil || m.Role != "member" {
		t.Fatalf("GetMember: err=%v member=%+v", err, m)
	}

	list, err := r.ListMembers(ctx, org.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("ListMembers: err=%v len=%d", err, len(list))
	}

	if err := r.UpdateMemberRole(ctx, org.ID, memberID, "admin"); err != nil {
		t.Fatalf("UpdateMemberRole: %v", err)
	}
	m, _ = r.GetMember(ctx, org.ID, memberID)
	if m.Role != "admin" {
		t.Fatalf("expected role=admin, got %q", m.Role)
	}

	n, err := r.CountOwners(ctx, org.ID)
	if err != nil || n != 1 {
		t.Fatalf("CountOwners: err=%v n=%d", err, n)
	}

	if err := r.RemoveMember(ctx, org.ID, memberID); err != nil {
		t.Fatalf("RemoveMember: %v", err)
	}
	list, _ = r.ListMembers(ctx, org.ID)
	if len(list) != 1 {
		t.Fatalf("expected 1 member after remove, got %d", len(list))
	}
}

func TestRepository_Invitations(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, inviterID := makeOrg(t, r, db, ctx)
	inviteeID := seedUser(t, db)

	tokenHash := uuid.NewString()
	expires := time.Now().Add(24 * time.Hour)
	inv, err := r.CreateInvitation(ctx, uuid.NewString(), org.ID, "invitee@test.local", "member", inviterID, tokenHash, expires)
	if err != nil {
		t.Fatalf("CreateInvitation: %v", err)
	}

	found, err := r.FindInvitationByToken(ctx, tokenHash)
	if err != nil || found.ID != inv.ID {
		t.Fatalf("FindInvitationByToken: err=%v", err)
	}

	pending, err := r.ListPendingInvitations(ctx, org.ID)
	if err != nil || len(pending) != 1 {
		t.Fatalf("ListPendingInvitations: err=%v len=%d", err, len(pending))
	}

	// Add the invitee as member so AcceptInvitation FK is satisfied.
	if _, err := r.AddMember(ctx, uuid.NewString(), org.ID, inviteeID, "member"); err != nil {
		t.Fatalf("AddMember for accept: %v", err)
	}
	if _, err := r.AcceptInvitation(ctx, tokenHash); err != nil {
		t.Fatalf("AcceptInvitation: %v", err)
	}
	pending, _ = r.ListPendingInvitations(ctx, org.ID)
	if len(pending) != 0 {
		t.Fatalf("accepted invitation should not appear in pending, got %d", len(pending))
	}

	// Revoke a fresh invitation.
	tokenHash2 := uuid.NewString()
	inv2, err := r.CreateInvitation(ctx, uuid.NewString(), org.ID, "other@test.local", "member", inviterID, tokenHash2, expires)
	if err != nil {
		t.Fatalf("CreateInvitation 2: %v", err)
	}
	if err := r.RevokeInvitation(ctx, inv2.ID, org.ID); err != nil {
		t.Fatalf("RevokeInvitation: %v", err)
	}
	if _, err := r.FindInvitationByToken(ctx, tokenHash2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after revoke, got %v", err)
	}
	// Revoking with a mismatched org must delete nothing and report ErrNotFound (cross-tenant IDOR guard).
	tokenHash3 := uuid.NewString()
	inv3, err := r.CreateInvitation(ctx, uuid.NewString(), org.ID, "third@test.local", "member", inviterID, tokenHash3, expires)
	if err != nil {
		t.Fatalf("CreateInvitation 3: %v", err)
	}
	if err := r.RevokeInvitation(ctx, inv3.ID, uuid.NewString()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("RevokeInvitation wrong org: want ErrNotFound, got %v", err)
	}
	if _, err := r.FindInvitationByToken(ctx, tokenHash3); err != nil {
		t.Fatalf("invitation should survive cross-tenant revoke, got %v", err)
	}
}

func TestRepository_TaxRates(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, _ := makeOrg(t, r, db, ctx)

	tr, err := r.CreateTaxRate(ctx, TaxRate{
		ID: uuid.NewString(), OrgID: org.ID, Name: "IVA", Percent: 19, IsDefault: false,
	})
	if err != nil {
		t.Fatalf("CreateTaxRate: %v", err)
	}

	got, err := r.GetTaxRate(ctx, org.ID, tr.ID)
	if err != nil || got.Percent != 19 {
		t.Fatalf("GetTaxRate: err=%v got=%+v", err, got)
	}

	list, err := r.ListTaxRates(ctx, org.ID)
	if err != nil || len(list) < 1 {
		t.Fatalf("ListTaxRates: err=%v len=%d", err, len(list))
	}

	// Aunque la tasa se creó con is_default=false, GetDefaultTaxRate cae a la
	// única tasa existente en lugar de devolver ErrNotFound.
	fallback, err := r.GetDefaultTaxRate(ctx, org.ID)
	if err != nil || fallback.ID != tr.ID {
		t.Fatalf("GetDefaultTaxRate fallback: err=%v got=%+v", err, fallback)
	}

	tr.Name = "IVA Chile"
	tr.Percent = 20
	updated, err := r.UpdateTaxRate(ctx, tr)
	if err != nil || updated.Percent != 20 {
		t.Fatalf("UpdateTaxRate: err=%v got=%+v", err, updated)
	}

	if err := r.SetDefaultTaxRate(ctx, org.ID, tr.ID); err != nil {
		t.Fatalf("SetDefaultTaxRate: %v", err)
	}
	def, err := r.GetDefaultTaxRate(ctx, org.ID)
	if err != nil || def.ID != tr.ID {
		t.Fatalf("GetDefaultTaxRate: err=%v got=%+v", err, def)
	}

	if err := r.DeleteTaxRate(ctx, org.ID, tr.ID); err != nil {
		t.Fatalf("DeleteTaxRate: %v", err)
	}
	if _, err := r.GetTaxRate(ctx, org.ID, tr.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestRepository_LogoPath(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, _ := makeOrg(t, r, db, ctx)

	if _, err := r.UpdateOrgLogoPath(ctx, org.ID, "/logos/test.png"); err != nil {
		t.Fatalf("UpdateOrgLogoPath: %v", err)
	}
	path, err := r.GetOrgLogoPath(ctx, org.ID)
	if err != nil || path != "/logos/test.png" {
		t.Fatalf("GetOrgLogoPath: err=%v path=%q", err, path)
	}
}

func TestRepository_ResolveMember(t *testing.T) {
	r, db, ctx := setupOrgRepo(t)
	org, userID := makeOrg(t, r, db, ctx)

	if _, err := r.AddMember(ctx, uuid.NewString(), org.ID, userID, "owner"); err != nil {
		t.Fatalf("AddMember: %v", err)
	}

	member, err := r.ResolveMember(ctx, userID, org.ID)
	if err != nil || member.Role != "owner" || member.OrgID != org.ID {
		t.Fatalf("ResolveMember: err=%v member=%+v", err, member)
	}

	// Non-member returns error.
	stranger := seedUser(t, db)
	if _, err := r.ResolveMember(ctx, stranger, org.ID); err == nil {
		t.Fatal("expected error for non-member, got nil")
	}
}
