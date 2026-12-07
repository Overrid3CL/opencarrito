package authctx

import "context"

// APIKey identifies the credential behind a request authenticated through the
// public API (/api/v1). It is present in the context only for such requests;
// session-authenticated (browser) requests never carry it.
//
// Actor model: an API key is not a user. For code that needs a user id (FKs such
// as clients.created_by, audit actor), the API middleware places the key's
// CREATOR in the context as the authctx.User, and this value lets code that
// cares (audit, authorization) tell that the action came from a key and which.
type APIKey struct {
	// ID is the api_keys row id (never the secret).
	ID string
	// Name and Prefix are the key's label and visible prefix, for audit trails.
	Name   string
	Prefix string
	// Scope is the key's access level ("read" or "read_write").
	Scope string
}

type apiKeyCtxKey struct{}

func WithAPIKey(ctx context.Context, k APIKey) context.Context {
	return context.WithValue(ctx, apiKeyCtxKey{}, k)
}

// APIKeyFromContext returns the API key behind the request, if any.
func APIKeyFromContext(ctx context.Context) (APIKey, bool) {
	k, ok := ctx.Value(apiKeyCtxKey{}).(APIKey)
	return k, ok && k.ID != ""
}
