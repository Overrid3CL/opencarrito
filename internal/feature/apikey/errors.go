package apikey

import (
	"errors"

	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

var (
	ErrNotFound      = errors.New("api key not found")
	ErrForbidden     = errors.New("only owners and admins manage api keys")
	ErrInvalidName   = errors.New("api key name is required (max 80 characters)")
	ErrInvalidScope  = errors.New("invalid api key scope")
	ErrInvalidExpiry = errors.New("expiration must be in the future")
	ErrOrgRequired   = scope.ErrNoActiveOrg
	ErrUnauthorized  = scope.ErrUnauthorized

	// Authentication failures (the middleware maps them to 401).
	ErrInvalidKey = errors.New("invalid api key")
	ErrKeyRevoked = errors.New("api key revoked")
	ErrKeyExpired = errors.New("api key expired")
)
