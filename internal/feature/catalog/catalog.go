// Package catalog guarda el catálogo de productos de una organización: la fuente
// de nombres y precios que el servidor usa para crear pedidos.
package catalog

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/310_catalog.sql
var migration310 string

//go:embed migrations/355_catalog_options.sql
var migration355 string

//go:embed migrations/367_catalog_weight.sql
var migration367 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "310", Name: "catalog", SQL: migration310},
		{Version: "355", Name: "catalog_options", SQL: migration355},
		{Version: "367", Name: "catalog_weight", SQL: migration367},
	}
}

// Feature agrupa handler, servicio y repositorio para el cableado.
type Feature struct {
	Handler *Handler
	Service *Service
	Repo    *PostgresRepository
}

func New(db *sql.DB, _ config.Config) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	repo := NewPostgresRepository(db)
	svc := NewService(repo)
	return &Feature{Handler: NewHandler(svc), Service: svc, Repo: repo}, nil
}
