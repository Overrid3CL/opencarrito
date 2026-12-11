// Package coupon guarda los códigos de descuento de una organización y los
// administra desde el panel. El descuento lo calcula order/pricing; el conteo
// de usos vive en order, dueño de la tabla de pedidos.
package coupon

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/360_coupons.sql
var migration360 string

// Migrations devuelve las migraciones de la feature (versión 360).
func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "360", Name: "coupons", SQL: migration360},
	}
}

// Feature agrupa servicio y panel para el cableado.
type Feature struct {
	Service *Service
	Panel   *PanelHandler
}

// New aplica la migración y arma la feature. Los usos los aporta SetUsage.
func New(db *sql.DB, cfg config.Config) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	svc := NewService(NewPostgresRepository(db))
	svc.SetAudit(audit.NewRecorder(db))
	return &Feature{Service: svc, Panel: NewPanelHandler(svc, cfg)}, nil
}
