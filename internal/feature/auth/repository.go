package auth

import (
	"context"
	"time"
)

type Repository interface {
	Count(ctx context.Context) (int, error)
	Create(ctx context.Context, email, passwordHash string, verified bool) (User, error)
	CreateWithWorkOS(ctx context.Context, email, workosUserID, displayName string) (User, error)
	// FindOrCreateDevUser returns the user with this email, creating it (verified,
	// without workos_user_id) when it does not exist. Only the dev driver calls it.
	FindOrCreateDevUser(ctx context.Context, email string, now time.Time) (User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, id string) (User, error)
	FindByWorkOSID(ctx context.Context, workosUserID string) (User, error)
	SetWorkOSID(ctx context.Context, userID, workosUserID string) error
	MarkEmailVerified(ctx context.Context, userID string) error
	UpdatePassword(ctx context.Context, userID, passwordHash string) error
	SetLockedUntil(ctx context.Context, userID string, until *time.Time) error
	SetRole(ctx context.Context, userID, role string) error
	UpdateAvatarPath(ctx context.Context, userID, path string) error
	UpdateDisplayName(ctx context.Context, userID, displayName string) error
	UpdateEmail(ctx context.Context, userID, email string) error
	DeleteUser(ctx context.Context, userID string) error

	RecordLoginAttempt(ctx context.Context, email, ip string, success bool) error
	CountFailedLoginAttempts(ctx context.Context, email string, since time.Time) (int, error)

	ListSessions(ctx context.Context, userID string) ([]Session, error)
	RevokeSession(ctx context.Context, userID, sessionID string) error
	RevokeAllSessions(ctx context.Context, userID string) error

	GetTOTP(ctx context.Context, userID string) (TOTPSecret, error)
	UpsertTOTP(ctx context.Context, userID, secret string, enabled bool) error
	UpdateTOTPLastStep(ctx context.Context, userID string, step int64) error
	DeleteTOTP(ctx context.Context, userID string) error
	AddTrustedDevice(ctx context.Context, userID, deviceHash string, expiresAt time.Time) error
	IsTrustedDevice(ctx context.Context, userID, deviceHash string) (bool, error)
	RevokeTrustedDevices(ctx context.Context, userID string) error
	ListUnusedBackupCodes(ctx context.Context, userID string) (int, error)
	ReplaceBackupCodes(ctx context.Context, userID string, codeHashes []string) error
	UseBackupCode(ctx context.Context, userID, codeHash string) error

	FindOAuthAccount(ctx context.Context, provider, providerAccountID string) (OAuthAccount, error)
	ListOAuthAccountsByUser(ctx context.Context, userID string) ([]OAuthAccount, error)
	UnlinkOAuthAccount(ctx context.Context, userID, provider string) error
	LinkOAuthAccount(ctx context.Context, userID, provider, providerAccountID string) error
	CreateOAuthUser(ctx context.Context, email, provider, providerAccountID string) (User, error)

	CreateEmailChangeToken(ctx context.Context, userID, newEmail, tokenHash string, expiresAt time.Time) error
	ConsumeEmailChangeToken(ctx context.Context, tokenHash string) (userID, newEmail string, err error)

	ListAuthEventsByUser(ctx context.Context, userID string, limit int) ([]AuthEvent, error)

	GetPreference(ctx context.Context, userID, key string) (string, bool, error)
	SetPreference(ctx context.Context, userID, key, value string) error
}
