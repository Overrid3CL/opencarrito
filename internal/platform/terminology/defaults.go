package terminology

// DefaultLabels is the system fallback (lowest priority): the generic
// vocabulary of the opencarrito, which is also what the "general" industry
// speaks. Changing a value here changes every organization without a pack or
// override for that key, and the texts the E2E suite (web/e2e) looks for.
var DefaultLabels = map[string]string{
	KeyClient:               "Cliente",
	KeyClientPlural:         "Clientes",
	KeyClientLocation:       "Dirección",
	KeyClientLocationPlural: "Direcciones",

	KeyActionCreateClient:   "Nuevo cliente",
	KeyActionAddFirstClient: "Agrega tu primer cliente",
	KeyEmptyClients:         "Aún no tienes clientes registrados. Crea el primero para empezar.",
}
