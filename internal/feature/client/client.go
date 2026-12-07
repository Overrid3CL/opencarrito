package client

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/057_client_lead_sources.sql
var migration057 string

//go:embed migrations/058_clients.sql
var migration058 string

//go:embed migrations/059_client_locations.sql
var migration059 string

//go:embed migrations/060_client_contacts.sql
var migration060 string

//go:embed migrations/062_entity_state_events_client.sql
var migration062 string

//go:embed migrations/074_primary_contact_billing.sql
var migration074 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "057", Name: "client_lead_sources", SQL: migration057},
		{Version: "058", Name: "clients", SQL: migration058},
		{Version: "059", Name: "client_locations", SQL: migration059},
		{Version: "060", Name: "client_contacts", SQL: migration060},
		{Version: "062", Name: "entity_state_events_client", SQL: migration062},
		{Version: "074", Name: "primary_contact_billing", SQL: migration074},
		// Date columns were TEXT (RFC3339) in older databases; convert to TIMESTAMPTZ.
		{Version: "163", Name: "client_timestamptz", Apply: func(q database.ExecQuerier) error {
			return database.ConvertTextColumns(q, database.ConvertToTimestamptz, map[string][]string{
				"client_lead_sources": {"created_at"},
				"clients":             {"created_at", "updated_at"},
				"client_locations":    {"created_at", "updated_at"},
				"client_contacts":     {"created_at", "updated_at"},
			})
		}},
	}
}

// Feature groups handler, service, and repository for wiring.
type Feature struct {
	Handler *Handler
	Service *Service
	Repo    *PostgresRepository
}

type NewOptions struct {
	StrictEmail bool
}

func New(db *sql.DB, cfg config.Config, opts NewOptions) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	repo := NewPostgresRepository(db)
	svc := NewService(repo, ServiceOptions{
		Audit:       audit.NewLogger(db),
		AuditLog:    audit.NewRecorder(db),
		StrictEmail: opts.StrictEmail,
	})
	h := NewHandler(svc, repo, cfg)
	return &Feature{
		Handler: h,
		Service: svc,
		Repo:    repo,
	}, nil
}
