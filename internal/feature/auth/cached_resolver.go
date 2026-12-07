package auth

import (
	"context"
	"sync"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
)

const userCacheTTL = 5 * time.Minute

type cachedUserEntry struct {
	user      authctx.User
	expiresAt time.Time
}

// CachedResolver wraps an authctx.Resolver and caches user lookups.
// User data (displayName, email, role, avatarPath) changes rarely, so a 5-minute
// TTL eliminates the users table query on every authenticated request.
type CachedResolver struct {
	inner authctx.Resolver
	cache sync.Map
}

func NewCachedResolver(inner authctx.Resolver) *CachedResolver {
	return &CachedResolver{inner: inner}
}

func (r *CachedResolver) Resolve(ctx context.Context, userID string) (authctx.User, error) {
	if v, ok := r.cache.Load(userID); ok {
		e := v.(cachedUserEntry)
		if time.Now().Before(e.expiresAt) {
			return e.user, nil
		}
		r.cache.Delete(userID)
	}
	u, err := r.inner.Resolve(ctx, userID)
	if err != nil {
		return authctx.User{}, err
	}
	r.cache.Store(userID, cachedUserEntry{
		user:      u,
		expiresAt: time.Now().Add(userCacheTTL),
	})
	return u, nil
}

// InvalidateUser evicts the cached entry for userID.
// Call this when a user updates their profile, role, or is deleted.
func (r *CachedResolver) InvalidateUser(userID string) {
	r.cache.Delete(userID)
}
