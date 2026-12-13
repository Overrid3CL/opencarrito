package migrateall

import (
	"database/sql"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/assistant"
	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/catalog"
	"github.com/Overrid3CL/opencarrito/internal/feature/client"
	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/feature/order"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/feature/outbox"
	"github.com/Overrid3CL/opencarrito/internal/feature/payment"
	"github.com/Overrid3CL/opencarrito/internal/feature/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/feature/shipping"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/feature/webhook"
	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/ratelimit"
)

// Catalog returns every feature migration applied by cmd/migrate, seed, and onboard-tenant.
func Catalog(db *sql.DB) []database.Migration {
	migrations := append(auth.Migrations(), organization.Migrations(db)...)
	migrations = append(migrations, audit.Migrations()...)
	migrations = append(migrations, client.Migrations()...)
	// tax_rates (080) altera client_locations; aplicar después de client.Migrations().
	migrations = append(migrations, organization.PostClientMigrations(db)...)
	migrations = append(migrations, apikey.Migrations()...)
	migrations = append(migrations, publiclink.Migrations()...)
	migrations = append(migrations, ratelimit.Migrations()...)
	migrations = append(migrations, assistant.Migrations()...)
	migrations = append(migrations, outbox.Migrations()...)
	migrations = append(migrations, store.Migrations()...)
	migrations = append(migrations, catalog.Migrations()...)
	migrations = append(migrations, shipping.Migrations()...)
	// coupon antes que order: la migración 361 de pedidos referencia coupons.
	migrations = append(migrations, coupon.Migrations()...)
	migrations = append(migrations, order.Migrations()...)
	migrations = append(migrations, payment.Migrations()...)
	migrations = append(migrations, webhook.Migrations()...)
	return migrations
}
