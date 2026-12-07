// Package publiclink is the feature slice of the signed public links: the
// public_links table, the service (create, list, revoke, resolve), the
// registry of per-resource Resolvers and the HTTP surface. The token primitives
// live in internal/platform/publiclink. See docs/enlaces-publicos.md.
package publiclink

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
)

//go:embed migrations/225_public_links.sql
var migration225 string

// Migrations returns the feature schema (versions 225-229 are reserved for it).
func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "225", Name: "public_links", SQL: migration225},
	}
}

// Feature groups handler, service and repository for wiring.
type Feature struct {
	Handler *Handler
	Service *Service
	Repo    *PostgresRepository
	db      *sql.DB
}

// New runs the migrations and builds the feature.
func New(db *sql.DB, cfg config.Config) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	repo := NewPostgresRepository(db)
	svc := NewService(repo, Options{
		BaseURL: cfg.Auth.AppBaseURL,
		MaxDays: cfg.PublicLinks.MaxDays,
		Audit:   audit.NewRecorder(db),
	})
	return &Feature{Handler: NewHandler(svc), Service: svc, Repo: repo, db: db}, nil
}

// Jobs returns the background jobs of the feature (register them in cmd/api).
func (f *Feature) Jobs() []jobs.Job { return CleanupJobs(f.db) }
