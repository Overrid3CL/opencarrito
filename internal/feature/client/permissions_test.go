package client

import (
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
)

func TestClientPermissionsForRole(t *testing.T) {
	full := ClientPermissions{CanCreate: true, CanEdit: true, CanArchive: true, CanRestore: true, CanViewInternalNotes: true}
	cases := []struct {
		role string
		want ClientPermissions
	}{
		{"owner", full},
		{"admin", full},
		{"member", ClientPermissions{CanCreate: true}},
		{"api_key", ClientPermissions{}},
		{"", ClientPermissions{}},
		{"superuser", ClientPermissions{}},
	}
	for _, tc := range cases {
		if got := ClientPermissionsForRole(tc.role); got != tc.want {
			t.Errorf("role %q: got %+v, want %+v", tc.role, got, tc.want)
		}
	}
}

func TestClientPermissionsForMember(t *testing.T) {
	onlyEdit := map[string]struct{}{PermEdit: {}}
	cases := []struct {
		name   string
		member orgctx.OrgMember
		want   ClientPermissions
	}{
		{"resolved perms are the only source", orgctx.OrgMember{Role: "admin", Perms: onlyEdit}, ClientPermissions{CanEdit: true}},
		{"unresolved member falls back to the member set", orgctx.OrgMember{Role: "member"}, ClientPermissions{CanCreate: true}},
		{"unresolved api_key holds nothing", orgctx.OrgMember{Role: orgctx.RoleAPIKey}, ClientPermissions{}},
	}
	for _, tc := range cases {
		if got := ClientPermissionsForMember(tc.member); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestClientPermissionKeysAreRegistered(t *testing.T) {
	for _, key := range []string{PermCreate, PermEdit, PermArchive, PermRestore, PermViewInternalNotes} {
		if !permission.Known(key) {
			t.Errorf("key %q is not registered", key)
		}
	}
}
