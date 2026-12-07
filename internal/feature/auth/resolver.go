package auth

import (
	"context"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
)

type UserResolver struct {
	svc *Service
}

func NewUserResolver(svc *Service) *UserResolver {
	return &UserResolver{svc: svc}
}

func (r *UserResolver) Resolve(ctx context.Context, userID string) (authctx.User, error) {
	u, err := r.svc.FindByID(ctx, userID)
	if err != nil {
		return authctx.User{}, err
	}
	return authctx.User{ID: u.ID, Email: u.Email, Role: u.Role, DisplayName: u.DisplayName, AvatarPath: u.AvatarPath}, nil
}

func (r *PostgresRepository) Sessions() *PostgresSessionRepository {
	return r.sessions
}
