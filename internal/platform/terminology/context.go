package terminology

import (
	"context"
	"sort"
)

type ctxKey struct{}

// WithResolver stores the resolver of the request's organization in ctx.
func WithResolver(ctx context.Context, r Resolver) context.Context {
	return context.WithValue(ctx, ctxKey{}, r)
}

// FromContext returns the resolver in ctx, or the defaults-only one when the
// request has no organization (so callers never branch on nil).
func FromContext(ctx context.Context) Resolver {
	if r, ok := ctx.Value(ctxKey{}).(Resolver); ok && r != nil {
		return r
	}
	return defaultsResolver{}
}

// T resolves key for the organization in ctx. It never returns "": an unknown
// key comes back as the key itself.
func T(ctx context.Context, key string) string {
	return FromContext(ctx).T(ctx, key)
}

// Keys returns every known key, sorted.
func Keys() []string {
	out := make([]string, 0, len(DefaultLabels))
	for k := range DefaultLabels {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// All resolves every known key for the organization in ctx. It is what reaches
// the frontend (nav.terms).
func All(ctx context.Context) map[string]string {
	r := FromContext(ctx)
	out := make(map[string]string, len(DefaultLabels))
	for k := range DefaultLabels {
		out[k] = r.T(ctx, k)
	}
	return out
}

type defaultsResolver struct{}

func (defaultsResolver) T(_ context.Context, key string) string { return lookupDefault(key) }
