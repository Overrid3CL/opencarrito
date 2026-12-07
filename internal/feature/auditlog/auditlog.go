// Package auditlog muestra el registro de auditoría de la organización activa en
// Configuración -> Auditoría (/settings/audit) y permite exportarlo a CSV. Los
// eventos los escribe internal/platform/audit desde los servicios de cada feature.
package auditlog

import (
	"database/sql"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
)

// Feature agrupa el handler del registro de auditoría.
type Feature struct {
	Handler  *Handler
	Recorder *audit.Recorder
}

// New arma el feature. Sus tablas las crea audit.Migrations (migrateall.Catalog).
func New(db *sql.DB, cfg config.Config) *Feature {
	rec := audit.NewRecorder(db)
	return &Feature{Handler: NewHandler(rec, cfg), Recorder: rec}
}
