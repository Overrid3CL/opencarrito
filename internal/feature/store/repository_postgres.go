package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
)

const maxDomains = 20

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

var _ Repository = (*PostgresRepository)(nil)

func (r *PostgresRepository) Get(ctx context.Context, orgID string) (Store, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT org_id, public_name, notification_email, currency, delivery_enabled,
		       shipping_flat_cost, pickup_enabled, pickup_instructions, invoice_enabled, created_at, updated_at,
		       shipping_mode
		FROM stores
		WHERE org_id = $1`, orgID)
	return scanStore(row)
}

func (r *PostgresRepository) Ensure(ctx context.Context, orgID string, now time.Time, testKey, liveKey PublishableKey) (Store, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Store{}, err
	}
	defer func() { _ = tx.Rollback() }()

	now = now.UTC()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO stores (
			org_id, public_name, notification_email, currency,
			delivery_enabled, shipping_flat_cost, pickup_enabled, pickup_instructions,
			created_at, updated_at
		)
		SELECT id, name, '', 'CLP', TRUE, 0, FALSE, '', $2, $2
		FROM organizations
		WHERE id = $1
		ON CONFLICT (org_id) DO NOTHING`, orgID, now); err != nil {
		return Store{}, err
	}

	st, err := scanStore(tx.QueryRowContext(ctx, `
		SELECT org_id, public_name, notification_email, currency, delivery_enabled,
		       shipping_flat_cost, pickup_enabled, pickup_instructions, invoice_enabled, created_at, updated_at,
		       shipping_mode
		FROM stores
		WHERE org_id = $1`, orgID))
	if errors.Is(err, ErrNotFound) {
		return Store{}, ErrNotFound
	}
	if err != nil {
		return Store{}, err
	}

	for _, k := range []PublishableKey{testKey, liveKey} {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO store_publishable_keys (id, org_id, livemode, key, created_at)
			SELECT $1, $2, $3, $4, $5
			WHERE NOT EXISTS (
				SELECT 1 FROM store_publishable_keys
				WHERE org_id = $2 AND livemode = $3 AND revoked_at IS NULL
			)`, k.ID, orgID, k.Livemode, k.Key, k.CreatedAt.UTC()); err != nil {
			return Store{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Store{}, err
	}
	return st, nil
}

func (r *PostgresRepository) Update(ctx context.Context, s Store) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE stores
		SET public_name = $2,
		    notification_email = $3,
		    delivery_enabled = $4,
		    shipping_flat_cost = $5,
		    pickup_enabled = $6,
		    pickup_instructions = $7,
		    invoice_enabled = $8,
		    updated_at = $9
		WHERE org_id = $1`,
		s.OrgID, s.PublicName, s.NotificationEmail, s.DeliveryEnabled, int64(s.ShippingFlatCost),
		s.PickupEnabled, s.PickupInstructions, s.InvoiceEnabled, s.UpdatedAt.UTC())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// LockShippingMode lee el modo de despacho con SELECT … FOR UPDATE dentro de tx.
// Sirve de cerrojo para que cambiar el modo y borrar zonas se atiendan de a uno.
func (r *PostgresRepository) LockShippingMode(ctx context.Context, tx *sql.Tx, orgID string) (string, error) {
	var mode string
	err := tx.QueryRowContext(ctx, `SELECT shipping_mode FROM stores WHERE org_id = $1 FOR UPDATE`, orgID).Scan(&mode)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return mode, err
}

// SetShippingMode cambia el modo de despacho dentro de tx.
func (r *PostgresRepository) SetShippingMode(ctx context.Context, tx *sql.Tx, orgID, mode string, now time.Time) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE stores SET shipping_mode = $2, updated_at = $3 WHERE org_id = $1`, orgID, mode, now.UTC())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) ListDomains(ctx context.Context, orgID string) ([]Domain, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, org_id, host, created_at
		FROM store_domains
		WHERE org_id = $1
		ORDER BY host, id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Domain{}
	for rows.Next() {
		var d Domain
		if err := rows.Scan(&d.ID, &d.OrgID, &d.Host, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) AddDomain(ctx context.Context, d Domain) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var one int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM stores WHERE org_id = $1 FOR UPDATE`, d.OrgID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM store_domains WHERE org_id = $1`, d.OrgID).Scan(&n); err != nil {
		return err
	}
	if n >= maxDomains {
		return ErrTooManyDomains
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO store_domains (id, org_id, host, created_at)
		VALUES ($1, $2, $3, $4)`, d.ID, d.OrgID, d.Host, d.CreatedAt.UTC()); err != nil {
		if isUniqueViolation(err) {
			return ErrDomainExists
		}
		return err
	}
	return tx.Commit()
}

func (r *PostgresRepository) RemoveDomain(ctx context.Context, orgID, id string) (string, error) {
	var host string
	err := r.db.QueryRowContext(ctx, `
		DELETE FROM store_domains
		WHERE org_id = $1 AND id = $2
		RETURNING host`, orgID, id).Scan(&host)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return host, err
}

func (r *PostgresRepository) ActiveKeys(ctx context.Context, orgID string) (string, string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT livemode, key
		FROM store_publishable_keys
		WHERE org_id = $1 AND revoked_at IS NULL`, orgID)
	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	var testKey, liveKey string
	for rows.Next() {
		var live bool
		var key string
		if err := rows.Scan(&live, &key); err != nil {
			return "", "", err
		}
		if live {
			liveKey = key
		} else {
			testKey = key
		}
	}
	return testKey, liveKey, rows.Err()
}

func (r *PostgresRepository) RotateKey(ctx context.Context, next PublishableKey) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := next.CreatedAt.UTC()
	if _, err := tx.ExecContext(ctx, `
		UPDATE store_publishable_keys
		SET revoked_at = $3
		WHERE org_id = $1 AND livemode = $2 AND revoked_at IS NULL`,
		next.OrgID, next.Livemode, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO store_publishable_keys (id, org_id, livemode, key, created_at)
		VALUES ($1, $2, $3, $4, $5)`,
		next.ID, next.OrgID, next.Livemode, next.Key, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PostgresRepository) FindActiveKey(ctx context.Context, key string) (KeyInfo, error) {
	var info KeyInfo
	err := r.db.QueryRowContext(ctx, `
		SELECT org_id, livemode
		FROM store_publishable_keys
		WHERE key = $1 AND revoked_at IS NULL`, key).Scan(&info.OrgID, &info.Livemode)
	if errors.Is(err, sql.ErrNoRows) {
		return KeyInfo{}, ErrNotFound
	}
	return info, err
}

func (r *PostgresRepository) HasDomain(ctx context.Context, orgID, host string) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM store_domains WHERE org_id = $1 AND host = $2
		)`, orgID, host).Scan(&ok)
	return ok, err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanStore(row scanner) (Store, error) {
	var s Store
	var cost int64
	err := row.Scan(&s.OrgID, &s.PublicName, &s.NotificationEmail, &s.Currency,
		&s.DeliveryEnabled, &cost, &s.PickupEnabled, &s.PickupInstructions, &s.InvoiceEnabled,
		&s.CreatedAt, &s.UpdatedAt, &s.ShippingMode)
	if errors.Is(err, sql.ErrNoRows) {
		return Store{}, ErrNotFound
	}
	if err != nil {
		return Store{}, err
	}
	s.ShippingFlatCost = amount.Minor(cost)
	return s, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "23505")
}
