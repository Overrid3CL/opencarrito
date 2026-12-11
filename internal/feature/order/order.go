// Package order crea y consulta pedidos. Los precios salen del catálogo y los
// totales los calcula el servidor.
package order

import (
	"context"
	"database/sql"
	_ "embed"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/jobs"
)

//go:embed migrations/320_orders.sql
var migration320 string

//go:embed migrations/340_order_fulfillment.sql
var migration340 string

//go:embed migrations/350_order_discount.sql
var migration350 string

//go:embed migrations/356_order_item_options.sql
var migration356 string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "320", Name: "orders", SQL: migration320},
		{Version: "340", Name: "order_fulfillment", SQL: migration340},
		{Version: "350", Name: "order_discount", SQL: migration350},
		{Version: "356", Name: "order_item_options", SQL: migration356},
	}
}

// Feature agrupa el servicio, la API pública y el panel.
type Feature struct {
	Service *Service
	Public  *PublicHandler
	Panel   *PanelHandler
}

func New(db *sql.DB, _ config.Config, stores storeReader, products catalogReader) (*Feature, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	svc := NewService(NewPostgresRepository(db), stores, products)
	svc.SetAudit(audit.NewRecorder(db))
	return &Feature{Service: svc, Public: NewPublicHandler(svc)}, nil
}

// Jobs devuelve las tareas periódicas de esta feature.
func (f *Feature) Jobs() []jobs.Job {
	return []jobs.Job{{
		Name:     "order.expire",
		Interval: time.Minute,
		RunRows: func(ctx context.Context) (int64, error) {
			return f.Service.ExpireDue(ctx, f.Service.now())
		},
	}}
}
