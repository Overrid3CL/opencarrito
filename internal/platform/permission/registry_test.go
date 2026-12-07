package permission

import (
	"testing"
)

// withRegistry clears the global registry, registers defs and restores the
// empty state afterwards so tests never leak into each other.
func withRegistry(t *testing.T, defs ...Definition) {
	t.Helper()
	reset()
	t.Cleanup(reset)
	if len(defs) > 0 {
		Register(defs...)
	}
}

func TestRegisterAndKnown(t *testing.T) {
	withRegistry(t,
		Definition{Key: "zone.view", Label: "Ver zona", Group: "zone", GroupLabel: "Zonas"},
		Definition{Key: "note.view", Label: "Ver nota", Group: "note", GroupLabel: "Notas"},
	)

	cases := []struct {
		name string
		key  string
		want bool
	}{
		{"registered", "zone.view", true},
		{"registered other group", "note.view", true},
		{"unregistered", "zone.assign", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Known(tc.key); got != tc.want {
				t.Fatalf("Known(%q) = %v, want %v", tc.key, got, tc.want)
			}
		})
	}
}

func TestRegisterPanics(t *testing.T) {
	cases := []struct {
		name string
		pre  []Definition
		defs []Definition
	}{
		{
			name: "empty key",
			defs: []Definition{{Key: "", Label: "Sin clave"}},
		},
		{
			name: "blank key",
			defs: []Definition{{Key: "   ", Label: "Sin clave"}},
		},
		{
			name: "duplicate across calls",
			pre:  []Definition{{Key: "quote.view", Label: "Ver cotización"}},
			defs: []Definition{{Key: "quote.view", Label: "Ver cotización otra vez"}},
		},
		{
			name: "duplicate in same call",
			defs: []Definition{
				{Key: "pos.sell", Label: "Vender"},
				{Key: "pos.sell", Label: "Vender de nuevo"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withRegistry(t, tc.pre...)
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("Register(%+v) did not panic", tc.defs)
				}
			}()
			Register(tc.defs...)
		})
	}
}

func TestAllIsSortedByKey(t *testing.T) {
	withRegistry(t,
		Definition{Key: "zone.view", Label: "Ver zona", Group: "zone"},
		Definition{Key: "note.view", Label: "Ver nota", Group: "note"},
		Definition{Key: "note.create", Label: "Crear nota", Group: "note"},
		Definition{Key: "billing.view", Label: "Ver facturación", Group: "billing"},
	)

	want := []string{"billing.view", "note.create", "note.view", "zone.view"}
	defs := All()
	if len(defs) != len(want) {
		t.Fatalf("All() returned %d definitions, want %d", len(defs), len(want))
	}
	for i, key := range want {
		if defs[i].Key != key {
			t.Fatalf("All()[%d].Key = %q, want %q", i, defs[i].Key, key)
		}
	}
}

func TestCatalogGroupsAndOrders(t *testing.T) {
	withRegistry(t,
		Definition{Key: "zone.view", Label: "Ver zona", Group: "zone", GroupLabel: "Zonas"},
		Definition{Key: "zone.assign", Label: "Asignar zona", Group: "zone", GroupLabel: "Zonas"},
		Definition{Key: "note.view", Label: "Ver nota", Group: "note", GroupLabel: "Notas"},
		Definition{Key: "note.create", Label: "Crear nota", Group: "note", GroupLabel: "Notas"},
	)

	groups := Catalog()
	if len(groups) != 2 {
		t.Fatalf("Catalog() returned %d groups, want 2", len(groups))
	}

	wantGroups := []struct {
		key   string
		label string
		perms []string
	}{
		{"note", "Notas", []string{"note.create", "note.view"}},
		{"zone", "Zonas", []string{"zone.assign", "zone.view"}},
	}
	for i, want := range wantGroups {
		got := groups[i]
		if got.Key != want.key {
			t.Fatalf("Catalog()[%d].Key = %q, want %q", i, got.Key, want.key)
		}
		if got.Label != want.label {
			t.Fatalf("Catalog()[%d].Label = %q, want %q", i, got.Label, want.label)
		}
		if len(got.Permissions) != len(want.perms) {
			t.Fatalf("group %q has %d permissions, want %d", got.Key, len(got.Permissions), len(want.perms))
		}
		for j, key := range want.perms {
			if got.Permissions[j].Key != key {
				t.Fatalf("group %q permission %d = %q, want %q", got.Key, j, got.Permissions[j].Key, key)
			}
		}
	}
}

func TestCatalogEmptyRegistry(t *testing.T) {
	withRegistry(t)
	if groups := Catalog(); len(groups) != 0 {
		t.Fatalf("Catalog() on empty registry returned %d groups, want 0", len(groups))
	}
}

func TestRegisterDerivesGroupFromKey(t *testing.T) {
	withRegistry(t,
		Definition{Key: "settings.manage", Label: "Administrar configuración"},
		Definition{Key: "roles.manage", Label: "Administrar roles"},
	)

	groups := Catalog()
	if len(groups) != 2 {
		t.Fatalf("Catalog() returned %d groups, want 2", len(groups))
	}
	if groups[0].Key != "roles" || groups[0].Label != "roles" {
		t.Fatalf("groups[0] = %+v, want key/label \"roles\"", groups[0])
	}
	if groups[1].Key != "settings" {
		t.Fatalf("groups[1].Key = %q, want \"settings\"", groups[1].Key)
	}
}

func TestOwnerOnly(t *testing.T) {
	withRegistry(t,
		Definition{Key: "settings.delete_org", Label: "Eliminar la organización", OwnerOnly: true},
		Definition{Key: "settings.manage", Label: "Configurar"},
	)
	if !OwnerOnly("settings.delete_org") {
		t.Fatal("settings.delete_org must be owner-only")
	}
	if OwnerOnly("settings.manage") || OwnerOnly("ghost.key") {
		t.Fatal("regular and unknown keys are not owner-only")
	}
}
