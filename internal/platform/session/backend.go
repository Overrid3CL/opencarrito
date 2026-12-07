package session

import (
	"context"
	"time"
)

type Record struct {
	ID        string
	UserID    string
	CreatedAt time.Time
	ExpiresAt time.Time
	// ImpersonatorID is the platform admin behind a support session. Empty for
	// normal sessions. Impersonation sessions never renew (see Store.Touch).
	ImpersonatorID string
}

// ImpersonationBackend is implemented by backends that can persist support
// sessions started by a platform admin (sessions.impersonator_id).
type ImpersonationBackend interface {
	CreateImpersonation(ctx context.Context, userID, impersonatorID, tokenHash, ip, ua string, expiresAt time.Time) (Record, error)
}

type Backend interface {
	Create(ctx context.Context, userID, tokenHash, ip, ua string, expiresAt time.Time) (Record, error)
	FindByTokenHash(ctx context.Context, tokenHash string) (Record, error)
	Touch(ctx context.Context, id string, expiresAt time.Time) error
	Revoke(ctx context.Context, id string) error
	RevokeAllForUser(ctx context.Context, userID string) error
	RevokeOthers(ctx context.Context, userID, exceptID string) error
}
