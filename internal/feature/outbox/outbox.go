// Package outbox es el outbox de mensajes salientes (patrón transactional
// outbox): las features encolan un mensaje dentro de su propia transacción y un
// worker del scheduler lo entrega con reintentos, backoff y recuperación de
// caídas. Garantía: at-least-once. Ver docs/outbox.md.
package outbox

import (
	"database/sql"
	_ "embed"
	"fmt"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/go-chi/chi/v5"
)

//go:embed migrations/230_outbound_messages.sql
var migration230 string

// Migrations devuelve las migraciones del outbox (versiones 230-234 reservadas).
func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "230", Name: "outbound_messages", SQL: migration230},
	}
}

// Feature agrupa las piezas para el cableado (cmd/api).
type Feature struct {
	Service *Service
	Repo    *Repository
	Worker  *Worker
	Senders *Registry
	Handler *AdminHandler
	cfg     config.OutboxConfig
}

// Options son colaboradores de New.
type Options struct {
	// Mailer es el que usa el canal "email" (el mismo mail.New(cfg) del resto de
	// la app).
	Mailer mail.Mailer
	// Audit registra el reintento manual (audit_log).
	Audit AuditRecorder
	// Senders añade o reemplaza canales (whatsapp, sms, webhook...).
	Senders map[string]Sender
}

// New aplica las migraciones y arma el outbox con los canales "email" y "log".
func New(db *sql.DB, cfg config.Config, opts Options) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	return Build(db, cfg, opts)
}

// Build es New sin migraciones (los tests aplican el catálogo aparte).
func Build(db *sql.DB, cfg config.Config, opts Options) (*Feature, error) {
	reg := NewRegistry()
	if err := reg.Register(ChannelEmail, NewEmailSender(opts.Mailer)); err != nil {
		return nil, err
	}
	if err := reg.Register(ChannelLog, NewLogSender()); err != nil {
		return nil, err
	}
	for ch, s := range opts.Senders {
		if err := reg.Register(ch, s); err != nil {
			return nil, fmt.Errorf("outbox: register channel: %w", err)
		}
	}
	repo := NewRepository(db)
	svc := NewService(db, repo, opts.Audit)
	return &Feature{
		Service: svc, Repo: repo, Senders: reg,
		Worker:  NewWorker(repo, reg, OptionsFromConfig(cfg.Outbox)),
		Handler: NewAdminHandler(svc, cfg),
		cfg:     cfg.Outbox,
	}, nil
}

// Jobs devuelve los jobs del scheduler (envío y limpieza). Se registran en
// cmd/api solo con JOBS_ENABLED=true, igual que el resto.
func (f *Feature) Jobs() []jobs.Job {
	return Jobs(f.Worker, f.cfg.PollInterval, f.cfg.RetentionDays)
}

// MountAdmin monta las rutas del operador dentro del grupo /admin (rol de
// plataforma, sin impersonación). Se pasa a admin.RegisterRoutes.
func (f *Feature) MountAdmin(r chi.Router) {
	r.Get("/outbox", f.Handler.Index)
	r.Post("/outbox/{id}/retry", f.Handler.Retry)
}
