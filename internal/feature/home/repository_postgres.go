package home

import (
	"context"
	"database/sql"
)

type postgresRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) ClientCount(ctx context.Context, orgID string) (int, error) {
	const q = `SELECT COUNT(1) FROM clients WHERE org_id = $1`
	var count int
	if err := r.db.QueryRowContext(ctx, q, orgID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
