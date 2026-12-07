package apikey

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// PermManage gates Configuración → API keys (list, create, revoke). Owner and
// admin hold it. The api_key pseudo-role never does: API keys are authorized by
// their scope (read | read_write, see RequireWrite), and a key can never manage
// keys.
const PermManage = "apikey.manage"

// init publishes this slice's key in the central registry. Labels are
// user-facing and therefore in Spanish. Which system roles hold the key is
// decided in internal/platform/permission/legacy.go.
func init() {
	permission.Register(
		permission.Definition{Key: PermManage, Label: "Administrar API keys", Group: "apikey", GroupLabel: "API pública"},
	)
}
