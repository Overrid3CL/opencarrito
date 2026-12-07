package seed

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

// El seed demo debe dejar la organización con sus 3 roles de sistema y al
// usuario demo enlazado al rol owner (RBAC por organización).
func TestRun_SeedsSystemRolesForDemoOrg(t *testing.T) {
	cfg := config.Load()
	db, err := database.Open(cfg.Database)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if _, err := Run(ctx, db, Options{Config: seedTestConfig(cfg)}); err != nil {
		t.Fatalf("seed: %v", err)
	}

	var roles int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM org_roles r JOIN organizations o ON o.id = r.organization_id
		 WHERE o.slug = 'demo' AND r.is_system AND r.slug IN ('owner','admin','member')`).Scan(&roles); err != nil {
		t.Fatal(err)
	}
	if roles != 3 {
		t.Fatalf("demo org must have 3 system roles, got %d", roles)
	}
	var linked string
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(r.slug, '') FROM organization_members om
		 JOIN organizations o ON o.id = om.organization_id
		 JOIN users u ON u.id = om.user_id
		 LEFT JOIN org_roles r ON r.id = om.role_id
		 WHERE o.slug = 'demo' AND LOWER(u.email) = LOWER($1)`, seedTestConfig(cfg).Auth.SeedUserEmail).Scan(&linked); err != nil {
		t.Fatal(err)
	}
	if linked != "owner" {
		t.Fatalf("demo user must hold the owner system role, got %q", linked)
	}
}
