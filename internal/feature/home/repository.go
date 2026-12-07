package home

import "context"

// Repository exposes the read queries needed by the home dashboard.
type Repository interface {
	// ClientCount returns the number of clients for an org.
	ClientCount(ctx context.Context, orgID string) (int, error)
}
