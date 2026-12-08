// Package payment cobra pedidos. El estado de un pago solo cambia en Reconcile,
// después de consultar a la pasarela (ADR-0007).
package payment

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/go-chi/chi/v5"
)

//go:embed migrations/330_payments.sql
var migration330 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "330", Name: "payments", SQL: migration330},
	}
}

// Simulator es la página de una pasarela que solo existe fuera de producción.
type Simulator interface {
	Mount(r chi.Router)
}

// Feature agrupa el servicio, los handlers y, fuera de producción, la pasarela simulada.
type Feature struct {
	Service *Service
	Public  *PublicHandler
	Fake    Simulator
}

func New(db *sql.DB, cfg config.Config, orders *order.Service, stores *store.Service, reg *Registry) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	svc := NewService(NewPostgresRepository(db), orders, stores, reg, cfg)
	return &Feature{Service: svc, Public: NewPublicHandler(svc)}, nil
}

// MountDev monta la pasarela simulada. En producción sim es nil y no hay ruta.
func MountDev(sim Simulator, r chi.Router) {
	if sim != nil {
		sim.Mount(r)
	}
}
