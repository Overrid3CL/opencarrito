package catalog

import (
	"context"
	"database/sql"
	"time"
)

// Repository persiste productos y sincronizaciones. PostgresRepository es la
// implementación.
type Repository interface {
	begin(ctx context.Context) (*sql.Tx, error)
	loadAll(ctx context.Context, tx *sql.Tx, orgID string) (map[string]Product, error)
	upsert(ctx context.Context, tx *sql.Tx, orgID string, now time.Time, products []Product) error
	archiveExcept(ctx context.Context, tx *sql.Tx, orgID string, now time.Time, ids []string) error
	insertSync(ctx context.Context, tx *sql.Tx, orgID, apiKeyID string, now time.Time, result SyncResult) error
	list(ctx context.Context, orgID string, includeArchived bool) ([]Product, error)
	findActive(ctx context.Context, orgID string, ids []string) (map[string]Product, error)
	search(ctx context.Context, orgID, q, status string, page, pageSize int) ([]Product, int, error)
	lastSync(ctx context.Context, orgID string) (*SyncRecord, error)
}
