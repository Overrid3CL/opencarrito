// Package apikey implements per-organization API keys for the public API
// (/api/v1): issuing and revoking them from Configuración → API keys, and the
// authentication middleware that turns a bearer key into an organization-scoped
// request context. See docs/api.md.
package apikey

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/190_api_keys.sql
var migration190 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "190", Name: "api_keys", SQL: migration190},
	}
}

// Feature groups handler, service and repository for wiring.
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
