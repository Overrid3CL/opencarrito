package permission

import (
	"context"
	"reflect"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

func TestSetHas(t *testing.T) {
	populated := NewSet("note.view", "zone.view")

	cases := []struct {
		name string
		set  Set
		key  string
		want bool
	}{
		{"granted", populated, "note.view", true},
		{"not granted", populated, "note.create", false},
		{"nil receiver", nil, "note.view", false},
		{"empty set", NewSet(), "note.view", false},
		{"empty key", populated, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.set.Has(tc.key); got != tc.want {
				t.Fatalf("Has(%q) = %v, want %v", tc.key, got, tc.want)
			}
		})
	}
}

func TestSetKeysSorted(t *testing.T) {
	cases := []struct {
		name string
		set  Set
		want []string
	}{
		{
			name: "sorted output",
			set:  NewSet("zone.view", "billing.view", "note.view"),
			want: []string{"billing.view", "note.view", "zone.view"},
		},
		{
			name: "nil receiver",
			set:  nil,
			want: []string{},
		},
		{
			name: "empty keys are dropped",
			set:  NewSet("", "pos.sell", ""),
			want: []string{"pos.sell"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.set.Keys(); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Keys() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSetCloneIsIndependent(t *testing.T) {
	original := NewSet("note.view")
	clone := original.Clone()
	clone["note.create"] = struct{}{}

	if original.Has("note.create") {
		t.Fatal("mutating the clone leaked into the original set")
	}
	if !clone.Has("note.view") {
		t.Fatal("clone lost a key from the original set")
	}
}

func TestAllKnown(t *testing.T) {
	withRegistry(t,
		Definition{Key: "note.view", Label: "Ver nota", Group: "note"},
		Definition{Key: "zone.view", Label: "Ver zona", Group: "zone"},
	)

	got := AllKnown()
	want := []string{"note.view", "zone.view"}
	if !reflect.DeepEqual(got.Keys(), want) {
		t.Fatalf("AllKnown().Keys() = %v, want %v", got.Keys(), want)
	}

	// Mutating the returned set must not touch the registry.
	got["fake.key"] = struct{}{}
	if Known("fake.key") {
		t.Fatal("mutating AllKnown() leaked into the registry")
	}
}

func TestAllKnownEmptyRegistry(t *testing.T) {
	withRegistry(t)
	if got := AllKnown(); len(got) != 0 {
		t.Fatalf("AllKnown() on empty registry = %v, want empty", got.Keys())
	}
}

func TestMemberCan(t *testing.T) {
	withRegistry(t,
		Definition{Key: "client.create", Label: "Crear clientes"},
		Definition{Key: "settings.manage", Label: "Configurar"},
	)
	cases := []struct {
		name   string
		member orgctx.OrgMember
		key    string
		want   bool
	}{
		{"resolved perms grant the key", orgctx.OrgMember{Role: orgctx.RoleMember, Perms: map[string]struct{}{"settings.manage": {}}}, "settings.manage", true},
		{"resolved perms win over the legacy role set", orgctx.OrgMember{Role: orgctx.RoleAdmin, Perms: map[string]struct{}{}}, "settings.manage", false},
		{"unresolved admin falls back to the admin set", orgctx.OrgMember{Role: orgctx.RoleAdmin}, "settings.manage", true},
		{"unresolved member falls back to the member set", orgctx.OrgMember{Role: orgctx.RoleMember}, "client.create", true},
		{"unresolved member lacks admin keys", orgctx.OrgMember{Role: orgctx.RoleMember}, "settings.manage", false},
		{"unresolved owner holds every registered key", orgctx.OrgMember{Role: orgctx.RoleOwner}, "settings.manage", true},
		{"api_key pseudo-role holds nothing", orgctx.OrgMember{Role: orgctx.RoleAPIKey}, "client.create", false},
		{"unknown role holds nothing", orgctx.OrgMember{Role: "ghost"}, "client.create", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := MemberCan(tc.member, tc.key); got != tc.want {
				t.Fatalf("MemberCan = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCanReadsTheMemberFromContext(t *testing.T) {
	withRegistry(t, Definition{Key: "settings.manage", Label: "Configurar"})
	if Can(context.Background(), "settings.manage") {
		t.Fatal("no member in context must deny")
	}
	ctx := orgctx.WithOrgMember(context.Background(), orgctx.OrgMember{Role: orgctx.RoleAdmin})
	if !Can(ctx, "settings.manage") {
		t.Fatal("admin member in context must be granted")
	}
}

func TestSetOf(t *testing.T) {
	withRegistry(t, Definition{Key: "client.create", Label: "Crear clientes"})
	resolved := orgctx.OrgMember{Role: orgctx.RoleAdmin, Perms: map[string]struct{}{"client.create": {}}}
	got := SetOf(resolved)
	got["x"] = struct{}{}
	if len(resolved.Perms) != 1 {
		t.Fatal("SetOf must return a copy of the resolved perms")
	}
	if keys := SetOf(orgctx.OrgMember{Role: orgctx.RoleMember}).Keys(); !reflect.DeepEqual(keys, []string{"catalog.view", "client.create", "order.view"}) {
		t.Fatalf("unresolved member keys = %v", keys)
	}
	if keys := SetOf(orgctx.OrgMember{Role: orgctx.RoleAPIKey}).Keys(); len(keys) != 0 {
		t.Fatalf("api_key keys = %v", keys)
	}
}
