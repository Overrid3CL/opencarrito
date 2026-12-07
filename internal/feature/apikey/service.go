package apikey

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

const (
	maxNameLen = 80
	// lastUsedRefresh is the minimum interval between last_used_at writes of the
	// same key, so authenticated traffic does not turn into one UPDATE per request.
	lastUsedRefresh = time.Minute
)

// Service issues, lists, revokes and authenticates API keys.
//
// Management methods (Create/List/Revoke) act on the active organization taken
// from the session context and require an owner or admin of it; the HTTP routes
// enforce the same rule, this is defense in depth. Authenticate is the
// credential lookup used by the API middleware.
//
// The audit registry can hook into Create and Revoke: both return the affected
// Key (id, name, prefix, scope, org) and the caller context carries the actor.
type Service struct {
	repo Repository
	now  func() time.Time

	mu      sync.Mutex
	touched map[string]time.Time

	audit *audit.Recorder
}

// SetAudit enciende el registro de auditoría (audit_log) de creación y revocación.
func (s *Service) SetAudit(a *audit.Recorder) { s.audit = a }

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now, touched: map[string]time.Time{}}
}

// SetClock overrides the clock (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

func requireManager(ctx context.Context) (scope.Scope, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return scope.Scope{}, err
	}
	// A key never manages keys; people need the apikey.manage permission.
	if sc.APIKeyID != "" || !permission.Can(ctx, PermManage) {
		return scope.Scope{}, ErrForbidden
	}
	return sc, nil
}

// Create issues a new key for the active organization. The plaintext is only
// available in the returned value.
func (s *Service) Create(ctx context.Context, in CreateInput) (CreatedKey, error) {
	sc, err := requireManager(ctx)
	if err != nil {
		return CreatedKey{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLen {
		return CreatedKey{}, ErrInvalidName
	}
	if !ValidScope(in.Scope) {
		return CreatedKey{}, ErrInvalidScope
	}
	now := s.now().UTC()
	var expires *time.Time
	if in.ExpiresAt != nil {
		if !in.ExpiresAt.After(now) {
			return CreatedKey{}, ErrInvalidExpiry
		}
		e := in.ExpiresAt.UTC()
		expires = &e
	}
	plaintext, prefix, hash, err := GenerateKey()
	if err != nil {
		return CreatedKey{}, err
	}
	k := Key{
		ID: uuid.NewString(), OrgID: sc.OrgID, Name: name, Prefix: prefix, Scope: in.Scope,
		CreatedBy: sc.UserID, CreatedAt: now, ExpiresAt: expires,
	}
	if err := s.repo.Create(ctx, k, hash); err != nil {
		return CreatedKey{}, err
	}
	// Nunca se registra el texto de la clave ni su hash: solo nombre, prefijo y alcance.
	s.audit.Record(ctx, audit.Entry{OrgID: sc.OrgID, Action: audit.ActionAPIKeyCreated,
		EntityType: audit.EntityAPIKey, EntityID: k.ID,
		Metadata: map[string]any{"name": k.Name, "prefix": k.Prefix, "scope": k.Scope}})
	return CreatedKey{Key: k, Plaintext: plaintext}, nil
}

// List returns the organization's keys, newest first (revoked and expired included).
func (s *Service) List(ctx context.Context) ([]Key, error) {
	sc, err := requireManager(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, sc)
}

// Revoke disables a key of the active organization. Revoking twice is a no-op.
func (s *Service) Revoke(ctx context.Context, id string) error {
	sc, err := requireManager(ctx)
	if err != nil {
		return err
	}
	if err := s.repo.Revoke(ctx, sc, id, s.now()); err != nil {
		return err
	}
	if s.audit != nil {
		meta := map[string]any{}
		if keys, err := s.repo.List(ctx, sc); err == nil {
			for _, k := range keys {
				if k.ID == id {
					meta["name"], meta["prefix"] = k.Name, k.Prefix
				}
			}
		}
		s.audit.Record(ctx, audit.Entry{OrgID: sc.OrgID, Action: audit.ActionAPIKeyRevoked,
			EntityType: audit.EntityAPIKey, EntityID: id, Metadata: meta})
	}
	return nil
}

// Authenticate resolves a raw key to its principal. It returns ErrInvalidKey for
// unknown keys, ErrKeyRevoked / ErrKeyExpired for dead ones, and ErrKeyRevoked
// as well when the creator is no longer an owner/admin of the organization (a
// key never outlives the authority of the person who issued it).
func (s *Service) Authenticate(ctx context.Context, raw string) (Principal, error) {
	if !LooksLikeKey(raw) {
		return Principal{}, ErrInvalidKey
	}
	hash := HashKey(raw)
	k, stored, org, creatorActive, err := s.repo.FindByHash(ctx, hash)
	if err != nil {
		return Principal{}, err
	}
	if !hashesEqual(stored, hash) {
		return Principal{}, ErrInvalidKey
	}
	now := s.now().UTC()
	switch k.StatusAt(now) {
	case StatusRevoked:
		return Principal{}, ErrKeyRevoked
	case StatusExpired:
		return Principal{}, ErrKeyExpired
	}
	if !creatorActive {
		return Principal{}, ErrKeyRevoked
	}
	s.touch(ctx, k.ID, now)
	return Principal{
		KeyID: k.ID, Name: k.Name, Prefix: k.Prefix, Scope: k.Scope,
		OrgID: org.ID, OrgName: org.Name, OrgSlug: org.Slug,
		ActorUserID: k.CreatedBy, ExpiresAt: k.ExpiresAt,
	}, nil
}

// touch records last_used_at at most once per lastUsedRefresh per key (in memory
// per process, and again in SQL across replicas).
func (s *Service) touch(ctx context.Context, id string, now time.Time) {
	s.mu.Lock()
	if last, ok := s.touched[id]; ok && now.Sub(last) < lastUsedRefresh {
		s.mu.Unlock()
		return
	}
	s.touched[id] = now
	s.mu.Unlock()
	if err := s.repo.TouchLastUsed(context.WithoutCancel(ctx), id, now, lastUsedRefresh); err != nil {
		slog.Warn("api key: update last_used_at", "err", err, "key", id)
	}
}

// IsAuthError reports whether err is one of the authentication failures.
func IsAuthError(err error) bool {
	return errors.Is(err, ErrInvalidKey) || errors.Is(err, ErrKeyRevoked) || errors.Is(err, ErrKeyExpired)
}
