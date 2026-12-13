// Package store guarda la configuración de comercio de una organización: datos
// públicos, entrega, dominios permitidos y claves publicables.
package store

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/300_stores.sql
var migration300 string

//go:embed migrations/365_store_shipping_mode.sql
var migration365 string
//go:embed migrations/370_store_invoice.sql
var migration370 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "300", Name: "stores", SQL: migration300},
		{Version: "365", Name: "store_shipping_mode", SQL: migration365},
		{Version: "370", Name: "store_invoice", SQL: migration370},
	}
}

// Feature agrupa handler, servicio y repositorio para el cableado.
type Feature struct {
	Handler *Handler
	Service *Service
	Repo    *PostgresRepository
}

func New(db *sql.DB, cfg config.Config) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	repo := NewPostgresRepository(db)
	svc := NewService(repo)
	svc.SetAudit(audit.NewRecorder(db))
	return &Feature{Handler: NewHandler(svc, cfg), Service: svc, Repo: repo}, nil
}
