package permission

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// wantAdminKeys restates the system-role catalog independently from legacy.go
// so that an accidental edit of the frozen snapshot fails the suite.
var wantAdminKeys = []string{
	"apikey.manage",
	"assistant.use",
	"audit.view",
	"catalog.view",
	"client.archive", "client.create", "client.edit", "client.restore",
	"client.view_internal_notes",
	"order.view",
	"payment.manage",
	"publiclink.manage",
	"settings.manage",
	"store.manage",
	"team.manage", "team.view",
}

// wantMemberKeys is the exact member snapshot: members may add clients and
// nothing else (the pre-RBAC behaviour).
var wantMemberKeys = []string{"catalog.view", "client.create", "order.view"}

func TestLegacySetForRole(t *testing.T) {
	withRegistry(t,
		Definition{Key: "intake.view", Label: "Ver ingreso", Group: "intake"},
		Definition{Key: "roles.manage", Label: "Administrar roles", Group: "roles"},
	)

	cases := []struct {
		name string
		role string
		want []string
	}{
		{"owner gets every registered key", orgctx.RoleOwner, []string{"intake.view", "roles.manage"}},
		{"admin gets the full catalog", orgctx.RoleAdmin, wantAdminKeys},
		{"member gets the technician subset", orgctx.RoleMember, wantMemberKeys},
		{"api_key pseudo-role gets nothing", orgctx.RoleAPIKey, nil},
		{"unknown role gets nothing", "guest", nil},
		{"empty role gets nothing", "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := LegacySetForRole(tc.role).Keys()
			want := NewSet(tc.want...).Keys()
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("LegacySetForRole(%q) = %v, want %v", tc.role, got, want)
			}
		})
	}
}

func TestLegacyKeysHaveNoDuplicates(t *testing.T) {
	cases := []struct {
		name string
		keys []string
	}{
		{"admin", legacyAdminKeys},
		{"member", legacyMemberKeys},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seen := map[string]bool{}
			for _, key := range tc.keys {
				if seen[key] {
					t.Fatalf("duplicate key %q in the legacy %s snapshot", key, tc.name)
				}
				seen[key] = true
			}
			if len(tc.keys) != len(seen) {
				t.Fatalf("legacy %s snapshot has %d keys but %d unique", tc.name, len(tc.keys), len(seen))
			}
		})
	}
}

func TestLegacyKeysAreNamespaced(t *testing.T) {
	for _, key := range legacyAdminKeys {
		if i := strings.Index(key, "."); i <= 0 || i == len(key)-1 {
			t.Fatalf("key %q is not in the <group>.<action> form", key)
		}
	}
}

func TestLegacyMemberIsSubsetOfAdmin(t *testing.T) {
	admin := NewSet(legacyAdminKeys...)
	for _, key := range legacyMemberKeys {
		if !admin.Has(key) {
			t.Fatalf("member key %q is missing from the admin snapshot", key)
		}
	}
}

func TestLegacyMemberExcludesAdministrativeKeys(t *testing.T) {
	member := NewSet(legacyMemberKeys...)
	excluded := []string{
		"client.edit", "client.archive", "client.restore", "client.view_internal_notes",
		"settings.manage", "settings.delete_org",
		"team.view", "team.manage",
		"apikey.manage", "audit.view", "publiclink.manage", "store.manage", "payment.manage",
	}
	for _, key := range excluded {
		t.Run(key, func(t *testing.T) {
			if member.Has(key) {
				t.Fatalf("member snapshot unexpectedly grants %q", key)
			}
		})
	}
}

func TestLegacyAdminExcludesOwnerOnlyKeys(t *testing.T) {
	admin := NewSet(legacyAdminKeys...)
	for _, key := range []string{"settings.delete_org"} {
		if admin.Has(key) {
			t.Fatalf("admin snapshot must not grant the owner-only key %q", key)
		}
	}
}
