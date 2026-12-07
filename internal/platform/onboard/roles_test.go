package onboard

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/google/uuid"
)

// Una organización creada por onboarding (cmd/onboard-tenant) nace con sus
// roles de sistema y su admin enlazado al rol owner.
func TestRun_OnboardedOrgHasSystemRoles(t *testing.T) {
	cfg := config.Load()
	db, err := database.Open(cfg.Database)
	if err != nil {
		t.Skipf("database unavailable: %v", err)
	}
	defer db.Close()

	suffix := uuid.NewString()[:8]
	ctx := context.Background()
	res, err := Run(ctx, db, cfg, Options{
		OrgName:       "Onboard " + suffix,
		Slug:          "onboard-" + suffix,
		AdminEmail:    "admin-" + suffix + "@test.local",
		AdminPassword: "Sup3r-secreta-" + suffix,
		Migrate:       true,
	})
	if err != nil {
		t.Fatalf("onboard: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM organizations WHERE id = $1`, res.OrgID)
		_, _ = db.Exec(`DELETE FROM users WHERE id = $1`, res.UserID)
	})

	var roles int
	if err := db.QueryRow(`SELECT COUNT(1) FROM org_roles WHERE organization_id = $1 AND is_system`, res.OrgID).Scan(&roles); err != nil || roles != 3 {
		t.Fatalf("onboarded org must have 3 system roles, got %d err=%v", roles, err)
	}
	var slug string
	if err := db.QueryRow(`SELECT r.slug FROM organization_members om JOIN org_roles r ON r.id = om.role_id
		WHERE om.organization_id = $1 AND om.user_id = $2`, res.OrgID, res.UserID).Scan(&slug); err != nil || slug != "owner" {
		t.Fatalf("onboarding admin must hold the owner role, got %q err=%v", slug, err)
	}
}
