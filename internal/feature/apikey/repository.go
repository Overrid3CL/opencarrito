package apikey

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// Repository persists API keys. Every method that takes a scope.Scope filters by
// org_id in the SQL, including operations by id.
type Repository interface {
	Create(ctx context.Context, k Key, hash string) error
	List(ctx context.Context, sc scope.Scope) ([]Key, error)
	// Revoke marks the key revoked (idempotent). ErrNotFound if it is not in the org.
	Revoke(ctx context.Context, sc scope.Scope, id string, at time.Time) error
	// FindByHash is the authentication lookup (cross-tenant by design: the hash
	// identifies the tenant). creatorActive is true while the creator is still an
	// owner/admin of the key's organization.
	FindByHash(ctx context.Context, hash string) (key Key, storedHash string, org OrgInfo, creatorActive bool, err error)
	// TouchLastUsed sets last_used_at unless it was already set within the last
	// minRefresh (so concurrent replicas do not write on every request).
	TouchLastUsed(ctx context.Context, id string, at time.Time, minRefresh time.Duration) error
}

// OrgInfo is the organization data the API exposes about a key's tenant.
type OrgInfo struct {
	ID   string
	Name string
	Slug string
}
