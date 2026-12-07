package publiclink

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// Repository persists public links. Every method that takes a scope.Scope
// filters by org_id in the SQL, including operations by id. FindByHash is the
// only cross-tenant lookup, by design: the token hash identifies the tenant.
type Repository interface {
	Create(ctx context.Context, l Link, tokenHash string) error
	// ListActive returns the not-revoked, not-expired links of one resource, newest first.
	ListActive(ctx context.Context, sc scope.Scope, resourceType, resourceID string, now time.Time) ([]Link, error)
	CountActive(ctx context.Context, sc scope.Scope, resourceType, resourceID string, now time.Time) (int, error)
	// Revoke marks the link revoked. changed is false when it already was.
	// ErrNotFound when the id is not in the organization.
	Revoke(ctx context.Context, sc scope.Scope, id string, at time.Time) (link Link, changed bool, err error)
	// FindByHash resolves a token hash. ErrNotFound when no row matches.
	FindByHash(ctx context.Context, tokenHash string) (link Link, storedHash, orgName string, err error)
	// Touch records one use of the link.
	Touch(ctx context.Context, id string, at time.Time) error
}
