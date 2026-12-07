package modules

// disabledCodes holds module codes that are unavailable at the system level
// (e.g. missing required env vars). Set via DisableModule before serving requests.
var disabledCodes = map[string]struct{}{}

// DisableModule marks the given module codes as unavailable system-wide.
// Disabled modules are excluded from the catalog, cannot be enabled by any org,
// and are treated as inactive regardless of what is stored in the database.
func DisableModule(codes ...string) {
	for _, c := range codes {
		disabledCodes[c] = struct{}{}
	}
}

// IsDisabled reports whether a module has been disabled at the system level.
func IsDisabled(code string) bool {
	_, ok := disabledCodes[code]
	return ok
}

// Module codes for tenant features.
const (
	ModuleWorkOrders        = "work_orders"
	ModuleElectronicBilling = "electronic_billing"
	ModuleFinance           = "finance"
	ModuleQuotes            = "quotes"
	ModuleClientPortal      = "client_portal"
	ModuleNotifications     = "notifications"
	ModuleInventory         = "inventory"
	ModuleAIAssist          = "ai_assist"
)

// Flag keys for configurable module options.
const (
	FlagWorkOrdersRemoteSignature  = "remote_signature"
	FlagFinanceManualDocuments     = "manual_documents"
	FlagFinanceAutoDueDate         = "auto_due_date"
	FlagFinanceBlockWorkClose      = "block_work_close_with_balance"
	FlagNotificationsEmail         = "email_enabled"
	FlagNotificationsClientUpdates = "client_updates"
	FlagNotificationsWhatsApp      = "whatsapp_enabled"
)

// Category groups modules in the settings UI.
const (
	CategoryComercial   = "comercial"
	CategoryFinanciero  = "financiero"
	CategoryCliente     = "cliente"
	CategoryOperaciones = "operaciones"
)

// Status indicates whether the module is fully implemented.
const (
	StatusComingSoon = "coming_soon"
	StatusAvailable  = "available"
)

// FlagDefinition describes a per-module toggle in settings.
type FlagDefinition struct {
	Key         string
	Name        string
	Description string
	Default     bool
}

// Definition describes a module in the product catalog.
type Definition struct {
	Code        string
	Name        string
	Description string
	Category    string
	Status      string
	Core        bool
	Flags       []FlagDefinition
}

// ModuleSettings stores per-org flag overrides: module code -> flag key -> enabled.
type ModuleSettings map[string]map[string]bool

// catalog lists the optional modules available to organizations. The
// opencarrito ships with no optional modules; add Definition entries here as
// the invoicing product grows.
var catalog = []Definition{}

// Catalog returns all non-system-disabled modules in display order.
func Catalog() []Definition {
	out := make([]Definition, 0, len(catalog))
	for _, d := range catalog {
		if _, disabled := disabledCodes[d.Code]; !disabled {
			out = append(out, d)
		}
	}
	return out
}

// CatalogEntry returns a module definition by code.
func CatalogEntry(code string) (Definition, bool) {
	for _, d := range catalog {
		if d.Code == code {
			return d, true
		}
	}
	return Definition{}, false
}

// IsValid reports whether code is a known optional (non-core) module that has
// not been disabled at the system level.
func IsValid(code string) bool {
	if _, disabled := disabledCodes[code]; disabled {
		return false
	}
	d, ok := CatalogEntry(code)
	return ok && !d.Core
}

// IsKnownModule reports whether code exists in the catalog (core or optional).
func IsKnownModule(code string) bool {
	_, ok := CatalogEntry(code)
	return ok
}

// IsValidFlag reports whether flag belongs to the module catalog entry.
func IsValidFlag(module, flag string) bool {
	d, ok := CatalogEntry(module)
	if !ok {
		return false
	}
	for _, f := range d.Flags {
		if f.Key == flag {
			return true
		}
	}
	return false
}

// DefaultFlag returns the catalog default for a module flag.
func DefaultFlag(module, flag string) bool {
	d, ok := CatalogEntry(module)
	if !ok {
		return false
	}
	for _, f := range d.Flags {
		if f.Key == flag {
			return f.Default
		}
	}
	return false
}

// FlagEnabled resolves a flag using org overrides or catalog default.
func FlagEnabled(settings ModuleSettings, module, flag string) bool {
	if settings != nil {
		if mod, ok := settings[module]; ok {
			if v, ok := mod[flag]; ok {
				return v
			}
		}
	}
	return DefaultFlag(module, flag)
}

// IsEnabled reports whether code is present in the enabled slice.
func IsEnabled(enabled []string, code string) bool {
	for _, c := range enabled {
		if c == code {
			return true
		}
	}
	return false
}

// AllOptionalCodes returns every non-core module code (for onboarding / demo).
func AllOptionalCodes() []string {
	out := make([]string, 0, len(catalog))
	for _, d := range catalog {
		if !d.Core {
			out = append(out, d.Code)
		}
	}
	return out
}

// ModuleEnabled reports whether a module is active for the org.
// Returns false for modules disabled at the system level.
func ModuleEnabled(enabled []string, code string) bool {
	if _, disabled := disabledCodes[code]; disabled {
		return false
	}
	d, ok := CatalogEntry(code)
	if !ok {
		return false
	}
	if d.Core {
		return true
	}
	return IsEnabled(enabled, code)
}
