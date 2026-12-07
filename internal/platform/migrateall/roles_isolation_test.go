package migrateall_test

// Aislamiento de org_roles / org_role_permissions entre tenants contra el catálogo
// completo: las dos organizaciones A y B reciben sus roles de sistema por el
// trigger y un rol de A no es legible ni usable desde B.

import (
	"context"
	"errors"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	testdb "github.com/Overrid3CL/opencarrito/internal/platform/testutil/db"
)

func TestIsolation_OrgRoles(t *testing.T) {
	db := testdb.Open(t)
	orgA, _ := testdb.SeedOrg(t, db)
	orgB, _ := testdb.SeedOrg(t, db)
	roles := organization.NewPostgresRepository(db).(organization.RolesRepository)
	ctx := context.Background()

	listA, err := roles.ListRoles(ctx, orgA)
	if err != nil || len(listA) != 3 {
		t.Fatalf("org A must have its 3 system roles seeded: %v err=%v", listA, err)
	}
	for _, r := range listA {
		if r.OrganizationID != orgA || !r.IsSystem {
			t.Fatalf("unexpected role in A: %+v", r)
		}
		if _, err := roles.GetRole(ctx, orgB, r.ID); !errors.Is(err, organization.ErrRoleNotFound) {
			t.Fatalf("B must not read A's role %s: %v", r.Slug, err)
		}
	}

	custom, err := roles.CreateRole(ctx, organization.Role{
		OrganizationID: orgA, Slug: "ventas", Name: "Ventas", BaseRole: "member",
	}, []string{"client.edit"})
	if err != nil {
		t.Fatalf("create custom role in A: %v", err)
	}
	if err := roles.ReplaceRolePermissions(ctx, orgB, custom.ID, nil); !errors.Is(err, organization.ErrRoleNotFound) {
		t.Fatalf("B must not rewrite A's grants: %v", err)
	}
	if err := roles.DeleteRole(ctx, orgB, custom.ID, ""); !errors.Is(err, organization.ErrRoleNotFound) {
		t.Fatalf("B must not delete A's role: %v", err)
	}
	if keys, err := roles.RoleGrants(ctx, custom.ID); err != nil || len(keys) != 1 {
		t.Fatalf("A's grants must be intact: %v err=%v", keys, err)
	}
	listB, err := roles.ListRoles(ctx, orgB)
	if err != nil || len(listB) != 3 {
		t.Fatalf("B must only see its own roles: %v err=%v", listB, err)
	}
}
