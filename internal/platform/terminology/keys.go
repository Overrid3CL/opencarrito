package terminology

// Term keys. Every key declared here MUST have a value in DefaultLabels
// (defaults.go): TestEveryKeyHasADefault enforces it. Packs (packs.go) and
// per-organization overrides can only reference these keys.
//
// Keys are dotted when they group (action.*) and camelCase when they are a
// plain noun; the frontend receives them as they are (web/lib/terminology.ts).
const (
	// The main entity of the opencarrito.
	KeyClient               = "client"
	KeyClientPlural         = "clientPlural"
	KeyClientLocation       = "clientLocation"
	KeyClientLocationPlural = "clientLocationPlural"

	// Texts that carry the entity in a fixed phrase. They are keys of their own
	// (and not "Nuevo " + client) because gender and number agreement belongs
	// to the vertical's pack, not to string concatenation.
	KeyActionCreateClient   = "action.create_client"
	KeyActionAddFirstClient = "action.add_first_client"
	KeyEmptyClients         = "empty.clients"
)
