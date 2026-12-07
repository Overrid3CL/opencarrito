package auth

import "time"

type User struct {
	ID              string
	Email           string
	PasswordHash    string
	WorkOSUserID    string
	Role            string
	DisplayName     string
	AvatarPath      string
	EmailVerifiedAt *time.Time
	LockedUntil     *time.Time
	CreatedAt       time.Time
}

// HasPassword reports whether the user can sign in with email/password.
func (u User) HasPassword() bool {
	return u.PasswordHash != ""
}

type OAuthAccount struct {
	ID                string
	UserID            string
	Provider          string
	ProviderAccountID string
	CreatedAt         time.Time
}

type TOTPSecret struct {
	UserID    string
	Secret    string
	EnabledAt *time.Time
	// LastUsedStep is the last accepted TOTP time-step; codes at this step or
	// earlier are rejected to prevent replay (AUTH-06).
	LastUsedStep int64
}

type BackupCode struct {
	ID        string
	UserID    string
	UsedAt    *time.Time
	CreatedAt time.Time
}

type Session struct {
	ID         string
	UserID     string
	ExpiresAt  time.Time
	CreatedAt  time.Time
	LastSeenAt time.Time
	IPAddress  string
	UserAgent  string
}

type VerificationToken struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

type PasswordResetToken struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}
