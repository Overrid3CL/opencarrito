package server

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

// This package links every feature slice, so the central registry holds the
// real catalog here. The test pins the mapping system role -> permissions of
// permission/legacy.go against it: adding a key to a slice without deciding
// which system roles get it fails this test.

// ownerOnlyHeld are the registered keys the admin role does NOT hold (they stay
// with the owner base role).
var ownerOnlyHeld = []string{"settings.delete_org"}

func TestSystemRoleKeysMatchRegistry(t *testing.T) {
	registered := permission.AllKnown()
	if len(registered) == 0 {
		t.Fatal("the registry is empty: feature slices did not register their keys")
	}

	admin := permission.LegacySetForRole(orgctx.RoleAdmin)
	for key := range admin {
		if !registered.Has(key) {
			t.Errorf("admin set holds %q, which no slice registers (typo or removed key)", key)
		}
	}
	var missing []string
	for key := range registered {
		if !admin.Has(key) {
			missing = append(missing, key)
		}
	}
	if want := permission.NewSet(ownerOnlyHeld...).Keys(); !reflect.DeepEqual(permission.NewSet(missing...).Keys(), want) {
		t.Errorf("registered keys outside the admin set = %v, want exactly %v (add new keys to legacy.go)", permission.NewSet(missing...).Keys(), want)
	}

	owner := permission.LegacySetForRole(orgctx.RoleOwner)
	if !reflect.DeepEqual(owner.Keys(), registered.Keys()) {
		t.Errorf("owner must hold every registered key")
	}

	member := permission.LegacySetForRole(orgctx.RoleMember)
	for key := range member {
		if !registered.Has(key) {
			t.Errorf("member set holds unregistered key %q", key)
		}
	}
	if keys := permission.LegacySetForRole(orgctx.RoleAPIKey).Keys(); len(keys) != 0 {
		t.Errorf("api_key pseudo-role must hold no permission, got %v", keys)
	}
}

func TestRegisteredKeysAreWellFormed(t *testing.T) {
	for _, def := range permission.All() {
		if def.Label == "" || def.GroupLabel == "" || def.GroupLabel == def.Group {
			t.Errorf("key %q needs a Spanish Label and GroupLabel: %+v", def.Key, def)
		}
		if !strings.Contains(def.Key, ".") {
			t.Errorf("key %q is not in the <feature>.<action> form", def.Key)
		}
	}
}

func TestOwnerOnlyKeysAreNotHeldByAdmin(t *testing.T) {
	admin := permission.LegacySetForRole(orgctx.RoleAdmin)
	for _, def := range permission.All() {
		if def.OwnerOnly && admin.Has(def.Key) {
			t.Errorf("owner-only key %q must not be in the admin set", def.Key)
		}
	}
}
