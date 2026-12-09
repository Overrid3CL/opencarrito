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

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "300", Name: "stores", SQL: migration300},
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
