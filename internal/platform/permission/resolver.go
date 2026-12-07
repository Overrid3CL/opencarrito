package permission

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// DefaultTTL is how long a resolved role grant set stays cached.
const DefaultTTL = 60 * time.Second

// ErrNoGrantsReader is returned when a role set would need a database lookup
// but no GrantsReader was wired. The caller still gets the legacy set.
var ErrNoGrantsReader = errors.New("permission: no grants reader configured")

// GrantsReader reads the permission keys granted to a custom org role.
type GrantsReader interface {
	RoleGrants(ctx context.Context, roleID string) ([]string, error)
}

type cacheEntry struct {
	set       Set
	expiresAt time.Time
}

// CachedGrants resolves the permission set of a role, caching each lookup for
// TTL so that a request does not hit the database on every authorization check.
// It is safe for concurrent use.
type CachedGrants struct {
	reader GrantsReader
	ttl    time.Duration
	now    func() time.Time

	mu      sync.RWMutex
	entries map[string]cacheEntry
}

// NewCachedGrants returns a resolver backed by r with the default 60s TTL.
// A nil reader is allowed: every lookup then falls back to the legacy sets.
func NewCachedGrants(r GrantsReader) *CachedGrants {
	return NewCachedGrantsWithTTL(r, DefaultTTL)
}

// NewCachedGrantsWithTTL returns a resolver with a custom cache TTL.
// A non-positive ttl falls back to DefaultTTL.
func NewCachedGrantsWithTTL(r GrantsReader, ttl time.Duration) *CachedGrants {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &CachedGrants{
		reader:  r,
		ttl:     ttl,
		now:     time.Now,
		entries: map[string]cacheEntry{},
	}
}

// SetFor is the single extension point for custom organization roles. cmd/api
// wires a GrantsReader backed by org_role_permissions (organization feature) and
// ResolveMember sets orgctx.OrgMember.RoleID for custom roles only.
//
// SetFor resolves the permission set of a membership.
//
// The owner base role always gets every registered key without touching the
// database. A membership with no custom role (empty roleID) gets the frozen
// legacy set of its base role, also without a database lookup. Any other role
// is read through the GrantsReader and cached per roleID for the TTL.
//
// A custom role fails closed. When the reader is missing or fails, SetFor
// returns the last set it resolved for that role if it still has one (even
// past its TTL) and an empty, non-nil set otherwise, together with the error.
// It never falls back to the legacy set of baseRole: a custom role built on
// "admin" with a handful of keys would silently become a full admin every time
// the database hiccups.
func (c *CachedGrants) SetFor(ctx context.Context, roleID, baseRole string) (Set, error) {
	if baseRole == orgctx.RoleOwner {
		return AllKnown(), nil
	}
	if roleID == "" {
		return LegacySetForRole(baseRole), nil
	}
	if c == nil || c.reader == nil {
		slog.Warn("permission: custom role denied, no grants reader", "role_id", roleID, "base_role", baseRole, "error", ErrNoGrantsReader)
		return Set{}, ErrNoGrantsReader
	}

	if set, ok := c.lookup(roleID); ok {
		return set, nil
	}

	keys, err := c.reader.RoleGrants(ctx, roleID)
	if err != nil {
		if stale, ok := c.stale(roleID); ok {
			slog.Warn("permission: grants lookup failed, serving the last resolved set", "role_id", roleID, "base_role", baseRole, "error", err)
			return stale, err
		}
		slog.Warn("permission: grants lookup failed, custom role denied", "role_id", roleID, "base_role", baseRole, "error", err)
		return Set{}, err
	}

	set := NewSet(keys...)
	for key := range set {
		if OwnerOnly(key) {
			delete(set, key)
		}
	}
	c.store(roleID, set)
	return set.Clone(), nil
}

// InvalidateRole drops the cached set of a single role.
func (c *CachedGrants) InvalidateRole(roleID string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, roleID)
}

// InvalidateAll drops every cached set.
func (c *CachedGrants) InvalidateAll() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = map[string]cacheEntry{}
}

// lookup returns a copy of the cached set for roleID when it has not expired.
func (c *CachedGrants) lookup(roleID string) (Set, bool) {
	c.mu.RLock()
	entry, ok := c.entries[roleID]
	c.mu.RUnlock()
	if !ok || !c.now().Before(entry.expiresAt) {
		return nil, false
	}
	return entry.set.Clone(), true
}

// stale returns a copy of the last set resolved for roleID, expired or not.
func (c *CachedGrants) stale(roleID string) (Set, bool) {
	c.mu.RLock()
	entry, ok := c.entries[roleID]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	return entry.set.Clone(), true
}

func (c *CachedGrants) store(roleID string, set Set) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]cacheEntry{}
	}
	c.entries[roleID] = cacheEntry{set: set, expiresAt: c.now().Add(c.ttl)}
}
