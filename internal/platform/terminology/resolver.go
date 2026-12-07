package terminology

import (
	"context"
	"sync"
)

// Resolver resolves a term with precedence: organization override > industry
// pack > DefaultLabels.
type Resolver interface {
	T(ctx context.Context, key string) string
}

type resolver struct {
	pack      map[string]string
	overrides map[string]string
}

type cacheKey struct {
	orgID        string
	industryCode string
}

var (
	cacheMu sync.RWMutex
	cache   = make(map[cacheKey]*resolver)
)

// StoreLoader loads the pack of an industry and the overrides of an
// organization from wherever they live.
type StoreLoader interface {
	LoadPack(industryCode string) (map[string]string, error)
	LoadOverrides(orgID string) (map[string]string, error)
}

// NewResolver builds the resolver of an organization+industry, cached per
// process. A loader error degrades that layer to empty (the term falls to the
// next layer) instead of failing the request over a label.
func NewResolver(loader StoreLoader, orgID, industryCode string) Resolver {
	ck := cacheKey{orgID: orgID, industryCode: industryCode}
	cacheMu.RLock()
	r, ok := cache[ck]
	cacheMu.RUnlock()
	if ok {
		return r
	}

	pack, err := loader.LoadPack(industryCode)
	if err != nil || pack == nil {
		pack = map[string]string{}
	}
	overrides, err := loader.LoadOverrides(orgID)
	if err != nil || overrides == nil {
		overrides = map[string]string{}
	}
	r = &resolver{pack: pack, overrides: overrides}
	cacheMu.Lock()
	cache[ck] = r
	cacheMu.Unlock()
	return r
}

// InvalidateCache drops every cached resolver of an organization. Call it when
// its industry or its overrides change. (A changed industry already yields a
// new cache entry, but the old one would stay in memory.)
func InvalidateCache(orgID string) {
	cacheMu.Lock()
	for k := range cache {
		if k.orgID == orgID {
			delete(cache, k)
		}
	}
	cacheMu.Unlock()
}

func (r *resolver) T(_ context.Context, key string) string {
	if v := r.overrides[key]; v != "" {
		return v
	}
	if v := r.pack[key]; v != "" {
		return v
	}
	return lookupDefault(key)
}

// lookupDefault returns DefaultLabels[key], or the key itself when it is not a
// known key (so a typo shows up on screen instead of as an empty label).
func lookupDefault(key string) string {
	if v := DefaultLabels[key]; v != "" {
		return v
	}
	return key
}
