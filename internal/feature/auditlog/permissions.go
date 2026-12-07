package auditlog

import "github.com/Overrid3CL/opencarrito/internal/platform/permission"

// PermView gates /settings/audit: the screen and the CSV export. Owner and admin
// hold it; member does not.
const PermView = "audit.view"

// init publishes this slice's key in the central registry. Labels are
// user-facing and therefore in Spanish. Which system roles hold the key is
// decided in internal/platform/permission/legacy.go.
func init() {
	permission.Register(
		permission.Definition{Key: PermView, Label: "Ver y exportar el registro de auditoría", Group: "audit", GroupLabel: "Auditoría"},
	)
}
