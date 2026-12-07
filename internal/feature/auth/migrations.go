package auth

import (
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

//go:embed migrations/001_users.sql
var migrationUsers string

//go:embed migrations/017_workos_migration.sql
var migrationWorkOS string

//go:embed migrations/241_drop_legacy_auth.sql
var migrationDropLegacyAuth string

func Migrations() []database.Migration {
	return []database.Migration{
		{Version: "002", Name: "users", SQL: migrationUsers},
		{Version: "006", Name: "users_email_verified_at", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "users", "email_verified_at", "TIMESTAMPTZ")
		}},
		// Idempotent: recovers DBs where ALTER ran but schema_migrations row was missing.
		{Version: "007", Name: "users_locked_until", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "users", "locked_until", "TIMESTAMPTZ")
		}},
		{Version: "008", Name: "sessions", SQL: `CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    revoked_at TIMESTAMPTZ
)`},
		{Version: "009", Name: "sessions_user_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id)`},
		{Version: "010", Name: "sessions_token_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_sessions_token ON sessions(token_hash)`},
		{Version: "011", Name: "verification_tokens", SQL: `CREATE TABLE IF NOT EXISTS verification_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
)`},
		{Version: "012", Name: "verification_tokens_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_verification_tokens_hash ON verification_tokens(token_hash)`},
		{Version: "013", Name: "password_reset_tokens", SQL: `CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
)`},
		{Version: "014", Name: "password_reset_tokens_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_hash ON password_reset_tokens(token_hash)`},
		{Version: "015", Name: "login_attempts", SQL: `CREATE TABLE IF NOT EXISTS login_attempts (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL,
    ip_address TEXT,
    success BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL
)`},
		{Version: "016", Name: "login_attempts_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_login_attempts_email_created ON login_attempts(email, created_at)`},
		{Version: "017", Name: "users_role", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "users", "role", "TEXT NOT NULL DEFAULT 'user'")
		}},
		{Version: "018", Name: "user_totp_secrets", SQL: `CREATE TABLE IF NOT EXISTS user_totp_secrets (
    user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    secret TEXT NOT NULL,
    enabled_at TIMESTAMPTZ
)`},
		{Version: "019", Name: "user_backup_codes", SQL: `CREATE TABLE IF NOT EXISTS user_backup_codes (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code_hash TEXT NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
)`},
		{Version: "020", Name: "user_backup_codes_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_backup_codes_user ON user_backup_codes(user_id)`},
		{Version: "021", Name: "oauth_accounts", SQL: `CREATE TABLE IF NOT EXISTS oauth_accounts (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    provider_account_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE(provider, provider_account_id)
)`},
		{Version: "022", Name: "oauth_accounts_user_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_oauth_accounts_user ON oauth_accounts(user_id)`},
		{Version: "023", Name: "magic_link_tokens", SQL: `CREATE TABLE IF NOT EXISTS magic_link_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
)`},
		{Version: "024", Name: "magic_link_tokens_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_magic_link_tokens_hash ON magic_link_tokens(token_hash)`},
		{Version: "025", Name: "auth_events", SQL: `CREATE TABLE IF NOT EXISTS auth_events (
    id TEXT PRIMARY KEY,
    event_type TEXT NOT NULL,
    user_id TEXT,
    email TEXT,
    ip_address TEXT,
    metadata TEXT,
    created_at TIMESTAMPTZ NOT NULL
)`},
		{Version: "026", Name: "auth_events_created_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_auth_events_created ON auth_events(created_at)`},
		{Version: "027", Name: "users_avatar_path", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "users", "avatar_path", "TEXT")
		}},
		{Version: "028", Name: "users_display_name", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "users", "display_name", "TEXT")
		}},
		{Version: "029", Name: "email_change_tokens", SQL: `CREATE TABLE IF NOT EXISTS email_change_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    new_email TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
)`},
		{Version: "030", Name: "email_change_tokens_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_email_change_tokens_hash ON email_change_tokens(token_hash)`},
		{Version: "031", Name: "user_preferences", SQL: `CREATE TABLE IF NOT EXISTS user_preferences (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pref_key TEXT NOT NULL,
    pref_value TEXT NOT NULL,
    PRIMARY KEY (user_id, pref_key)
)`},
		// AUTH-06: track the last accepted TOTP step to reject replays.
		{Version: "152", Name: "user_totp_last_step", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "user_totp_secrets", "last_totp_step", "BIGINT NOT NULL DEFAULT 0")
		}},
		// AUTH-07: server-side record of trusted 2FA devices so they can be revoked.
		{Version: "153", Name: "user_trusted_devices", SQL: `CREATE TABLE IF NOT EXISTS user_trusted_devices (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_hash TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE(user_id, device_hash)
)`},
		{Version: "154", Name: "user_trusted_devices_idx", SQL: `CREATE INDEX IF NOT EXISTS idx_trusted_devices_user ON user_trusted_devices(user_id)`},
		// Date columns were TEXT (RFC3339) in older databases; convert to TIMESTAMPTZ.
		// No-op on databases created with the TIMESTAMPTZ definitions above.
		{Version: "160", Name: "auth_timestamptz", Apply: func(q database.ExecQuerier) error {
			return database.ConvertTextColumns(q, database.ConvertToTimestamptz, authTimestampColumns)
		}},
		// Support sessions started by a platform admin (impersonation, docs/admin-plataforma.md).
		// Deleting the admin removes the support sessions they opened.
		{Version: "180", Name: "sessions_impersonator_id", Apply: func(q database.ExecQuerier) error {
			if err := database.AddColumnIfNotExists(q, "sessions", "impersonator_id", "TEXT REFERENCES users(id) ON DELETE CASCADE"); err != nil {
				return err
			}
			_, err := q.Exec(`CREATE INDEX IF NOT EXISTS idx_sessions_impersonator ON sessions(impersonator_id) WHERE impersonator_id IS NOT NULL`)
			return err
		}},
		// WorkOS user link. Version 017 is already users_role; this is a new version
		// so existing databases pick up the column instead of skipping a reused number.
		{Version: "240", Name: "users_workos_id", SQL: migrationWorkOS},
		// Version 016 is already login_attempts_idx. Dropping those tables under a
		// new number is what actually runs on databases that already applied 016.
		{Version: "241", Name: "drop_legacy_auth", SQL: migrationDropLegacyAuth},
	}
}

// OpenRepository runs auth migrations and returns the PostgreSQL repository (for tests).
func OpenRepository(db *sql.DB) (*PostgresRepository, error) {
	if err := database.RunMigrations(db, Migrations()); err != nil {
		return nil, err
	}
	return NewPostgresRepository(db), nil
}

// authTimestampColumns lists every date/time column owned by the auth feature.
var authTimestampColumns = map[string][]string{
	"users":                 {"created_at", "email_verified_at", "locked_until"},
	"sessions":              {"expires_at", "created_at", "last_seen_at", "revoked_at"},
	"verification_tokens":   {"expires_at", "used_at", "created_at"},
	"password_reset_tokens": {"expires_at", "used_at", "created_at"},
	"login_attempts":        {"created_at"},
	"user_totp_secrets":     {"enabled_at"},
	"user_backup_codes":     {"used_at", "created_at"},
	"oauth_accounts":        {"created_at"},
	"magic_link_tokens":     {"expires_at", "used_at", "created_at"},
	"auth_events":           {"created_at"},
	"email_change_tokens":   {"expires_at", "used_at", "created_at"},
	"user_trusted_devices":  {"expires_at", "created_at"},
}
