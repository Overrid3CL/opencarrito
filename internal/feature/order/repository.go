package order

import (
	"context"
	"database/sql"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/coupon"
	"github.com/Overrid3CL/opencarrito/internal/feature/order/pricing"
)

// Repository persiste pedidos. PostgresRepository es la implementación.
type Repository interface {
	begin(ctx context.Context) (*sql.Tx, error)
	nextNumber(ctx context.Context, tx *sql.Tx, orgID string, livemode bool) (int64, error)
	insert(ctx context.Context, tx *sql.Tx, o Order, tokenHash string) error
	insertItems(ctx context.Context, tx *sql.Tx, orgID, orderID string, items []pricing.PricedLine) error
	getByHash(ctx context.Context, orgID string, livemode bool, hash string) (Order, error)
	// getByHashAny no filtra por org_id: el hash es de un secreto de 256 bits, único en toda la tabla.
	// Solo la usa la vuelta de la pasarela, donde el navegador llega sin clave publicable.
	getByHashAny(ctx context.Context, hash string) (Order, error)
	getByID(ctx context.Context, orgID, id string) (Order, error)
	getForUpdate(ctx context.Context, tx *sql.Tx, orgID, id string) (Order, error)
	markPaid(ctx context.Context, tx *sql.Tx, orgID, id string, paidAt time.Time) error
	flagForReview(ctx context.Context, tx *sql.Tx, orgID, id, reason string, now time.Time) error
	// expireDue no filtra por org_id: es mantenimiento de todo el sistema y no devuelve datos de ninguna tienda.
	expireDue(ctx context.Context, now time.Time) (int64, error)
	// list filtra por org_id y livemode. Devuelve la página y el total.
	list(ctx context.Context, orgID string, f ListFilter) ([]ListRow, int, error)
	cancel(ctx context.Context, tx *sql.Tx, orgID, id, reason string, cancelledAt time.Time) error
	fulfill(ctx context.Context, tx *sql.Tx, orgID, id string, fulfilledAt time.Time, carrier, number, url string) error
	updateTracking(ctx context.Context, tx *sql.Tx, orgID, id, carrier, number, url string, now time.Time) error
	// countCouponUses cuenta los pedidos del cupón en ese modo que están pagados o
	// pendientes y sin vencer. Con tx nil lee de la base; con tx, dentro de ella.
	countCouponUses(ctx context.Context, tx *sql.Tx, orgID, couponID string, livemode bool, now time.Time) (int, error)
	// couponUsage cuenta lo mismo para varios cupones, separado por modo.
	couponUsage(ctx context.Context, orgID string, ids []string, now time.Time) (map[string]coupon.Usage, error)
}
