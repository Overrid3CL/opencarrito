package coupon

import (
	"context"
	"database/sql"
	"time"
)

// Repository persiste cupones. Toda consulta filtra por org_id.
type Repository interface {
	begin(ctx context.Context) (*sql.Tx, error)
	insert(ctx context.Context, tx *sql.Tx, c Coupon) error
	update(ctx context.Context, tx *sql.Tx, orgID string, c Coupon) error
	setEnabled(ctx context.Context, tx *sql.Tx, orgID, id string, enabled bool, now time.Time) (Coupon, error)
	getByID(ctx context.Context, orgID, id string) (Coupon, error)
	getByIDForUpdate(ctx context.Context, tx *sql.Tx, orgID, id string) (Coupon, error)
	getByCode(ctx context.Context, orgID, code string) (Coupon, error)
	getByCodeForUpdate(ctx context.Context, tx *sql.Tx, orgID, code string) (Coupon, error)
	list(ctx context.Context, orgID string, limit int) ([]Coupon, error)
}
