// Package admin is the platform operator panel: cross-tenant read-only views of
// organizations, subscriptions and users, a few support actions (unlock account,
// revoke sessions) and "enter as this user" impersonation. Access requires the
// GLOBAL platform role (users.role = 'admin'), never an organization role. See
// docs/admin-plataforma.md.
package admin

import (
	"database/sql"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

// Feature groups handler, service and repository for wiring. The feature owns no
// tables: it reads the ones of auth, organization and subscription.
type Feature struct {
	Handler *Handler
	Service *Service
	Repo    *PostgresRepository
}

type Options struct {
	Sessions *session.Store
	Audit    AuditLogger // defaults to auth_events via auth.NewPostgresAuditLogger

}

func New(db *sql.DB, cfg config.Config, opts Options) *Feature {
	repo := NewPostgresRepository(db)
	audit := opts.Audit
	if audit == nil {
		audit = auth.NewPostgresAuditLogger(db)
	}
	svc := NewService(repo, audit)
	// Subscription ops removed
	return &Feature{Handler: NewHandler(svc, opts.Sessions, cfg), Service: svc, Repo: repo}
}
