// Package industry holds the in-code registry of industry profiles (rubros).
//
// An industry profile is the vertical an organization says it works in. Today a
// profile carries only what the UI needs to present it (code, label and
// description for the selector); the VOCABULARY of each vertical lives in
// internal/platform/terminology (packs.go), keyed by the same code. Capabilities
// that depend on the vertical (extra fields, enabled flows...) belong here as
// new Profile fields, and consumers must ask the profile instead of branching
// on the code itself (`if code == CodeSalud`): that turns every new vertical
// into an edit of every branch.
//
// The registry is code, not a table. Adding a vertical is an entry in profiles
// plus, optionally, a terminology pack; it is not a migration. That is also why
// organizations.industry_code carries no CHECK constraint: Valid gates the
// writes, and an unknown code already stored (a retired vertical) degrades to
// the default profile instead of breaking the row.
//
// The three profiles below are EXAMPLES meant to be replaced by the ones of the
// product built on this opencarrito. See docs/industrias-y-terminologia.md.
package industry

import "slices"

// Industry codes stored in organizations.industry_code.
const (
	// CodeGeneral is the default industry: the generic vocabulary of the
	// opencarrito ("Cliente"/"Clientes").
	CodeGeneral   = "general"
	CodeSalud     = "salud"
	CodeEducacion = "educacion"
)

// Default is the code used when none is given and the fallback of Get.
const Default = CodeGeneral

// Profile describes one vertical. It is a plain value: Get hands out copies.
type Profile struct {
	Code        string
	Label       string // shown in the selectors
	Description string // one line under the label in the onboarding selector
}

// codes lists the registered codes in stable display order (default first), so
// the selector never reshuffles between requests.
var codes = []string{CodeGeneral, CodeSalud, CodeEducacion}

// profiles is the registry.
var profiles = map[string]Profile{
	CodeGeneral: {
		Code:        CodeGeneral,
		Label:       "General",
		Description: "Negocios de servicios que atienden clientes.",
	},
	CodeSalud: {
		Code:        CodeSalud,
		Label:       "Salud",
		Description: "Consultas y centros de salud que atienden pacientes.",
	},
	CodeEducacion: {
		Code:        CodeEducacion,
		Label:       "Educación",
		Description: "Academias y centros educativos que atienden estudiantes.",
	},
}

// Get returns the profile registered under code. An unknown or empty code
// returns the default profile: never an error and never a zero value, so call
// sites do not have to branch.
func Get(code string) Profile {
	if p, ok := profiles[code]; ok {
		return p
	}
	return profiles[Default]
}

// Valid reports whether code is registered. "" is NOT valid: callers apply the
// ""→Default fallback before validating.
func Valid(code string) bool {
	_, ok := profiles[code]
	return ok
}

// Codes returns the registered codes in stable order (default first). The
// caller gets a copy it may sort or filter.
func Codes() []string {
	return slices.Clone(codes)
}

// All returns the registered profiles in the order of Codes, to paint the
// selectors.
func All() []Profile {
	out := make([]Profile, 0, len(codes))
	for _, c := range codes {
		out = append(out, profiles[c])
	}
	return out
}
