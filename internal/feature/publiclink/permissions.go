package publiclink

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// PermManage gates creating, listing and revoking public links. Owner and admin
// hold it (internal/platform/permission/legacy.go); members and API keys do not.
// Opening a link needs no permission: the token is the credential.
const PermManage = "publiclink.manage"

// init publishes this slice's key in the central registry. Labels are
// user-facing and therefore in Spanish.
func init() {
	permission.Register(
		permission.Definition{Key: PermManage, Label: "Administrar enlaces públicos", Group: "publiclink", GroupLabel: "Enlaces públicos"},
	)
}
