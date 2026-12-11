package coupon

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type PostgresRepository struct{ db *sql.DB }

func NewPostgresRepository(db *sql.DB) *PostgresRepository { return &PostgresRepository{db: db} }

const selectCoupon = `
	SELECT id, org_id, code, kind, value, min_subtotal, max_uses, starts_at, ends_at,
		enabled, created_at, updated_at
	FROM coupons`

type rowScanner interface{ Scan(dest ...any) error }

func scanCoupon(row rowScanner) (Coupon, error) {
	var (
		c      Coupon
		maxUse sql.NullInt32
		starts sql.NullTime
		ends   sql.NullTime
	)
	err := row.Scan(&c.ID, &c.OrgID, &c.Code, &c.Kind, &c.Value, &c.MinSubtotal, &maxUse,
		&starts, &ends, &c.Enabled, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Coupon{}, ErrNotFound
	}
	if err != nil {
		return Coupon{}, err
	}
	if maxUse.Valid {
		n := int(maxUse.Int32)
		c.MaxUses = &n
	}
	if starts.Valid {
		t := starts.Time.UTC()
		c.StartsAt = &t
	}
	if ends.Valid {
		t := ends.Time.UTC()
		c.EndsAt = &t
	}
	c.CreatedAt = c.CreatedAt.UTC()
	c.UpdatedAt = c.UpdatedAt.UTC()
	return c, nil
}

func (r *PostgresRepository) begin(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func nullTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC()
}

func nullInt(n *int) any {
	if n == nil {
		return nil
	}
	return *n
}

func (r *PostgresRepository) insert(ctx context.Context, tx *sql.Tx, c Coupon) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO coupons (id, org_id, code, kind, value, min_subtotal, max_uses,
			starts_at, ends_at, enabled, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		c.ID, c.OrgID, c.Code, c.Kind, c.Value, c.MinSubtotal, nullInt(c.MaxUses),
		nullTime(c.StartsAt), nullTime(c.EndsAt), c.Enabled, c.CreatedAt.UTC(), c.UpdatedAt.UTC())
	if err != nil && strings.Contains(err.Error(), "23505") {
		return ErrDuplicateCode
	}
	return err
}

func (r *PostgresRepository) update(ctx context.Context, tx *sql.Tx, orgID string, c Coupon) error {
	res, err := tx.ExecContext(ctx, `
		UPDATE coupons SET kind = $3, value = $4, min_subtotal = $5, max_uses = $6,
			starts_at = $7, ends_at = $8, updated_at = $9
		WHERE id = $1 AND org_id = $2`,
		c.ID, orgID, c.Kind, c.Value, c.MinSubtotal, nullInt(c.MaxUses),
		nullTime(c.StartsAt), nullTime(c.EndsAt), c.UpdatedAt.UTC())
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) setEnabled(ctx context.Context, tx *sql.Tx, orgID, id string, enabled bool, now time.Time) (Coupon, error) {
	row := tx.QueryRowContext(ctx, `
		UPDATE coupons SET enabled = $3, updated_at = $4
		WHERE id = $1 AND org_id = $2
		RETURNING id, org_id, code, kind, value, min_subtotal, max_uses, starts_at, ends_at,
			enabled, created_at, updated_at`, id, orgID, enabled, now.UTC())
	return scanCoupon(row)
}

func (r *PostgresRepository) getByID(ctx context.Context, orgID, id string) (Coupon, error) {
	return scanCoupon(r.db.QueryRowContext(ctx, selectCoupon+` WHERE id = $1 AND org_id = $2`, id, orgID))
}

func (r *PostgresRepository) getByIDForUpdate(ctx context.Context, tx *sql.Tx, orgID, id string) (Coupon, error) {
	return scanCoupon(tx.QueryRowContext(ctx, selectCoupon+` WHERE id = $1 AND org_id = $2 FOR UPDATE`, id, orgID))
}

func (r *PostgresRepository) getByCode(ctx context.Context, orgID, code string) (Coupon, error) {
	return scanCoupon(r.db.QueryRowContext(ctx, selectCoupon+` WHERE org_id = $1 AND code = $2`, orgID, code))
}

func (r *PostgresRepository) getByCodeForUpdate(ctx context.Context, tx *sql.Tx, orgID, code string) (Coupon, error) {
	return scanCoupon(tx.QueryRowContext(ctx, selectCoupon+` WHERE org_id = $1 AND code = $2 FOR UPDATE`, orgID, code))
}

func (r *PostgresRepository) list(ctx context.Context, orgID string, limit int) ([]Coupon, error) {
	rows, err := r.db.QueryContext(ctx, selectCoupon+` WHERE org_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2`, orgID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]Coupon, 0)
	for rows.Next() {
		c, err := scanCoupon(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
