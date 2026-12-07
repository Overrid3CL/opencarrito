package client

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

func (r *PostgresRepository) GetLocationTaxRateID(ctx context.Context, sc scope.Scope, locationID string) (string, error) {
	var taxRateID sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT tax_rate_id FROM client_locations WHERE org_id=$1 AND id=$2`, sc.OrgID, locationID,
	).Scan(&taxRateID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if taxRateID.Valid {
		return taxRateID.String, nil
	}
	return "", nil
}

func (r *PostgresRepository) Restore(ctx context.Context, sc scope.Scope, id string) error {
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`UPDATE clients SET status=$3, updated_at=$4 WHERE org_id=$1 AND id=$2`,
		sc.OrgID, id, StatusActive, now,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) UpdateInternalNotes(ctx context.Context, sc scope.Scope, id, notes string) error {
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`UPDATE clients SET internal_notes=$3, updated_at=$4 WHERE org_id=$1 AND id=$2`,
		sc.OrgID, id, notes, now,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
