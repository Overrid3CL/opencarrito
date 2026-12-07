package client

import (
	"context"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

type Repository interface {
	List(ctx context.Context, sc scope.Scope, f Filter) ([]ListItem, int, error)
	GetDetail(ctx context.Context, sc scope.Scope, id string) (ClientDetail, error)
	ListLeadSources(ctx context.Context, sc scope.Scope) ([]LeadSource, error)
	CreateBundle(ctx context.Context, sc scope.Scope, c Client, locations []Location, contacts []Contact) (ClientDetail, error)
	UpdateBundle(ctx context.Context, sc scope.Scope, c Client, locations []Location, contacts []Contact) (ClientDetail, error)
	Archive(ctx context.Context, sc scope.Scope, id string) error
	Restore(ctx context.Context, sc scope.Scope, id string) error
	UpdateInternalNotes(ctx context.Context, sc scope.Scope, id, notes string) error
	ExistsPrimaryEmail(ctx context.Context, sc scope.Scope, email, excludeClientID string) (bool, error)
}
