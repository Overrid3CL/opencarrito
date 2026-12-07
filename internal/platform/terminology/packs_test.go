package terminology

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
)

func TestEveryKeyHasADefault(t *testing.T) {
	for _, k := range declaredKeys {
		if DefaultLabels[k] == "" {
			t.Errorf("key %q has no value in DefaultLabels", k)
		}
	}
	if len(DefaultLabels) != len(declaredKeys) {
		t.Errorf("DefaultLabels has %d entries but keys.go declares %d: a default without a declared key is dead", len(DefaultLabels), len(declaredKeys))
	}
}

// declaredKeys mirrors the constants of keys.go. A new key must be added here
// (and to DefaultLabels) or TestEveryKeyHasADefault fails.
var declaredKeys = []string{
	KeyClient, KeyClientPlural, KeyClientLocation, KeyClientLocationPlural,
	KeyActionCreateClient, KeyActionAddFirstClient, KeyEmptyClients,
}

func TestPacksOnlyUseKnownKeys(t *testing.T) {
	for code, pack := range packs {
		if !industry.Valid(code) {
			t.Errorf("pack for %q does not belong to a registered industry", code)
		}
		for k, v := range pack {
			if _, ok := DefaultLabels[k]; !ok {
				t.Errorf("pack %q uses unknown key %q", code, k)
			}
			if v == "" {
				t.Errorf("pack %q has an empty value for %q", code, k)
			}
		}
	}
}

func TestStaticStoreLoadPack(t *testing.T) {
	cases := []struct {
		name string
		code string
		want map[string]string
	}{
		{"salud", industry.CodeSalud, packs[industry.CodeSalud]},
		{"educacion", industry.CodeEducacion, packs[industry.CodeEducacion]},
		// "general" has no pack on purpose: it speaks DefaultLabels.
		{"general", industry.CodeGeneral, map[string]string{}},
		{"unknown code", "taller_barcos", map[string]string{}},
		{"empty code", "", map[string]string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := StaticStore{}.LoadPack(tc.code)
			if err != nil {
				t.Fatalf("LoadPack(%q): unexpected error %v", tc.code, err)
			}
			if got == nil {
				t.Fatalf("LoadPack(%q) returned a nil map", tc.code)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("LoadPack(%q) = %v, want %v", tc.code, got, tc.want)
			}
			for k, want := range tc.want {
				if got[k] != want {
					t.Fatalf("LoadPack(%q)[%q] = %q, want %q", tc.code, k, got[k], want)
				}
			}
		})
	}
}

func TestStaticStoreLoadOverridesIsEmpty(t *testing.T) {
	for _, orgID := range []string{"org1", ""} {
		got, err := StaticStore{}.LoadOverrides(orgID)
		if err != nil {
			t.Fatalf("LoadOverrides(%q): %v", orgID, err)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("LoadOverrides(%q) = %v, want a non-nil empty map", orgID, got)
		}
	}
}

// The resolver caches the pack for the process lifetime, so LoadPack must never
// hand out the package-level map: one mutating caller would rewrite the labels
// of every tenant of that vertical.
func TestStaticStoreLoadPackReturnsDefensiveCopy(t *testing.T) {
	first, err := StaticStore{}.LoadPack(industry.CodeSalud)
	if err != nil {
		t.Fatal(err)
	}
	first[KeyClient] = "Mutado"
	delete(first, KeyClientPlural)

	again, _ := StaticStore{}.LoadPack(industry.CodeSalud)
	if again[KeyClient] != "Paciente" || again[KeyClientPlural] != "Pacientes" {
		t.Fatalf("mutating a LoadPack result corrupted the registry: %v", again)
	}
}

// The default industry must read exactly like DefaultLabels, and the example
// industries must differ from it on the entity.
func TestIndustriesResolveTheirEntity(t *testing.T) {
	cases := []struct {
		industry string
		singular string
		plural   string
		create   string
	}{
		{industry.CodeGeneral, "Cliente", "Clientes", "Nuevo cliente"},
		{industry.CodeSalud, "Paciente", "Pacientes", "Nuevo paciente"},
		{industry.CodeEducacion, "Estudiante", "Estudiantes", "Nuevo estudiante"},
		{"desconocida", "Cliente", "Clientes", "Nuevo cliente"},
	}
	ctx := context.Background()
	for _, tc := range cases {
		t.Run(tc.industry, func(t *testing.T) {
			r := NewResolver(StaticStore{}, "org-packs-"+tc.industry, tc.industry)
			t.Cleanup(func() { InvalidateCache("org-packs-" + tc.industry) })
			if got := r.T(ctx, KeyClient); got != tc.singular {
				t.Errorf("client = %q, want %q", got, tc.singular)
			}
			if got := r.T(ctx, KeyClientPlural); got != tc.plural {
				t.Errorf("clientPlural = %q, want %q", got, tc.plural)
			}
			if got := r.T(ctx, KeyActionCreateClient); got != tc.create {
				t.Errorf("action.create_client = %q, want %q", got, tc.create)
			}
			// Keys a pack does not redefine fall to the default.
			if got := r.T(ctx, KeyClientLocation); got != DefaultLabels[KeyClientLocation] {
				t.Errorf("clientLocation = %q, want the default %q", got, DefaultLabels[KeyClientLocation])
			}
		})
	}
}
