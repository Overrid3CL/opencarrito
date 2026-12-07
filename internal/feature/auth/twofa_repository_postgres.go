package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/google/uuid"
)

func (r *PostgresRepository) GetTOTP(ctx context.Context, userID string) (TOTPSecret, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT user_id, secret, enabled_at, COALESCE(last_totp_step, 0) FROM user_totp_secrets WHERE user_id = $1`, userID,
	)
	var t TOTPSecret
	var enabledAt sql.NullTime
	if err := row.Scan(&t.UserID, &t.Secret, &enabledAt, &t.LastUsedStep); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TOTPSecret{}, ErrNotFound
		}
		return TOTPSecret{}, err
	}
	t.EnabledAt = database.NullTimePtr(enabledAt)
	return t, nil
}

func (r *PostgresRepository) UpsertTOTP(ctx context.Context, userID, secret string, enabled bool) error {
	var enabledAt any
	if enabled {
		enabledAt = time.Now().UTC()
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_totp_secrets (user_id, secret, enabled_at) VALUES ($1, $2, $3)
		 ON CONFLICT(user_id) DO UPDATE SET secret = EXCLUDED.secret, enabled_at = EXCLUDED.enabled_at`,
		userID, secret, enabledAt,
	)
	return err
}

// UpdateTOTPLastStep records the last accepted TOTP step for replay prevention (AUTH-06).
func (r *PostgresRepository) UpdateTOTPLastStep(ctx context.Context, userID string, step int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE user_totp_secrets SET last_totp_step = $2 WHERE user_id = $1`, userID, step)
	return err
}

func (r *PostgresRepository) DeleteTOTP(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM user_totp_secrets WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `DELETE FROM user_backup_codes WHERE user_id = $1`, userID)
	return err
}

// AddTrustedDevice records a trusted 2FA device (hashed) so it can be revoked
// server-side (AUTH-07).
func (r *PostgresRepository) AddTrustedDevice(ctx context.Context, userID, deviceHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_trusted_devices (id, user_id, device_hash, expires_at, created_at)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (user_id, device_hash) DO UPDATE SET expires_at = EXCLUDED.expires_at`,
		uuid.NewString(), userID, deviceHash,
		expiresAt.UTC(), time.Now().UTC())
	return err
}

// IsTrustedDevice reports whether a non-expired trusted device exists for the user.
func (r *PostgresRepository) IsTrustedDevice(ctx context.Context, userID, deviceHash string) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM user_trusted_devices WHERE user_id=$1 AND device_hash=$2 AND expires_at > $3`,
		userID, deviceHash, time.Now().UTC()).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// RevokeTrustedDevices deletes all trusted devices for a user (on password
// change / 2FA disable) (AUTH-07).
func (r *PostgresRepository) RevokeTrustedDevices(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM user_trusted_devices WHERE user_id = $1`, userID)
	return err
}

func (r *PostgresRepository) ListUnusedBackupCodes(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM user_backup_codes WHERE user_id = $1 AND used_at IS NULL`, userID,
	).Scan(&n)
	return n, err
}

func (r *PostgresRepository) ReplaceBackupCodes(ctx context.Context, userID string, codeHashes []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_backup_codes WHERE user_id = $1`, userID); err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, hash := range codeHashes {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO user_backup_codes (id, user_id, code_hash, created_at) VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), userID, hash, now,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *PostgresRepository) UseBackupCode(ctx context.Context, userID, codeHash string) error {
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`UPDATE user_backup_codes SET used_at = $1 WHERE user_id = $2 AND code_hash = $3 AND used_at IS NULL`,
		now, userID, codeHash,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrInvalidToken
	}
	return nil
}

func (r *PostgresRepository) FindOAuthAccount(ctx context.Context, provider, providerAccountID string) (OAuthAccount, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, provider, provider_account_id, created_at FROM oauth_accounts
		 WHERE provider = $1 AND provider_account_id = $2`,
		provider, providerAccountID,
	)
	var a OAuthAccount
	if err := row.Scan(&a.ID, &a.UserID, &a.Provider, &a.ProviderAccountID, &a.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OAuthAccount{}, ErrNotFound
		}
		return OAuthAccount{}, err
	}
	a.CreatedAt = a.CreatedAt.UTC()
	return a, nil
}

func (r *PostgresRepository) ListOAuthAccountsByUser(ctx context.Context, userID string) ([]OAuthAccount, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, provider, provider_account_id, created_at FROM oauth_accounts WHERE user_id = $1 ORDER BY provider`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OAuthAccount
	for rows.Next() {
		var a OAuthAccount
		if err := rows.Scan(&a.ID, &a.UserID, &a.Provider, &a.ProviderAccountID, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.CreatedAt = a.CreatedAt.UTC()
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) UnlinkOAuthAccount(ctx context.Context, userID, provider string) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM oauth_accounts WHERE user_id = $1 AND provider = $2`, userID, provider,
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

func (r *PostgresRepository) LinkOAuthAccount(ctx context.Context, userID, provider, providerAccountID string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO oauth_accounts (id, user_id, provider, provider_account_id, created_at) VALUES ($1, $2, $3, $4, $5)`,
		uuid.NewString(), userID, provider, providerAccountID, time.Now().UTC(),
	)
	return err
}

func (r *PostgresRepository) CreateOAuthUser(ctx context.Context, email, provider, providerAccountID string) (User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer func() { _ = tx.Rollback() }()

	u := User{
		ID:        uuid.NewString(),
		Email:     email,
		Role:      RoleUser,
		CreatedAt: time.Now().UTC(),
	}
	now := u.CreatedAt
	_, err = tx.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, created_at, email_verified_at, role, workos_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, NULL)`,
		u.ID, u.Email, "", now, now, u.Role,
	)
	if err != nil {
		return User{}, fmt.Errorf("create oauth user: %w", err)
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO oauth_accounts (id, user_id, provider, provider_account_id, created_at) VALUES ($1, $2, $3, $4, $5)`,
		uuid.NewString(), u.ID, provider, providerAccountID, now,
	)
	if err != nil {
		return User{}, err
	}
	u.EmailVerifiedAt = &u.CreatedAt
	if err := tx.Commit(); err != nil {
		return User{}, err
	}
	return u, nil
}

const RoleUser = "user"
const RoleAdmin = "admin"
