package permission

import (
	"context"
	"sort"

	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

// Set is a collection of permission keys granted to a role.
// The zero value (nil) is usable for reads: it simply grants nothing.
type Set map[string]struct{}

// NewSet builds a Set from the given keys, ignoring empty ones.
func NewSet(keys ...string) Set {
	s := make(Set, len(keys))
	for _, key := range keys {
		if key == "" {
			continue
		}
		s[key] = struct{}{}
	}
	return s
}

// Has reports whether the set grants key. It is nil-safe.
func (s Set) Has(key string) bool {
	if s == nil {
		return false
	}
	_, ok := s[key]
	return ok
}

// Keys returns the granted keys sorted alphabetically. It is nil-safe.
func (s Set) Keys() []string {
	keys := make([]string, 0, len(s))
	for key := range s {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Clone returns a copy of the set, so callers cannot mutate a cached value.
func (s Set) Clone() Set {
	out := make(Set, len(s))
	for key := range s {
		out[key] = struct{}{}
	}
	return out
}

// AllKnown returns every registered permission key. This is the set granted to
// the owner role, which is always allowed to do everything.
func AllKnown() Set {
	registryMu.RLock()
	defer registryMu.RUnlock()
	s := make(Set, len(registry))
	for key := range registry {
		s[key] = struct{}{}
	}
	return s
}

// MemberCan reports whether an organization member holds key. It is the one
// authorization question every gate (middleware, services, handlers) asks.
//
// When the member's permissions were resolved (Perms != nil) only they count.
// When they were never resolved (tests that build an OrgMember by hand, the
// API-key principal), it falls back to the set of the member's system role, so
// a permission gate is never stricter or looser than the role gate it replaced.
func MemberCan(m orgctx.OrgMember, key string) bool {
	if m.Perms == nil {
		// A custom role whose grants were never resolved is denied: its base
		// role says nothing about what the organization actually granted.
		if m.RoleID != "" && m.Role != orgctx.RoleOwner {
			return false
		}
		return LegacySetForRole(m.Role).Has(key)
	}
	return m.Can(key)
}

// SetOf returns the full permission set of a member with the same fallback as
// MemberCan: resolved Perms when present, the system-role set otherwise. It is
// what is shared with the frontend.
func SetOf(m orgctx.OrgMember) Set {
	if m.Perms == nil {
		if m.RoleID != "" && m.Role != orgctx.RoleOwner {
			return Set{}
		}
		return LegacySetForRole(m.Role)
	}
	return Set(m.Perms).Clone()
}

// Can reports whether the organization member in ctx holds key. It denies when
// there is no member in context.
func Can(ctx context.Context, key string) bool {
	m, ok := orgctx.OrgMemberFromContext(ctx)
	return ok && MemberCan(m, key)
}
