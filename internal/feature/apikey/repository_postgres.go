package apikey

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

var _ Repository = (*PostgresRepository)(nil)

func (r *PostgresRepository) Create(ctx context.Context, k Key, hash string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO api_keys (id, org_id, name, prefix, key_hash, scope, created_by, created_at, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		k.ID, k.OrgID, k.Name, k.Prefix, hash, k.Scope, k.CreatedBy, k.CreatedAt.UTC(),
		database.TimeParam(k.ExpiresAt))
	return err
}

func (r *PostgresRepository) List(ctx context.Context, sc scope.Scope) ([]Key, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT k.id, k.org_id, k.name, k.prefix, k.scope, k.created_by,
		       COALESCE(NULLIF(u.display_name, ''), u.email, ''),
		       k.created_at, k.last_used_at, k.expires_at, k.revoked_at
		FROM api_keys k
		LEFT JOIN users u ON u.id = k.created_by
		WHERE k.org_id = $1
		ORDER BY k.created_at DESC, k.id`, sc.OrgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Key{}
	for rows.Next() {
		var k Key
		var last, exp, rev sql.NullTime
		if err := rows.Scan(&k.ID, &k.OrgID, &k.Name, &k.Prefix, &k.Scope, &k.CreatedBy, &k.CreatorName,
			&k.CreatedAt, &last, &exp, &rev); err != nil {
			return nil, err
		}
		k.LastUsedAt, k.ExpiresAt, k.RevokedAt = database.NullTimePtr(last), database.NullTimePtr(exp), database.NullTimePtr(rev)
		out = append(out, k)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) Revoke(ctx context.Context, sc scope.Scope, id string, at time.Time) error {
	// COALESCE keeps the original revocation instant, making the call idempotent.
	res, err := r.db.ExecContext(ctx,
		`UPDATE api_keys SET revoked_at = COALESCE(revoked_at, $3) WHERE org_id = $1 AND id = $2`,
		sc.OrgID, id, at.UTC())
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

func (r *PostgresRepository) FindByHash(ctx context.Context, hash string) (Key, string, OrgInfo, bool, error) {
	var k Key
	var org OrgInfo
	var stored string
	var active bool
	var last, exp, rev sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT k.id, k.org_id, k.name, k.prefix, k.key_hash, k.scope, k.created_by,
		       k.created_at, k.last_used_at, k.expires_at, k.revoked_at,
		       o.id, o.name, o.slug,
		       EXISTS (SELECT 1 FROM organization_members m
		               WHERE m.organization_id = k.org_id AND m.user_id = k.created_by
		                 AND m.role IN ('owner', 'admin'))
		FROM api_keys k
		JOIN organizations o ON o.id = k.org_id
		WHERE k.key_hash = $1`, hash).Scan(
		&k.ID, &k.OrgID, &k.Name, &k.Prefix, &stored, &k.Scope, &k.CreatedBy,
		&k.CreatedAt, &last, &exp, &rev,
		&org.ID, &org.Name, &org.Slug, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return Key{}, "", OrgInfo{}, false, ErrInvalidKey
	}
	if err != nil {
		return Key{}, "", OrgInfo{}, false, err
	}
	k.LastUsedAt, k.ExpiresAt, k.RevokedAt = database.NullTimePtr(last), database.NullTimePtr(exp), database.NullTimePtr(rev)
	return k, stored, org, active, nil
}

func (r *PostgresRepository) TouchLastUsed(ctx context.Context, id string, at time.Time, minRefresh time.Duration) error {
	at = at.UTC()
	_, err := r.db.ExecContext(ctx, `
		UPDATE api_keys SET last_used_at = $2
		WHERE id = $1 AND (last_used_at IS NULL OR last_used_at <= $3)`,
		id, at, at.Add(-minRefresh))
	return err
}
