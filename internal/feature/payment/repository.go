package payment

import (
	"context"
	"database/sql"
	"time"
)

// Repository persiste pagos. PostgresRepository es la implementación.
type Repository interface {
	begin(ctx context.Context) (*sql.Tx, error)
	insertCreated(ctx context.Context, tx *sql.Tx, p Payment) (int, error)
	openByOrder(ctx context.Context, orderID string) (Payment, bool, error)
	getByID(ctx context.Context, orgID, id string) (Payment, error)
	// getAny no filtra por org_id: Reconcile parte solo del id del pago.
	getAny(ctx context.Context, id string) (Payment, error)
	// getForHook no filtra por org_id: el id es un UUID que solo conocen el servidor y la pasarela.
	getForHook(ctx context.Context, id, gateway string) (Payment, error)
	getForOrder(ctx context.Context, orgID, orderID, id string) (Payment, error)
	lock(ctx context.Context, tx *sql.Tx, orgID, id string) (Payment, error)
	markFailed(ctx context.Context, tx *sql.Tx, orgID, id, reason string, now time.Time) error
	markPending(ctx context.Context, tx *sql.Tx, orgID, id, providerRef, redirectURL string, now time.Time) error
	touchChecked(ctx context.Context, orgID, id string, now time.Time) error
	setLastChecked(ctx context.Context, tx *sql.Tx, orgID, id string, now time.Time) error
	apply(ctx context.Context, tx *sql.Tx, orgID, id, from, to, reason string, paidAt *time.Time, now time.Time) error
	insertEvent(ctx context.Context, tx *sql.Tx, e Event) error
	// listDue no filtra por org_id: es mantenimiento de todo el sistema y no devuelve datos de una tienda.
	listDue(ctx context.Context, checkedBefore, createdBefore time.Time) ([]string, error)
	lastStatus(ctx context.Context, orgID, orderID string) (string, bool, error)
	// listByOrder devuelve los intentos de un pedido, del más reciente al más antiguo.
	listByOrder(ctx context.Context, orgID, orderID string) ([]Payment, error)
	// listEvents devuelve la bitácora en orden cronológico, sin el detalle.
	listEvents(ctx context.Context, orgID, paymentID string) ([]Event, error)
}
