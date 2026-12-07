package apikey

import (
	"context"
	"sync"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// memRepo is an in-memory Repository for unit tests (no database).
type memRepo struct {
	mu            sync.Mutex
	keys          map[string]Key
	hashes        map[string]string // id -> hash
	orgs          map[string]OrgInfo
	inactive      map[string]bool // creator no longer owner/admin, by key id
	touchCalls    int
	touchErr      error
	lastTouchedAt time.Time
}

func newMemRepo() *memRepo {
	return &memRepo{
		keys: map[string]Key{}, hashes: map[string]string{},
		orgs: map[string]OrgInfo{}, inactive: map[string]bool{},
	}
}

func (m *memRepo) Create(_ context.Context, k Key, hash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.keys[k.ID] = k
	m.hashes[k.ID] = hash
	if _, ok := m.orgs[k.OrgID]; !ok {
		m.orgs[k.OrgID] = OrgInfo{ID: k.OrgID, Name: "Org " + k.OrgID, Slug: "org-" + k.OrgID}
	}
	return nil
}

func (m *memRepo) List(_ context.Context, sc scope.Scope) ([]Key, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Key{}
	for _, k := range m.keys {
		if k.OrgID == sc.OrgID {
			out = append(out, k)
		}
	}
	return out, nil
}

func (m *memRepo) Revoke(_ context.Context, sc scope.Scope, id string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.keys[id]
	if !ok || k.OrgID != sc.OrgID {
		return ErrNotFound
	}
	if k.RevokedAt == nil {
		k.RevokedAt = &at
		m.keys[id] = k
	}
	return nil
}

func (m *memRepo) FindByHash(_ context.Context, hash string) (Key, string, OrgInfo, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, h := range m.hashes {
		if h == hash {
			k := m.keys[id]
			return k, h, m.orgs[k.OrgID], !m.inactive[id], nil
		}
	}
	return Key{}, "", OrgInfo{}, false, ErrInvalidKey
}

func (m *memRepo) TouchLastUsed(_ context.Context, id string, at time.Time, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.touchCalls++
	m.lastTouchedAt = at
	return m.touchErr
}

// ctxFor builds a session-like context for org/user with the given org role.
func ctxFor(orgID, userID, role string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{OrgID: orgID, UserID: userID, Role: role})
}
