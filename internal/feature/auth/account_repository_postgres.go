package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (r *PostgresRepository) CreateEmailChangeToken(ctx context.Context, userID, newEmail, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO email_change_tokens (id, user_id, new_email, token_hash, expires_at, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.NewString(), userID, strings.ToLower(strings.TrimSpace(newEmail)), tokenHash,
		expiresAt.UTC(), time.Now().UTC(),
	)
	return err
}

func (r *PostgresRepository) ConsumeEmailChangeToken(ctx context.Context, tokenHash string) (string, string, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT user_id, new_email, expires_at, used_at FROM email_change_tokens WHERE token_hash = $1`, tokenHash,
	)
	var userID, newEmail string
	var expiresAt time.Time
	var usedAt sql.NullTime
	if err := row.Scan(&userID, &newEmail, &expiresAt, &usedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", ErrInvalidToken
		}
		return "", "", err
	}
	if usedAt.Valid {
		return "", "", ErrInvalidToken
	}
	if time.Now().After(expiresAt) {
		return "", "", ErrInvalidToken
	}
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`UPDATE email_change_tokens SET used_at = $1 WHERE token_hash = $2 AND used_at IS NULL`, now, tokenHash,
	)
	if err != nil {
		return "", "", err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return "", "", ErrInvalidToken
	}
	return userID, newEmail, nil
}

func (r *PostgresRepository) ListAuthEventsByUser(ctx context.Context, userID string, limit int) ([]AuthEvent, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, event_type, ip_address, COALESCE(metadata, ''), created_at FROM auth_events
		 WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`, userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuthEvent
	for rows.Next() {
		var e AuthEvent
		if err := rows.Scan(&e.ID, &e.EventType, &e.IPAddress, &e.Metadata, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.CreatedAt = e.CreatedAt.UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) GetPreference(ctx context.Context, userID, key string) (string, bool, error) {
	var v string
	err := r.db.QueryRowContext(ctx,
		`SELECT pref_value FROM user_preferences WHERE user_id = $1 AND pref_key = $2`, userID, key,
	).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return v, true, nil
}

func (r *PostgresRepository) SetPreference(ctx context.Context, userID, key, value string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_preferences (user_id, pref_key, pref_value) VALUES ($1, $2, $3)
		 ON CONFLICT(user_id, pref_key) DO UPDATE SET pref_value = EXCLUDED.pref_value`,
		userID, key, value,
	)
	return err
}
