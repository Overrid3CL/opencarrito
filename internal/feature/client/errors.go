package client

import (
	"errors"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

var (
	ErrNotFound        = errors.New("client not found")
	ErrOrgRequired     = scope.ErrNoActiveOrg
	ErrUnauthorized    = scope.ErrUnauthorized
	ErrInvalidName     = errors.New("client name is required")
	ErrInvalidType     = errors.New("invalid client type")
	ErrContactRequired = errors.New("at least one contact channel is required")
	ErrInvalidCountry  = errors.New("country must be ISO 3166-1 alpha-2")
	ErrInvalidTaxID    = errors.New("invalid tax id format")
	ErrTaxIDRequired   = errors.New("tax id required for company clients")
	ErrBillingContact  = errors.New("only one billing contact allowed")
	ErrArchived        = errors.New("client is archived")
	ErrDuplicateEmail  = errors.New("primary contact email already exists for this organization")
	// ErrInvalidReference: el payload referencia (tax_rate_id, source_id, ubicación)
	// una fila que no pertenece a la organización activa.
	ErrInvalidReference = errors.New("referenced record not found in this organization")
)
