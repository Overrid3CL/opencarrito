// Package payment cobra pedidos. El estado de un pago solo cambia en Reconcile,
// después de consultar a la pasarela (ADR-0007).
package payment

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/secretbox"
	"github.com/go-chi/chi/v5"
)

//go:embed migrations/330_payments.sql
var migration330 string

//go:embed migrations/335_gateway_configs.sql
var migration335 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "330", Name: "payments", SQL: migration330},
		{Version: "335", Name: "gateway_configs", SQL: migration335},
	}
}

// Simulator es la página de una pasarela que solo existe fuera de producción.
type Simulator interface {
	Mount(r chi.Router)
}

// Feature agrupa el servicio, los handlers y, fuera de producción, la pasarela simulada.
type Feature struct {
	Service     *Service
	Public      *PublicHandler
	Credentials *CredentialStore
	Settings    *SettingsHandler
	Fake        Simulator
}

func New(db *sql.DB, cfg config.Config, orders *order.Service, stores *store.Service, reg *Registry) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	box, err := secretbox.New(cfg.SecretsKey)
	if err != nil {
		return nil, err
	}
	creds := NewCredentialStore(db, box)
	creds.SetRegistry(reg)
	creds.SetAudit(audit.NewRecorder(db))
	svc := NewService(NewPostgresRepository(db), orders, stores, reg, cfg)
	return &Feature{
		Service:     svc,
		Public:      NewPublicHandler(svc),
		Credentials: creds,
		Settings:    NewSettingsHandler(creds, reg, cfg),
	}, nil
}

// MountDev monta la pasarela simulada. En producción sim es nil y no hay ruta.
func MountDev(sim Simulator, r chi.Router) {
	if sim != nil {
		sim.Mount(r)
	}
}
