// Package webhook entrega eventos firmados al sistema del comerciante
// (ADR-0012). El canal outbox "webhook" usa Sender; el panel vive en
// Configuración → Webhooks.
package webhook

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
)

//go:embed migrations/345_webhook_endpoints.sql
var migration345 string

// Migrations returns the webhook feature migrations (version 345).
func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "345", Name: "webhook_endpoints", SQL: migration345},
	}
}

// Feature agrupa almacén, envío y panel.
type Feature struct {
	Store    *Store
	Sender   *Sender
	Settings *SettingsHandler
	Deliver  *Deliverer
	cfg      config.Config
}

// Options son colaboradores opcionales de New.
type Options struct {
	Outbox *outbox.Service
	Audit  *audit.Recorder
}

// New aplica la migración y arma la feature.
func New(db *sql.DB, cfg config.Config, opts Options) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	return Build(db, cfg, opts)
}

// Build es New sin migraciones (los tests aplican el catálogo aparte).
func Build(db *sql.DB, cfg config.Config, opts Options) (*Feature, error) {
	box, err := secretbox.New(cfg.SecretsKey)
	if err != nil {
		return nil, err
	}
	store := NewStore(db, box)
	allowPrivate := !cfg.IsProduction() || cfg.WebhookAllowPrivateHosts
	deliver := NewDeliverer(DelivererOptions{AllowPrivate: allowPrivate})
	sender := NewSender(store, deliver)
	settings := NewSettingsHandler(store, deliver, opts.Outbox, cfg, opts.Audit)
	return &Feature{
		Store: store, Sender: sender, Settings: settings, Deliver: deliver, cfg: cfg,
	}, nil
}

// SetOutbox conecta el servicio del outbox al panel (listado y reenvío).
func (f *Feature) SetOutbox(ob *outbox.Service) {
	if f != nil && f.Settings != nil {
		f.Settings.outbox = ob
	}
}

// SetAudit conecta el registrador de auditoría al panel.
func (f *Feature) SetAudit(rec *audit.Recorder) {
	if f != nil && f.Settings != nil {
		f.Settings.audit = rec
	}
}
