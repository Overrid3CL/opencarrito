package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// TokenKind identifies one-time token tables (existing schema, no merge migration).
type TokenKind int

const (
	TokenVerify TokenKind = iota
	TokenReset
	TokenMagic
)

// TokenStore persists and consumes single-use hashed tokens.
type TokenStore interface {
	Create(ctx context.Context, kind TokenKind, userID, tokenHash string, expiresAt time.Time) error
	Consume(ctx context.Context, kind TokenKind, tokenHash string) (userID string, err error)
}

type postgresTokenStore struct {
	db *sql.DB
}

func NewPostgresTokenStore(db *sql.DB) TokenStore {
	return &postgresTokenStore{db: db}
}

func (s *postgresTokenStore) table(kind TokenKind) (string, error) {
	switch kind {
	case TokenVerify:
		return "verification_tokens", nil
	case TokenReset:
		return "password_reset_tokens", nil
	case TokenMagic:
		return "magic_link_tokens", nil
	default:
		return "", fmt.Errorf("unknown token kind")
	}
}

func (s *postgresTokenStore) Create(ctx context.Context, kind TokenKind, userID, tokenHash string, expiresAt time.Time) error {
	table, err := s.table(kind)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO %s (id, user_id, token_hash, expires_at, created_at) VALUES ($1, $2, $3, $4, $5)`, table),
		uuid.NewString(), userID, tokenHash, expiresAt.UTC(), time.Now().UTC(),
	)
	return err
}

func (s *postgresTokenStore) Consume(ctx context.Context, kind TokenKind, tokenHash string) (string, error) {
	table, err := s.table(kind)
	if err != nil {
		return "", err
	}
	row := s.db.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT user_id, expires_at, used_at FROM %s WHERE token_hash = $1`, table),
		tokenHash,
	)
	var userID string
	var expiresAt time.Time
	var usedAt sql.NullTime
	if err := row.Scan(&userID, &expiresAt, &usedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrInvalidToken
		}
		return "", err
	}
	if usedAt.Valid {
		return "", ErrInvalidToken
	}
	if time.Now().After(expiresAt) {
		return "", ErrInvalidToken
	}
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		fmt.Sprintf(`UPDATE %s SET used_at = $1 WHERE token_hash = $2 AND used_at IS NULL`, table),
		now, tokenHash,
	)
	if err != nil {
		return "", err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return "", ErrInvalidToken
	}
	return userID, nil
}
