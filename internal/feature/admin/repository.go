package admin

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("admin: not found")

// Repository reads (and, for unlocking, writes) platform-wide data.
//
// IMPORTANT: unlike every tenant feature, these queries are DELIBERATELY
// cross-tenant. They never filter by organization and must never be reachable
// from tenant routes: the only caller is the /admin area, which is gated by the
// platform role (users.role = 'admin'). Do not reuse them in tenant handlers.
type Repository interface {
	Overview(ctx context.Context, since time.Time, recent int) (Overview, error)
	ListOrganizations(ctx context.Context, f ListFilter) ([]OrgRow, int, error)
	GetOrganization(ctx context.Context, id string) (OrgDetail, error)
	ListUsers(ctx context.Context, f ListFilter) ([]UserRow, int, error)
	GetUser(ctx context.Context, id string) (UserBrief, error)
	// IsPlatformAdmin reads users.role straight from the database (no cache) so a
	// revoked operator loses access immediately.
	IsPlatformAdmin(ctx context.Context, userID string) (bool, error)
	// UnlockUser clears the account lock and the failed-login counter.
	UnlockUser(ctx context.Context, userID string) error
}
