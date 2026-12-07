package session

import (
	"context"
	"sync"
	"time"
)

// sessionCacheTTL is how long a validated session record is kept in memory.
// Normal logout is unaffected (browser clears the cookie). The tradeoff is that
// admin-forced revocation (RevokeAllForUser, RevokeOthers) takes effect after TTL.
const sessionCacheTTL = 30 * time.Second

type cachedSessionEntry struct {
	record    Record
	expiresAt time.Time
}

// CachedBackend wraps a Backend and caches FindByTokenHash results so the
// session DB query is skipped on most authenticated requests.
type CachedBackend struct {
	inner Backend
	cache sync.Map
}

func NewCachedBackend(inner Backend) *CachedBackend {
	return &CachedBackend{inner: inner}
}

func (b *CachedBackend) FindByTokenHash(ctx context.Context, tokenHash string) (Record, error) {
	if v, ok := b.cache.Load(tokenHash); ok {
		e := v.(cachedSessionEntry)
		if time.Now().Before(e.expiresAt) {
			return e.record, nil
		}
		b.cache.Delete(tokenHash)
	}
	rec, err := b.inner.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return Record{}, err
	}
	b.cache.Store(tokenHash, cachedSessionEntry{
		record:    rec,
		expiresAt: time.Now().Add(sessionCacheTTL),
	})
	return rec, nil
}

func (b *CachedBackend) Create(ctx context.Context, userID, tokenHash, ip, ua string, expiresAt time.Time) (Record, error) {
	return b.inner.Create(ctx, userID, tokenHash, ip, ua, expiresAt)
}

// CreateImpersonation delegates to the inner backend when it supports support sessions.
func (b *CachedBackend) CreateImpersonation(ctx context.Context, userID, impersonatorID, tokenHash, ip, ua string, expiresAt time.Time) (Record, error) {
	ib, ok := b.inner.(ImpersonationBackend)
	if !ok {
		return Record{}, ErrImpersonationUnsupported
	}
	return ib.CreateImpersonation(ctx, userID, impersonatorID, tokenHash, ip, ua, expiresAt)
}

func (b *CachedBackend) Touch(ctx context.Context, id string, expiresAt time.Time) error {
	return b.inner.Touch(ctx, id, expiresAt)
}

func (b *CachedBackend) Revoke(ctx context.Context, id string) error {
	err := b.inner.Revoke(ctx, id)
	if err == nil {
		b.invalidate(func(r Record) bool { return r.ID == id })
	}
	return err
}

func (b *CachedBackend) RevokeAllForUser(ctx context.Context, userID string) error {
	err := b.inner.RevokeAllForUser(ctx, userID)
	if err == nil {
		b.invalidate(func(r Record) bool { return r.UserID == userID })
	}
	return err
}

func (b *CachedBackend) RevokeOthers(ctx context.Context, userID, exceptID string) error {
	err := b.inner.RevokeOthers(ctx, userID, exceptID)
	if err == nil {
		b.invalidate(func(r Record) bool { return r.UserID == userID && r.ID != exceptID })
	}
	return err
}

// invalidate drops every cached entry whose record matches pred so that a
// revocation takes effect immediately instead of after the cache TTL (AUTH-03).
func (b *CachedBackend) invalidate(pred func(Record) bool) {
	b.cache.Range(func(key, value any) bool {
		if e, ok := value.(cachedSessionEntry); ok && pred(e.record) {
			b.cache.Delete(key)
		}
		return true
	})
}
