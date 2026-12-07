package publicapi

import "context"

// Principal is who a public request acts for.
type Principal struct {
	OrgID      string
	Livemode   bool
	OriginHost string // normalized; empty when the request had no Origin
}

type principalContextKey struct{}

func withPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, p)
}

// PrincipalFrom returns the store and mode authenticated for this request.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalContextKey{}).(Principal)
	return p, ok
}
