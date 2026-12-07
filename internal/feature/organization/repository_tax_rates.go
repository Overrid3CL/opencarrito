package organization

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

func (r *postgresRepository) ListTaxRates(ctx context.Context, orgID string) ([]TaxRate, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, org_id, name, percent, is_default, created_at, updated_at
		 FROM tax_rates WHERE org_id=$1 ORDER BY name`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TaxRate
	for rows.Next() {
		tr, err := scanTaxRateRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, tr)
	}
	if out == nil {
		out = []TaxRate{}
	}
	return out, rows.Err()
}

func (r *postgresRepository) GetTaxRate(ctx context.Context, orgID, id string) (TaxRate, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, org_id, name, percent, is_default, created_at, updated_at
		 FROM tax_rates WHERE org_id=$1 AND id=$2`, orgID, id)
	return scanTaxRate(row)
}

func (r *postgresRepository) GetDefaultTaxRate(ctx context.Context, orgID string) (TaxRate, error) {
	// Devuelve la tasa marcada como predeterminada; si ninguna lo está (datos
	// antiguos creados antes de auto-marcar la primera tasa) cae a la más
	// antigua, para que /settings/general y las cotizaciones siempre muestren
	// un IVA por defecto cuando existe al menos una tasa.
	row := r.db.QueryRowContext(ctx,
		`SELECT id, org_id, name, percent, is_default, created_at, updated_at
		 FROM tax_rates WHERE org_id=$1 ORDER BY is_default DESC, created_at ASC, name ASC LIMIT 1`, orgID)
	return scanTaxRate(row)
}

func (r *postgresRepository) CreateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error) {
	if tr.ID == "" {
		tr.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	if tr.CreatedAt.IsZero() {
		tr.CreatedAt = now
	}
	tr.UpdatedAt = tr.CreatedAt
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return TaxRate{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if tr.IsDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE tax_rates SET is_default=false WHERE org_id=$1`, tr.OrgID); err != nil {
			return TaxRate{}, err
		}
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO tax_rates (id, org_id, name, percent, is_default, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		tr.ID, tr.OrgID, tr.Name, tr.Percent, tr.IsDefault, now, now)
	if err != nil {
		return TaxRate{}, err
	}
	if err := tx.Commit(); err != nil {
		return TaxRate{}, err
	}
	return r.GetTaxRate(ctx, tr.OrgID, tr.ID)
}

func (r *postgresRepository) UpdateTaxRate(ctx context.Context, tr TaxRate) (TaxRate, error) {
	now := time.Now().UTC()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return TaxRate{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if tr.IsDefault {
		// Solo las demás tasas de la MISMA organización; si tr.ID no pertenece a
		// la org, el UPDATE de abajo no afecta filas y la transacción se revierte.
		if _, err := tx.ExecContext(ctx, `UPDATE tax_rates SET is_default=false WHERE org_id=$1 AND id<>$2`, tr.OrgID, tr.ID); err != nil {
			return TaxRate{}, err
		}
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE tax_rates SET name=$3, percent=$4, is_default=$5, updated_at=$6 WHERE org_id=$1 AND id=$2`,
		tr.OrgID, tr.ID, tr.Name, tr.Percent, tr.IsDefault, now)
	if err := requireAffected(res, err); err != nil {
		return TaxRate{}, err
	}
	if err := tx.Commit(); err != nil {
		return TaxRate{}, err
	}
	return r.GetTaxRate(ctx, tr.OrgID, tr.ID)
}

func (r *postgresRepository) DeleteTaxRate(ctx context.Context, orgID, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM tax_rates WHERE org_id=$1 AND id=$2`, orgID, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *postgresRepository) SetDefaultTaxRate(ctx context.Context, orgID, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE tax_rates SET is_default=false WHERE org_id=$1`, orgID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE tax_rates SET is_default=true, updated_at=$3 WHERE org_id=$1 AND id=$2`,
		orgID, id, time.Now().UTC())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func scanTaxRate(s orgScanner) (TaxRate, error) {
	var tr TaxRate
	var isDefault bool
	if err := s.Scan(&tr.ID, &tr.OrgID, &tr.Name, &tr.Percent, &isDefault, &tr.CreatedAt, &tr.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TaxRate{}, ErrNotFound
		}
		return TaxRate{}, err
	}
	tr.IsDefault = isDefault
	tr.CreatedAt, tr.UpdatedAt = tr.CreatedAt.UTC(), tr.UpdatedAt.UTC()
	return tr, nil
}

func scanTaxRateRow(r rowScanner) (TaxRate, error) {
	return scanTaxRate(r)
}
