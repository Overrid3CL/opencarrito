package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

type PostgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) begin(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *PostgresRepository) insertCreated(ctx context.Context, tx *sql.Tx, p Payment) (int, error) {
	var attempt int
	err := tx.QueryRowContext(ctx, `
		INSERT INTO payments (
			id, org_id, order_id, livemode, attempt, gateway, status, amount, currency,
			provider_ref, redirect_url, return_url, failure_reason,
			created_at, updated_at, expires_at
		) VALUES (
			$1, $2, $3, $4,
			(SELECT COALESCE(MAX(attempt), 0) + 1 FROM payments WHERE order_id = $3),
			$5, 'created', $6, 'CLP',
			NULL, '', $7, '',
			$8, $8, $9
		) RETURNING attempt`,
		p.ID, p.OrgID, p.OrderID, p.Livemode, p.Gateway, int64(p.Amount), p.ReturnURL, p.CreatedAt, p.ExpiresAt,
	).Scan(&attempt)
	return attempt, err
}

func (r *PostgresRepository) openByOrder(ctx context.Context, orderID string) (Payment, bool, error) {
	row := r.db.QueryRowContext(ctx, selectPayment+`
		WHERE order_id = $1 AND status IN ('created', 'pending')`, orderID)
	p, err := scanPayment(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, false, nil
	}
	if err != nil {
		return Payment{}, false, err
	}
	return p, true, nil
}

func (r *PostgresRepository) getByID(ctx context.Context, orgID, id string) (Payment, error) {
	return r.one(ctx, r.db, selectPayment+` WHERE id = $1 AND org_id = $2`, id, orgID)
}

func (r *PostgresRepository) getAny(ctx context.Context, id string) (Payment, error) {
	return r.one(ctx, r.db, selectPayment+` WHERE id = $1`, id)
}

func (r *PostgresRepository) getForHook(ctx context.Context, id, gateway string) (Payment, error) {
	return r.one(ctx, r.db, selectPayment+` WHERE id = $1 AND gateway = $2`, id, gateway)
}

func (r *PostgresRepository) getForOrder(ctx context.Context, orgID, orderID, id string) (Payment, error) {
	return r.one(ctx, r.db, selectPayment+` WHERE id = $1 AND org_id = $2 AND order_id = $3`, id, orgID, orderID)
}

func (r *PostgresRepository) lock(ctx context.Context, tx *sql.Tx, orgID, id string) (Payment, error) {
	row := tx.QueryRowContext(ctx, selectPayment+` WHERE id = $1 AND org_id = $2 FOR UPDATE`, id, orgID)
	p, err := scanPayment(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, ErrNotFound
	}
	return p, err
}

func (r *PostgresRepository) markFailed(ctx context.Context, tx *sql.Tx, orgID, id, reason string, now time.Time) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE payments
		SET status = 'failed', failure_reason = $3, updated_at = $4
		WHERE id = $1 AND org_id = $2 AND status = 'created'`,
		id, orgID, reason, now.UTC())
	return oneRow(res, err)
}

func (r *PostgresRepository) markPending(ctx context.Context, tx *sql.Tx, orgID, id, providerRef, redirectURL string, now time.Time) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE payments
		SET status = 'pending', provider_ref = $3, redirect_url = $4, updated_at = $5
		WHERE id = $1 AND org_id = $2 AND status = 'created'`,
		id, orgID, providerRef, redirectURL, now.UTC())
	return oneRow(res, err)
}

func (r *PostgresRepository) touchChecked(ctx context.Context, orgID, id string, now time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE payments SET last_checked_at = $3 WHERE id = $1 AND org_id = $2`,
		id, orgID, now.UTC())
	return err
}

func (r *PostgresRepository) setLastChecked(ctx context.Context, tx *sql.Tx, orgID, id string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE payments SET last_checked_at = $3 WHERE id = $1 AND org_id = $2`,
		id, orgID, now.UTC())
	return err
}

func (r *PostgresRepository) apply(ctx context.Context, tx *sql.Tx, orgID, id, from, to, reason string, paidAt *time.Time, now time.Time) error {
	var paid any
	if paidAt != nil {
		paid = paidAt.UTC()
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE payments
		SET status = $4, failure_reason = $5, paid_at = $6, last_checked_at = $7, updated_at = $7
		WHERE id = $1 AND org_id = $2 AND status = $3`,
		id, orgID, from, to, reason, paid, now.UTC())
	return oneRow(res, err)
}

func (r *PostgresRepository) insertEvent(ctx context.Context, tx *sql.Tx, e Event) error {
	raw, err := json.Marshal(e.Detail)
	if err != nil {
		return err
	}
	if e.Detail == nil {
		raw = []byte(`{}`)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO payment_events (
			id, org_id, payment_id, source, kind, from_status, to_status, provider_status, detail, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		e.ID, e.OrgID, e.PaymentID, e.Source, e.Kind, e.FromStatus, e.ToStatus, e.ProviderStatus, raw, e.CreatedAt.UTC())
	return err
}

func (r *PostgresRepository) listDue(ctx context.Context, checkedBefore, createdBefore time.Time) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id FROM payments
		WHERE status IN ('created', 'pending')
		  AND (last_checked_at IS NULL OR last_checked_at <= $1)
		  AND created_at <= $2
		ORDER BY last_checked_at NULLS FIRST
		LIMIT $3`, checkedBefore.UTC(), createdBefore.UTC(), JobBatch)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *PostgresRepository) listByOrder(ctx context.Context, orgID, orderID string) ([]Payment, error) {
	rows, err := r.db.QueryContext(ctx, selectPayment+`
		WHERE org_id = $1 AND order_id = $2
		ORDER BY attempt DESC`, orgID, orderID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]Payment, 0)
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresRepository) listEvents(ctx context.Context, orgID, paymentID string) ([]Event, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, org_id, payment_id, source, kind, from_status, to_status, provider_status, created_at
		FROM payment_events
		WHERE org_id = $1 AND payment_id = $2
		ORDER BY created_at ASC, id ASC`, orgID, paymentID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]Event, 0)
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.OrgID, &e.PaymentID, &e.Source, &e.Kind, &e.FromStatus, &e.ToStatus, &e.ProviderStatus, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.CreatedAt = e.CreatedAt.UTC()
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *PostgresRepository) lastStatus(ctx context.Context, orgID, orderID string) (string, bool, error) {
	var status string
	err := r.db.QueryRowContext(ctx, `
		SELECT status FROM payments
		WHERE org_id = $1 AND order_id = $2
		ORDER BY attempt DESC
		LIMIT 1`, orgID, orderID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return status, true, nil
}

func (r *PostgresRepository) one(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, query string, args ...any) (Payment, error) {
	p, err := scanPayment(q.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return Payment{}, ErrNotFound
	}
	return p, err
}

const selectPayment = `
	SELECT id, org_id, order_id, livemode, attempt, gateway, status, amount, currency,
		provider_ref, redirect_url, return_url, failure_reason,
		created_at, updated_at, expires_at, last_checked_at, paid_at
	FROM payments`

type scanner interface{ Scan(dest ...any) error }

func scanPayment(row scanner) (Payment, error) {
	var p Payment
	var minor int64
	var provider sql.NullString
	var last, paid sql.NullTime
	err := row.Scan(
		&p.ID, &p.OrgID, &p.OrderID, &p.Livemode, &p.Attempt, &p.Gateway, &p.Status,
		&minor, &p.Currency, &provider, &p.RedirectURL, &p.ReturnURL, &p.FailureReason,
		&p.CreatedAt, &p.UpdatedAt, &p.ExpiresAt, &last, &paid,
	)
	if err != nil {
		return Payment{}, err
	}
	p.Amount = amount.Minor(minor)
	if provider.Valid {
		p.ProviderRef = provider.String
	}
	if last.Valid {
		t := last.Time
		p.LastCheckedAt = &t
	}
	if paid.Valid {
		t := paid.Time
		p.PaidAt = &t
	}
	return p, nil
}

func oneRow(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "23505")
}
