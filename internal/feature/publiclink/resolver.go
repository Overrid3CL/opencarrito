package publiclink

import (
	"context"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

// Resolver teaches the public-link machinery how to handle ONE resource type
// (e.g. "client"). Each feature that wants its resource shareable implements it
// and registers it at startup with Service.MustRegisterResolver (cmd/api).
// Reference: internal/feature/client/public_link.go.
type Resolver interface {
	// Type is the stable key stored in public_links.resource_type. Never rename
	// it once links exist.
	Type() string

	// Lookup runs at CREATION time, on behalf of an authenticated user. It must
	// confirm that the resource exists in sc's organization (filter by org in
	// the SQL) and return a human label for the audit log. A resource of
	// another organization must answer exactly like a missing one: ErrNotFound.
	Lookup(ctx context.Context, sc scope.Scope, resourceID string) (label string, err error)

	// Render runs on the PUBLIC endpoint, with no user in the context. The
	// organization comes from link.OrgID (the link, never the visitor's input);
	// every query must filter by it. Return ONLY visitor-safe data, built from
	// an explicit allowlist DTO (never serialize the domain model), and
	// ErrResourceUnavailable when the resource must not be served any more.
	Render(ctx context.Context, link Link) (Page, error)
}
