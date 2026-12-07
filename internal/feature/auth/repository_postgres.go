package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/google/uuid"
)

type PostgresRepository struct {
	db       *sql.DB
	sessions *PostgresSessionRepository
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db, sessions: NewPostgresSessionRepository(db)}
}

func (r *PostgresRepository) Count(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return n, nil
}

func (r *PostgresRepository) Create(ctx context.Context, email, passwordHash string, verified bool) (User, error) {
	u := User{
		ID:           uuid.NewString(),
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: passwordHash,
		Role:         RoleUser,
		CreatedAt:    time.Now().UTC(),
	}
	var verifiedAt any
	if verified {
		verifiedAt = u.CreatedAt
		u.EmailVerifiedAt = &u.CreatedAt
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, created_at, email_verified_at, role, workos_user_id) VALUES ($1, $2, $3, $4, $5, $6, NULL)`,
		u.ID, u.Email, u.PasswordHash, u.CreatedAt, verifiedAt, RoleUser,
	)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) CreateWithWorkOS(ctx context.Context, email, workosUserID, displayName string) (User, error) {
	u := User{
		ID:          uuid.NewString(),
		Email:       strings.ToLower(strings.TrimSpace(email)),
		Role:        RoleUser,
		CreatedAt:   time.Now().UTC(),
		DisplayName: displayName,
	}
	// WorkOS users are pre-verified
	u.EmailVerifiedAt = &u.CreatedAt

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, created_at, email_verified_at, role, workos_user_id, display_name) 
		 VALUES ($1, $2, NULL, $3, $4, $5, $6, $7)`,
		u.ID, u.Email, u.CreatedAt, u.EmailVerifiedAt, RoleUser, workosUserID, nullString(displayName),
	)
	if err != nil {
		return User{}, fmt.Errorf("create workos user: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) FindOrCreateDevUser(ctx context.Context, email string, now time.Time) (User, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	newID := uuid.NewString()

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, created_at, email_verified_at, role, workos_user_id, display_name) 
		 VALUES ($1, $2, NULL, $3, $4, $5, NULL, '')
		 ON CONFLICT (email) DO NOTHING`,
		newID, normalized, now, now, RoleUser,
	)
	if err != nil {
		return User{}, fmt.Errorf("find or create dev user: %w", err)
	}

	row := r.db.QueryRowContext(ctx,
		`SELECT id, email, COALESCE(password_hash, ''), COALESCE(workos_user_id, ''), created_at, email_verified_at, locked_until, COALESCE(role, 'user'), COALESCE(avatar_path, ''), COALESCE(display_name, '') 
		 FROM users WHERE LOWER(email) = LOWER($1)`,
		normalized,
	)
	return scanUser(row)
}

func (r *PostgresRepository) FindByWorkOSID(ctx context.Context, workosUserID string) (User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, email, COALESCE(password_hash, ''), COALESCE(workos_user_id, ''), created_at, email_verified_at, locked_until, COALESCE(role, 'user'), COALESCE(avatar_path, ''), COALESCE(display_name, '') 
		 FROM users WHERE workos_user_id = $1`,
		workosUserID,
	)
	return scanUser(row)
}

func (r *PostgresRepository) SetWorkOSID(ctx context.Context, userID, workosUserID string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET workos_user_id = $1 WHERE id = $2`, workosUserID, userID)
	return err
}

func (r *PostgresRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, email, COALESCE(password_hash, ''), COALESCE(workos_user_id, ''), created_at, email_verified_at, locked_until, COALESCE(role, 'user'), COALESCE(avatar_path, ''), COALESCE(display_name, '') FROM users WHERE LOWER(email) = LOWER($1)`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	return scanUser(row)
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, email, COALESCE(password_hash, ''), COALESCE(workos_user_id, ''), created_at, email_verified_at, locked_until, COALESCE(role, 'user'), COALESCE(avatar_path, ''), COALESCE(display_name, '') FROM users WHERE id = $1`, id,
	)
	return scanUser(row)
}

func (r *PostgresRepository) UpdateAvatarPath(ctx context.Context, userID, path string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET avatar_path = $1 WHERE id = $2`, nullString(path), userID)
	return err
}

func (r *PostgresRepository) UpdateDisplayName(ctx context.Context, userID, displayName string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET display_name = $1 WHERE id = $2`, nullString(strings.TrimSpace(displayName)), userID)
	return err
}

func (r *PostgresRepository) UpdateEmail(ctx context.Context, userID, email string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET email = $1 WHERE id = $2`, strings.ToLower(strings.TrimSpace(email)), userID)
	return err
}

func (r *PostgresRepository) DeleteUser(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)
	return err
}

func (r *PostgresRepository) MarkEmailVerified(ctx context.Context, userID string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, `UPDATE users SET email_verified_at = $1 WHERE id = $2`, now, userID)
	return err
}

func (r *PostgresRepository) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, passwordHash, userID)
	return err
}

func (r *PostgresRepository) SetRole(ctx context.Context, userID, role string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET role = $1 WHERE id = $2`, role, userID)
	return err
}

func (r *PostgresRepository) SetLockedUntil(ctx context.Context, userID string, until *time.Time) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET locked_until = $1 WHERE id = $2`, database.TimeParam(until), userID)
	return err
}

func (r *PostgresRepository) RecordLoginAttempt(context.Context, string, string, bool) error {
	return nil
}

func (r *PostgresRepository) CountFailedLoginAttempts(context.Context, string, time.Time) (int, error) {
	return 0, nil
}

func (r *PostgresRepository) ListSessions(ctx context.Context, userID string) ([]Session, error) {
	return r.sessions.ListForUser(ctx, userID)
}

func (r *PostgresRepository) RevokeAllSessions(ctx context.Context, userID string) error {
	return r.sessions.RevokeAllForUser(ctx, userID)
}

func (r *PostgresRepository) RevokeSession(ctx context.Context, userID, sessionID string) error {
	n, err := r.sessions.RevokeForUser(ctx, userID, sessionID)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

type scannable interface {
	Scan(dest ...any) error
}

func scanUser(row scannable) (User, error) {
	var u User
	var createdAt time.Time
	var emailVerifiedAt, lockedUntil sql.NullTime
	if err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.WorkOSUserID, &createdAt, &emailVerifiedAt, &lockedUntil, &u.Role, &u.AvatarPath, &u.DisplayName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, fmt.Errorf("scan user: %w", err)
	}
	u.CreatedAt = createdAt.UTC()
	u.EmailVerifiedAt = database.NullTimePtr(emailVerifiedAt)
	u.LockedUntil = database.NullTimePtr(lockedUntil)
	if u.Role == "" {
		u.Role = RoleUser
	}
	return u, nil
}
