package publiclink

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

func (r *PostgresRepository) Create(ctx context.Context, l Link, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO public_links (id, org_id, resource_type, resource_id, token_hash, created_by, created_at, expires_at)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8)`,
		l.ID, l.OrgID, l.ResourceType, l.ResourceID, tokenHash, l.CreatedBy, l.CreatedAt.UTC(), l.ExpiresAt.UTC())
	return err
}

func (r *PostgresRepository) ListActive(ctx context.Context, sc scope.Scope, resourceType, resourceID string, now time.Time) ([]Link, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT l.id, l.org_id, l.resource_type, l.resource_id, COALESCE(l.created_by, ''),
		       COALESCE(NULLIF(u.display_name, ''), u.email, ''),
		       l.created_at, l.expires_at, l.revoked_at, l.last_used_at, l.use_count
		FROM public_links l
		LEFT JOIN users u ON u.id = l.created_by
		WHERE l.org_id = $1 AND l.resource_type = $2 AND l.resource_id = $3
		  AND l.revoked_at IS NULL AND l.expires_at > $4
		ORDER BY l.created_at DESC, l.id`,
		sc.OrgID, resourceType, resourceID, now.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Link{}
	for rows.Next() {
		var l Link
		var rev, last sql.NullTime
		if err := rows.Scan(&l.ID, &l.OrgID, &l.ResourceType, &l.ResourceID, &l.CreatedBy, &l.CreatedByName,
			&l.CreatedAt, &l.ExpiresAt, &rev, &last, &l.UseCount); err != nil {
			return nil, err
		}
		l.RevokedAt, l.LastUsedAt = database.NullTimePtr(rev), database.NullTimePtr(last)
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) CountActive(ctx context.Context, sc scope.Scope, resourceType, resourceID string, now time.Time) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM public_links
		WHERE org_id = $1 AND resource_type = $2 AND resource_id = $3
		  AND revoked_at IS NULL AND expires_at > $4`,
		sc.OrgID, resourceType, resourceID, now.UTC()).Scan(&n)
	return n, err
}

func (r *PostgresRepository) Revoke(ctx context.Context, sc scope.Scope, id string, at time.Time) (Link, bool, error) {
	var l Link
	l.ID, l.OrgID = id, sc.OrgID
	err := r.db.QueryRowContext(ctx, `
		UPDATE public_links SET revoked_at = $3
		WHERE org_id = $1 AND id = $2 AND revoked_at IS NULL
		RETURNING resource_type, resource_id, expires_at`,
		sc.OrgID, id, at.UTC()).Scan(&l.ResourceType, &l.ResourceID, &l.ExpiresAt)
	if err == nil {
		return l, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Link{}, false, err
	}
	// Nothing updated: either already revoked (idempotent) or not in this org.
	err = r.db.QueryRowContext(ctx, `
		SELECT resource_type, resource_id, expires_at FROM public_links
		WHERE org_id = $1 AND id = $2`, sc.OrgID, id).Scan(&l.ResourceType, &l.ResourceID, &l.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Link{}, false, ErrNotFound
	}
	if err != nil {
		return Link{}, false, err
	}
	return l, false, nil
}

func (r *PostgresRepository) FindByHash(ctx context.Context, tokenHash string) (Link, string, string, error) {
	var l Link
	var stored, orgName string
	var rev, last sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT l.id, l.org_id, l.resource_type, l.resource_id, l.token_hash, o.name,
		       l.created_at, l.expires_at, l.revoked_at, l.last_used_at, l.use_count
		FROM public_links l
		JOIN organizations o ON o.id = l.org_id
		WHERE l.token_hash = $1`, tokenHash).Scan(
		&l.ID, &l.OrgID, &l.ResourceType, &l.ResourceID, &stored, &orgName,
		&l.CreatedAt, &l.ExpiresAt, &rev, &last, &l.UseCount)
	if errors.Is(err, sql.ErrNoRows) {
		return Link{}, "", "", ErrNotFound
	}
	if err != nil {
		return Link{}, "", "", err
	}
	l.RevokedAt, l.LastUsedAt = database.NullTimePtr(rev), database.NullTimePtr(last)
	return l, stored, orgName, nil
}

func (r *PostgresRepository) Touch(ctx context.Context, id string, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE public_links SET last_used_at = $2, use_count = use_count + 1 WHERE id = $1`,
		id, at.UTC())
	return err
}
