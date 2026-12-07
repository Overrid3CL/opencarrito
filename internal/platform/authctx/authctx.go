package authctx

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type User struct {
	ID          string
	Email       string
	Role        string
	DisplayName string
	AvatarPath  string
}

// RoleUser / RoleAdmin are values of the GLOBAL platform role (users.role).
// RoleAdmin means "operator of the SaaS platform" (see docs/admin-plataforma.md);
// it is unrelated to the admin/owner role a member has inside an organization
// (organization_members.role). It is only ever granted explicitly: the
// platform-admin CLI (cmd/platform-admin), onboard-tenant --platform-role or the
// development seed (SEED_USER_ROLE).
const RoleUser = "user"
const RoleAdmin = "admin"

// Impersonation describes a support session in which a platform admin is acting
// as another user. It is present in the request context only for such sessions.
type Impersonation struct {
	// ImpersonatorID is the platform admin behind the session.
	ImpersonatorID string
	// ExpiresAt is the hard expiry of the impersonation session (no sliding renewal).
	ExpiresAt time.Time
}

type ctxKey int

const (
	userCtxKey ctxKey = iota
	impersonationCtxKey
)

func WithImpersonation(ctx context.Context, imp Impersonation) context.Context {
	return context.WithValue(ctx, impersonationCtxKey, imp)
}

// ImpersonationFromContext returns the impersonation info when the current
// session is a support session started by a platform admin.
func ImpersonationFromContext(ctx context.Context) (Impersonation, bool) {
	imp, ok := ctx.Value(impersonationCtxKey).(Impersonation)
	return imp, ok
}

// IsImpersonating reports whether the request runs inside a support session.
func IsImpersonating(ctx context.Context) bool {
	_, ok := ImpersonationFromContext(ctx)
	return ok
}

func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userCtxKey).(User)
	return u, ok
}

func UserID(ctx context.Context) (string, bool) {
	u, ok := UserFromContext(ctx)
	if !ok || u.ID == "" {
		return "", false
	}
	return u.ID, true
}

type Resolver interface {
	Resolve(ctx context.Context, userID string) (User, error)
}

// NormalizePlatformRole validates a requested platform role: "" means RoleUser,
// anything other than RoleUser/RoleAdmin is rejected so a typo can never grant
// (or silently fail to grant) operator access.
func NormalizePlatformRole(role string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "", RoleUser:
		return RoleUser, nil
	case RoleAdmin:
		return RoleAdmin, nil
	default:
		return "", fmt.Errorf("rol de plataforma inválido %q (usa %q o %q)", role, RoleUser, RoleAdmin)
	}
}
