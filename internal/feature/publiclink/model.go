package publiclink

import (
	"errors"
	"time"
)

// Status values derived from the row (never stored).
const (
	StatusActive  = "active"
	StatusExpired = "expired"
	StatusRevoked = "revoked"
)

// Link is a public_links row. The token (and its hash) is never part of it.
type Link struct {
	ID           string
	OrgID        string
	ResourceType string
	ResourceID   string
	CreatedBy    string
	// CreatedByName is the display name/email of the creator (list screen only).
	CreatedByName string
	CreatedAt     time.Time
	ExpiresAt     time.Time
	RevokedAt     *time.Time
	LastUsedAt    *time.Time
	UseCount      int
}

// StatusAt derives the status at the given instant. Revocation wins.
func (l Link) StatusAt(now time.Time) string {
	switch {
	case l.RevokedAt != nil:
		return StatusRevoked
	case !now.Before(l.ExpiresAt):
		return StatusExpired
	default:
		return StatusActive
	}
}

// CreateInput is the data to issue a link. Duration is one of the keys of
// DurationOptions ("1d", "7d", "30d", "90d").
type CreateInput struct {
	ResourceType string
	ResourceID   string
	Duration     string
}

// CreatedLink is returned once, at creation: Token and URL are never
// retrievable later (only the hash is stored).
type CreatedLink struct {
	Link  Link
	Token string
	URL   string
}

// Page is what a Resolver returns for the public view: the Inertia component
// and its props. It must contain ONLY data the visitor may see.
type Page struct {
	Component string
	Props     map[string]any
}

// Errors of the service. ErrUnavailable is the single answer of the public
// endpoint for every dead link (unknown, malformed, expired, revoked, org
// blocked, resource gone): the endpoint cannot be probed for valid tokens.
var (
	ErrUnavailable         = errors.New("public link unavailable")
	ErrNotFound            = errors.New("not found")
	ErrForbidden           = errors.New("you do not have permission to manage public links")
	ErrUnknownResourceType = errors.New("unknown resource type")
	ErrInvalidDuration     = errors.New("invalid duration")
	ErrTooManyLinks        = errors.New("too many active links for this resource")
	// ErrResourceUnavailable is returned by Resolver.Render when the resource
	// must no longer be served (deleted, archived...). The public endpoint
	// answers it exactly like any other dead link.
	ErrResourceUnavailable = errors.New("resource unavailable")
)
