package terminology

import (
	"maps"

	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
)

// StaticStore implements StoreLoader with the industry packs embedded in the
// binary. There is no terminology table: LoadOverrides always returns an empty
// map. Per-organization overrides are an extension point, not a feature: the
// day they exist in the database, this implementation (or one that wraps it)
// loads them and nothing else changes, because the resolver already composes
// override > pack > DefaultLabels. See docs/industrias-y-terminologia.md.
//
// It is a value type so it can be passed as terminology.StaticStore{}.
type StaticStore struct{}

// packs holds the label packs by industry code. The values here are EXAMPLES
// for the three example industries of internal/platform/industry; replace them
// together with the profiles. An industry without an entry (the "general" one
// on purpose, and any unknown code) resolves to DefaultLabels. Keys come from
// keys.go, never string literals; TestPacksOnlyUseKnownKeys enforces it.
var packs = map[string]map[string]string{
	industry.CodeSalud: {
		KeyClient:               "Paciente",
		KeyClientPlural:         "Pacientes",
		KeyActionCreateClient:   "Nuevo paciente",
		KeyActionAddFirstClient: "Agrega tu primer paciente",
		KeyEmptyClients:         "Aún no tienes pacientes registrados. Crea el primero para empezar.",
	},
	industry.CodeEducacion: {
		KeyClient:               "Estudiante",
		KeyClientPlural:         "Estudiantes",
		KeyActionCreateClient:   "Nuevo estudiante",
		KeyActionAddFirstClient: "Agrega tu primer estudiante",
		KeyEmptyClients:         "Aún no tienes estudiantes registrados. Crea el primero para empezar.",
	},
}

// LoadPack returns the pack of an industry code. An unknown or empty code
// returns an empty map and a nil error: a vertical without a pack degrades to
// DefaultLabels instead of failing the request.
//
// The result is a defensive copy: the resolver caches the map for the process
// lifetime, so handing out the package-level pack would let any caller rewrite
// the labels of every tenant of that vertical.
func (StaticStore) LoadPack(industryCode string) (map[string]string, error) {
	pack, ok := packs[industryCode]
	if !ok {
		// Empty, not nil: callers may range or write over the result.
		return map[string]string{}, nil
	}
	return maps.Clone(pack), nil
}

// LoadOverrides returns the per-organization overrides: always empty here (see
// the type comment).
func (StaticStore) LoadOverrides(string) (map[string]string, error) {
	return map[string]string{}, nil
}
