package inertia

import (
	"context"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/flash"
	"github.com/Overrid3CL/opencarrito/internal/platform/security"
)

type csrfProp struct{}

func (csrfProp) PropWithContext(ctx context.Context) any {
	return security.TokenFromContext(ctx)
}

type authProp struct{}

func (authProp) PropWithContext(ctx context.Context) any {
	if u, ok := authctx.UserFromContext(ctx); ok {
		return map[string]any{
			"user": map[string]any{
				"id":          u.ID,
				"email":       u.Email,
				"displayName": u.DisplayName,
				"avatarPath":  u.AvatarPath,
				"role":        u.Role,
			},
		}
	}
	return map[string]any{"user": nil}
}

// impersonationProp exposes the support-session banner data: null for normal
// sessions, or who is being viewed and when the session ends.
type impersonationProp struct{}

func (impersonationProp) PropWithContext(ctx context.Context) any {
	imp, ok := authctx.ImpersonationFromContext(ctx)
	if !ok {
		return nil
	}
	u, _ := authctx.UserFromContext(ctx)
	return map[string]any{
		"userId":      u.ID,
		"userEmail":   u.Email,
		"displayName": u.DisplayName,
		"expiresAt":   imp.ExpiresAt.UTC().Format(time.RFC3339),
	}
}

type flashProp struct{}

func (flashProp) PropWithContext(ctx context.Context) any {
	type flashMessage struct {
		Message     string `json:"message"`
		Description string `json:"description,omitempty"`
	}
	out := map[string]any{}
	if msg, ok := flash.FromContext(ctx); ok {
		out[string(msg.Kind)] = flashMessage{Message: msg.Message, Description: msg.Description}
	}
	return out
}

type navProp struct{}

func (navProp) PropWithContext(ctx context.Context) any {
	if r, ok := requestFromContext(ctx); ok {
		return buildNav(r, ctx)
	}
	return NavProps{}
}
