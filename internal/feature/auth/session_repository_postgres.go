package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/session"
	"github.com/google/uuid"
)

type PostgresSessionRepository struct {
	db *sql.DB
}

func NewPostgresSessionRepository(db *sql.DB) *PostgresSessionRepository {
	return &PostgresSessionRepository{db: db}
}

func (r *PostgresSessionRepository) Create(ctx context.Context, userID, tokenHash, ip, ua string, expiresAt time.Time) (session.Record, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_seen_at, ip_address, user_agent)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, userID, tokenHash,
		expiresAt.UTC(), now, now,
		nullString(ip), nullString(ua),
	)
	if err != nil {
		return session.Record{}, fmt.Errorf("create session: %w", err)
	}
	return session.Record{ID: id, UserID: userID, CreatedAt: now, ExpiresAt: expiresAt}, nil
}

// CreateImpersonation inserts a support session for userID started by the
// platform admin impersonatorID (sessions.impersonator_id).
func (r *PostgresSessionRepository) CreateImpersonation(ctx context.Context, userID, impersonatorID, tokenHash, ip, ua string, expiresAt time.Time) (session.Record, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_seen_at, ip_address, user_agent, impersonator_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		id, userID, tokenHash,
		expiresAt.UTC(), now, now,
		nullString(ip), nullString(ua), impersonatorID,
	)
	if err != nil {
		return session.Record{}, fmt.Errorf("create impersonation session: %w", err)
	}
	return session.Record{ID: id, UserID: userID, CreatedAt: now, ExpiresAt: expiresAt, ImpersonatorID: impersonatorID}, nil
}

func (r *PostgresSessionRepository) FindByTokenHash(ctx context.Context, tokenHash string) (session.Record, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, created_at, expires_at, COALESCE(impersonator_id, '') FROM sessions
		 WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash,
	)
	var rec session.Record
	if err := row.Scan(&rec.ID, &rec.UserID, &rec.CreatedAt, &rec.ExpiresAt, &rec.ImpersonatorID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return session.Record{}, session.ErrInvalidSession
		}
		return session.Record{}, fmt.Errorf("find session: %w", err)
	}
	rec.CreatedAt = rec.CreatedAt.UTC()
	rec.ExpiresAt = rec.ExpiresAt.UTC()
	return rec, nil
}

func (r *PostgresSessionRepository) Touch(ctx context.Context, id string, expiresAt time.Time) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET last_seen_at = $1, expires_at = $2 WHERE id = $3 AND revoked_at IS NULL`,
		now, expiresAt.UTC(), id,
	)
	return err
}

func (r *PostgresSessionRepository) Revoke(ctx context.Context, id string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, `UPDATE sessions SET revoked_at = $1 WHERE id = $2`, now, id)
	return err
}

// RevokeForUser revokes a single session scoped to its owner in one statement,
// returning the number of rows affected (0 → not found / not owned). Avoids
// listing every session just to authorize one revocation (AUTH-08).
func (r *PostgresSessionRepository) RevokeForUser(ctx context.Context, userID, id string) (int64, error) {
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET revoked_at = $1 WHERE id = $2 AND user_id = $3 AND revoked_at IS NULL`,
		now, id, userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *PostgresSessionRepository) RevokeAllForUser(ctx context.Context, userID string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, `UPDATE sessions SET revoked_at = $1 WHERE user_id = $2 AND revoked_at IS NULL`, now, userID)
	return err
}

func (r *PostgresSessionRepository) RevokeOthers(ctx context.Context, userID, exceptID string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET revoked_at = $1 WHERE user_id = $2 AND id != $3 AND revoked_at IS NULL`,
		now, userID, exceptID,
	)
	return err
}

func (r *PostgresSessionRepository) ListForUser(ctx context.Context, userID string) ([]Session, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, expires_at, created_at, last_seen_at, COALESCE(ip_address, ''), COALESCE(user_agent, '')
		 FROM sessions WHERE user_id = $1 AND revoked_at IS NULL ORDER BY last_seen_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.ID, &s.UserID, &s.ExpiresAt, &s.CreatedAt, &s.LastSeenAt, &s.IPAddress, &s.UserAgent); err != nil {
			return nil, err
		}
		s.ExpiresAt, s.CreatedAt, s.LastSeenAt = s.ExpiresAt.UTC(), s.CreatedAt.UTC(), s.LastSeenAt.UTC()
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
