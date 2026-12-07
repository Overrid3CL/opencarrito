package assistant

import (
	"context"
	"database/sql"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) InsertUsage(ctx context.Context, rec UsageRecord) error {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return err
	}
	id := rec.ID
	if id == "" {
		id = uuid.NewString()
	}
	createdAt := rec.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO assistant_usages (id, org_id, user_id, use_case, input_tokens, output_tokens, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		id, sc.OrgID, sc.UserID, rec.UseCase, rec.InputTokens, rec.OutputTokens, createdAt.UTC(),
	)
	return err
}

func (r *PostgresRepository) CountUsage(ctx context.Context, from, to time.Time) (int, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return 0, err
	}
	var n int
	err = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM assistant_usages WHERE org_id = $1 AND created_at >= $2 AND created_at < $3`,
		sc.OrgID, from.UTC(), to.UTC(),
	).Scan(&n)
	return n, err
}
