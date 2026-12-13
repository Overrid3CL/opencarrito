// Package shipping guarda las zonas de despacho de una organización (regiones
// completas y comunas, cada zona con su tabla de tarifas por peso) y las
// administra desde Configuración → Despacho. El cobro lo decide
// order/pricing; aquí solo se resuelve el destino a su zona.
package shipping

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/366_shipping_zones.sql
var migration366 string

// Migrations devuelve las migraciones de la feature (versión 366). El modo de
// despacho de la tienda (365) vive en la feature store.
func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "366", Name: "shipping_zones", SQL: migration366},
	}
}

// Feature agrupa servicio y panel para el cableado.
type Feature struct {
	Service *Service
	Panel   *PanelHandler
}

// New aplica la migración y arma la feature sobre el servicio de la tienda.
func New(db *sql.DB, cfg config.Config, stores *store.Service) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	svc := NewService(NewPostgresRepository(db), stores)
	svc.SetAudit(audit.NewRecorder(db))
	return &Feature{Service: svc, Panel: NewPanelHandler(svc, stores, cfg)}, nil
}
