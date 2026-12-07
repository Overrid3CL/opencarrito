package auth

import (
	"context"
	"database/sql"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/google/uuid"
)

// Auth event types for audit logging.
type EventType string

const (
	EventLoginSuccess    EventType = "login_success"
	EventLoginFailure    EventType = "login_failure"
	EventAccountLocked   EventType = "account_locked"
	EventPasswordReset   EventType = "password_reset"
	EventEmailVerified   EventType = "email_verified"
	Event2FAEnabled      EventType = "2fa_enabled"
	Event2FADisabled     EventType = "2fa_disabled"
	EventSessionRevoked  EventType = "session_revoked"
	EventOAuthLogin      EventType = "oauth_login"
	EventMagicLinkLogin  EventType = "magic_link_login"
	EventRegister        EventType = "register"
	EventEmailChangeRequested EventType = "email_change_requested"
	EventEmailChanged         EventType = "email_changed"
	EventAvatarRemoved        EventType = "avatar_removed"
	EventOAuthUnlinked        EventType = "oauth_unlinked"
	EventAccountDeleted       EventType = "account_deleted"
	EventDataExported         EventType = "data_exported"
	EventBackupCodesRegenerated EventType = "backup_codes_regenerated"
	EventPasswordChanged        EventType = "password_changed"

	// Platform-admin actions (internal/feature/admin). user_id is the AFFECTED
	// user; the acting admin travels in the JSON metadata.
	EventImpersonationStarted EventType = "impersonation_started"
	EventImpersonationEnded   EventType = "impersonation_ended"
	EventAdminAccountUnlocked EventType = "admin_account_unlocked"
	EventAdminSessionsRevoked EventType = "admin_sessions_revoked"
)

// AuthEvent is a row from auth_events for display in account security.
type AuthEvent struct {
	ID        string
	EventType EventType
	IPAddress string
	Metadata  string
	CreatedAt time.Time
}

// AuditLogger records auth security events without coupling to HTTP views.
type AuditLogger interface {
	Log(ctx context.Context, event EventType, userID, email, ip, metadata string) error
}

type postgresAuditLogger struct {
	db *sql.DB
}

func NewPostgresAuditLogger(db *sql.DB) AuditLogger {
	return &postgresAuditLogger{db: db}
}

func (a *postgresAuditLogger) Log(ctx context.Context, event EventType, userID, email, ip, metadata string) error {
	// Muchos llamadores no conocen la IP (servicios): toma la del request si existe.
	if ip == "" {
		ip = audit.IPFromContext(ctx)
	}
	_, err := a.db.ExecContext(ctx,
		`INSERT INTO auth_events (id, event_type, user_id, email, ip_address, metadata, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.NewString(), string(event), nullString(userID), nullString(email), nullString(ip), nullString(metadata),
		time.Now().UTC(),
	)
	return err
}

type noopAuditLogger struct{}

func (noopAuditLogger) Log(context.Context, EventType, string, string, string, string) error {
	return nil
}
