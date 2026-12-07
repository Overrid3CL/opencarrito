package admin

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
)

// ImpersonationTTL is the hard lifetime of a support session. It is never
// extended (no sliding renewal): when it ends the admin returns to their own
// session or logs in again.
const ImpersonationTTL = time.Hour

// recentWindow / recentCount define the "altas recientes" block of the overview.
const (
	recentWindow = 30 * 24 * time.Hour
	recentCount  = 5
)

var (
	// ErrSelfImpersonation: an admin cannot impersonate themselves.
	ErrSelfImpersonation = errors.New("admin: cannot impersonate yourself")
	// ErrTargetIsPlatformAdmin: platform admins can never be impersonated.
	ErrTargetIsPlatformAdmin = errors.New("admin: cannot impersonate a platform admin")
)

// AuditLogger is the subset of auth.AuditLogger used here (auth_events).
type AuditLogger interface {
	Log(ctx context.Context, event auth.EventType, userID, email, ip, metadata string) error
}

type Service struct {
	repo  Repository
	audit AuditLogger
	now   func() time.Time
	// Subscription feature removed
}

func NewService(repo Repository, audit AuditLogger) *Service {
	return &Service{repo: repo, audit: audit, now: func() time.Time { return time.Now().UTC() }}
}

// Actor identifies the platform admin performing an action.
type Actor struct {
	ID    string
	Email string
	IP    string
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	return s.repo.Overview(ctx, s.now().Add(-recentWindow), recentCount)
}

func (s *Service) ListOrganizations(ctx context.Context, f ListFilter) ([]OrgRow, int, error) {
	return s.repo.ListOrganizations(ctx, f)
}

func (s *Service) GetOrganization(ctx context.Context, id string) (OrgDetail, error) {
	return s.repo.GetOrganization(ctx, id)
}

func (s *Service) ListUsers(ctx context.Context, f ListFilter) ([]UserRow, int, error) {
	return s.repo.ListUsers(ctx, f)
}

// User returns the minimal identity of a user.
func (s *Service) User(ctx context.Context, id string) (UserBrief, error) {
	return s.repo.GetUser(ctx, id)
}

func (s *Service) IsPlatformAdmin(ctx context.Context, userID string) (bool, error) {
	return s.repo.IsPlatformAdmin(ctx, userID)
}

// UnlockUser clears the lock on target's account and records the action.
func (s *Service) UnlockUser(ctx context.Context, actor Actor, targetID string) error {
	target, err := s.repo.GetUser(ctx, targetID)
	if err != nil {
		return err
	}
	if err := s.repo.UnlockUser(ctx, targetID); err != nil {
		return err
	}
	s.log(ctx, auth.EventAdminAccountUnlocked, actor, target)
	return nil
}

// RevokeUserSessions runs revoke (e.g. session.Store.RevokeAllForUser) for the
// target and audits the action.
func (s *Service) RevokeUserSessions(ctx context.Context, actor Actor, targetID string, revoke func(context.Context, string) error) error {
	target, err := s.repo.GetUser(ctx, targetID)
	if err != nil {
		return err
	}
	if err := revoke(ctx, targetID); err != nil {
		return err
	}
	s.log(ctx, auth.EventAdminSessionsRevoked, actor, target)
	return nil
}

// AuthorizeImpersonation applies the target rules for "Entrar como este usuario":
// the user must exist, must not be the admin themselves and must not be a
// platform admin. Role is read from the database, not from caches.
func (s *Service) AuthorizeImpersonation(ctx context.Context, actor Actor, targetID string) (UserBrief, error) {
	if targetID == actor.ID {
		return UserBrief{}, ErrSelfImpersonation
	}
	target, err := s.repo.GetUser(ctx, targetID)
	if err != nil {
		return UserBrief{}, err
	}
	if target.Role == authctx.RoleAdmin {
		return UserBrief{}, ErrTargetIsPlatformAdmin
	}
	return target, nil
}

// ImpersonationStarted / ImpersonationEnded write the audit trail (auth_events)
// with the admin, the target user and the IP.
func (s *Service) ImpersonationStarted(ctx context.Context, actor Actor, target UserBrief) {
	s.log(ctx, auth.EventImpersonationStarted, actor, target)
}

func (s *Service) ImpersonationEnded(ctx context.Context, actor Actor, targetID string) {
	target, err := s.repo.GetUser(ctx, targetID)
	if err != nil {
		target = UserBrief{ID: targetID}
	}
	s.log(ctx, auth.EventImpersonationEnded, actor, target)
}

// log records an event whose user_id is the AFFECTED user, so it also shows in
// that user's own security log; the acting admin goes in the JSON metadata.
func (s *Service) log(ctx context.Context, ev auth.EventType, actor Actor, target UserBrief) {
	if s.audit == nil {
		return
	}
	meta, _ := json.Marshal(map[string]string{
		"admin_id":     actor.ID,
		"admin_email":  actor.Email,
		"target_id":    target.ID,
		"target_email": target.Email,
		"ip":           actor.IP,
	})
	_ = s.audit.Log(ctx, ev, target.ID, target.Email, actor.IP, string(meta))
}
