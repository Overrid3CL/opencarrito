package permission

import "github.com/Overrid3CL/opencarrito/internal/platform/orgctx"

// This file maps the SYSTEM roles (owner, admin, member and the api_key
// pseudo-role) to permission sets. It reproduces, key by key, what the code
// decided before permissions existed by comparing m.Role, so migrating a route
// from a role gate to a permission gate never changes who can reach it.
//
// The keys are plain string literals on purpose: this package must not import
// the feature slices (they import it), so it cannot reference their constants.
// TestSystemRoleKeysMatchRegistry (permission_test package) links every slice
// and fails when a registered key is missing from here, so adding a key to a
// slice without deciding which system roles get it breaks the build.

// legacyAdminKeys is the full set granted to the built-in `admin` role: every
// registered key except settings.delete_org, which stays with the owner base
// role (the sync test pins this difference).
var legacyAdminKeys = []string{
	// catalog (lo ve también un member: es de solo lectura)
	"catalog.view",
	// pedidos (lo ve también un member: es de solo lectura)
	"order.view",
	// client
	"client.create", "client.edit", "client.archive", "client.restore",
	"client.view_internal_notes",
	// settings (the whole /settings area; deleting the org is owner-only)
	"settings.manage",
	// team (members and invitations)
	"team.view", "team.manage",
	// api keys
	"apikey.manage",
	// tienda (datos, dominios y claves publicables)
	"store.manage",
	// pagos (credenciales y habilitación de pasarelas)
	"payment.manage",
	// audit log
	"audit.view",
	// public links (anyone holding one sees the shared data: owner and admin only)
	"publiclink.manage",
	// assistant (cada uso gasta tokens facturados: solo owner y admin)
	"assistant.use",
}

// legacyMemberKeys is the set of the built-in `member` role. In single-tenant
// mode every user after the first joins the default organization as `member`,
// and the UI always offered "Nuevo cliente" to every role. Members may create
// clients and see the catalog (solo lectura).
var legacyMemberKeys = []string{
	"catalog.view",
	"client.create",
	"order.view",
}

// apiKeyKeys is the permission set of the api_key pseudo-role: empty. API
// requests are authorized by the key's scope (read | read_write, see
// internal/feature/apikey.RequireWrite), never by these web permissions, so a
// key can never reach a permission-gated web route.
var apiKeyKeys []string

// LegacySetForRole returns the permission set of a system role. It is the
// fallback used whenever a membership has no custom role attached (every
// membership in RBAC step 1) or its grants cannot be read from the database.
//
// Unknown roles get an empty set: no permission is granted by default.
func LegacySetForRole(baseRole string) Set {
	switch baseRole {
	case orgctx.RoleOwner:
		return AllKnown()
	case orgctx.RoleAdmin:
		return NewSet(legacyAdminKeys...)
	case orgctx.RoleMember:
		return NewSet(legacyMemberKeys...)
	case orgctx.RoleAPIKey:
		return NewSet(apiKeyKeys...)
	default:
		return NewSet()
	}
}
