package onboard

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
	"github.com/google/uuid"
)

func TestValidate_RejectsUnknownPlatformRole(t *testing.T) {
	err := validate(Options{OrgName: "X", Slug: "x", AdminEmail: "a@b.cl", PlatformRole: "superuser"})
	if err == nil {
		t.Fatal("unknown platform role must be rejected")
	}
	if err := validate(Options{OrgName: "X", Slug: "x", AdminEmail: "a@b.cl", PlatformRole: "admin"}); err != nil {
		t.Fatalf("admin is valid: %v", err)
	}
	if err := validate(Options{OrgName: "X", Slug: "x", AdminEmail: "a@b.cl"}); err != nil {
		t.Fatalf("empty is valid: %v", err)
	}
}

// Creating a tenant makes its administrator OWNER of the organization
// (organization_members.role) but must NOT make them a platform operator.
func TestRun_TenantOwnerIsNotPlatformAdmin(t *testing.T) {
	db := testdb.OpenTest(t)
	tag := strings.ReplaceAll(uuid.NewString(), "-", "")[:10]
	email := "owner-" + tag + "@test.local"
	cfg := config.Load()
	cfg.AppEnv = "development"
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM organizations WHERE slug = $1`, "t-"+tag)
		_, _ = db.Exec(`DELETE FROM users WHERE email = $1`, email)
	})

	res, err := Run(context.Background(), db, cfg, Options{
		OrgName: "Tenant " + tag, Slug: "t-" + tag, IndustryCode: "general",
		AdminEmail: email, AdminPassword: "Password123!", AdminOrgRole: "owner",
		Migrate: true,
	})
	if err != nil {
		t.Fatalf("onboard: %v", err)
	}
	var platformRole, orgRole string
	if err := db.QueryRow(`SELECT role FROM users WHERE id = $1`, res.UserID).Scan(&platformRole); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT role FROM organization_members WHERE user_id = $1 AND organization_id = $2`, res.UserID, res.OrgID).Scan(&orgRole); err != nil {
		t.Fatal(err)
	}
	if platformRole != authctx.RoleUser || orgRole != "owner" {
		t.Fatalf("platform role %q (want user), org role %q (want owner)", platformRole, orgRole)
	}
}

func TestSetPlatformRole_GrantRevokeList(t *testing.T) {
	db := testdb.OpenTest(t)
	ctx := context.Background()
	tag := strings.ReplaceAll(uuid.NewString(), "-", "")[:10]
	email := "Ops-" + tag + "@test.local"
	id := uuid.NewString()
	if _, err := db.Exec(`INSERT INTO users (id, email, password_hash, role, created_at, workos_user_id) VALUES ($1,$2,'','user',now(),NULL)`, id, strings.ToLower(email)); err != nil {
		t.Skipf("users table unavailable: %v", err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM users WHERE id = $1`, id) })

	got, err := SetPlatformRole(ctx, db, email, authctx.RoleAdmin) // case-insensitive e-mail
	if err != nil || got != id {
		t.Fatalf("grant: id=%q err=%v", got, err)
	}
	admins, err := ListPlatformAdmins(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, a := range admins {
		found = found || a == strings.ToLower(email)
	}
	if !found {
		t.Fatalf("granted user missing from list: %v", admins)
	}

	if _, err := SetPlatformRole(ctx, db, email, authctx.RoleUser); err != nil {
		t.Fatal(err)
	}
	var role string
	_ = db.QueryRow(`SELECT role FROM users WHERE id = $1`, id).Scan(&role)
	if role != authctx.RoleUser {
		t.Fatalf("revoke: role %q", role)
	}

	if _, err := SetPlatformRole(ctx, db, "nobody-"+tag+"@test.local", authctx.RoleAdmin); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
	if _, err := SetPlatformRole(ctx, db, email, "root"); err == nil {
		t.Fatal("invalid role must be rejected")
	}
}
