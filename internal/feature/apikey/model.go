package apikey

import "time"

// Scopes (alcances) of an API key.
const (
	// ScopeRead allows GET requests only.
	ScopeRead = "read"
	// ScopeReadWrite allows reads and writes.
	ScopeReadWrite = "read_write"
)

// Status values derived from the row (never stored).
const (
	StatusActive  = "active"
	StatusExpired = "expired"
	StatusRevoked = "revoked"
)

// ValidScope reports whether s is a known scope.
func ValidScope(s string) bool { return s == ScopeRead || s == ScopeReadWrite }

// Key is an API key row. The secret is never part of it.
type Key struct {
	ID         string
	OrgID      string
	Name       string
	Prefix     string
	Scope      string
	CreatedBy  string
	CreatedAt  time.Time
	LastUsedAt *time.Time
	ExpiresAt  *time.Time
	RevokedAt  *time.Time
	// CreatorName is the display name/email of the creator (list screen only).
	CreatorName string
}

// StatusAt derives the key status at the given instant. Revocation wins.
func (k Key) StatusAt(now time.Time) string {
	switch {
	case k.RevokedAt != nil:
		return StatusRevoked
	case k.ExpiresAt != nil && !now.Before(*k.ExpiresAt):
		return StatusExpired
	default:
		return StatusActive
	}
}

// Principal is what the API middleware learns from a valid key.
type Principal struct {
	KeyID   string
	Name    string
	Prefix  string
	Scope   string
	OrgID   string
	OrgName string
	OrgSlug string
	// ActorUserID is the key's creator: the user id services and audit see.
	ActorUserID string
	ExpiresAt   *time.Time
}

// CanWrite reports whether the principal may call write endpoints.
func (p Principal) CanWrite() bool { return p.Scope == ScopeReadWrite }

// CreateInput is the data to issue a key.
type CreateInput struct {
	Name      string
	Scope     string
	ExpiresAt *time.Time
}

// CreatedKey is returned once, at creation: Plaintext is never retrievable later.
type CreatedKey struct {
	Key       Key
	Plaintext string
}
