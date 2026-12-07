package publiclink

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/permission"
	plink "github.com/Overrid3CL/opencarrito/internal/platform/publiclink"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
	"github.com/google/uuid"
)

// MaxActivePerResource caps the live links of one resource so a runaway client
// (or a script holding a session) cannot mint thousands of credentials.
const MaxActivePerResource = 20

// ErrDuplicateResolver is returned when two resolvers claim the same type.
var ErrDuplicateResolver = errors.New("publiclink: duplicate resolver")

// Options are the Service dependencies that are not the repository.
type Options struct {
	// BaseURL is APP_BASE_URL: the origin of the links handed to creators.
	BaseURL string
	// MaxDays is PUBLIC_LINK_MAX_DAYS, the longest lifetime a creator can pick.
	MaxDays int
	// Audit is optional.
	Audit *audit.Recorder
}

// Service creates, lists, revokes and resolves public links.
//
// Management methods (Create/List/Revoke) act on the active organization taken
// from the session context and require the publiclink.manage permission (the
// HTTP routes enforce the same key; this is defense in depth). Resolve is the
// public, unauthenticated path: it derives the organization from the link.
type Service struct {
	repo Repository
	now  func() time.Time
	opts Options

	mu        sync.RWMutex
	resolvers map[string]Resolver
	order     []string
}

func NewService(repo Repository, opts Options) *Service {
	if opts.MaxDays < 1 {
		opts.MaxDays = 30
	}
	return &Service{repo: repo, now: time.Now, opts: opts, resolvers: map[string]Resolver{}}
}

// SetClock overrides the clock (tests).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// SetAudit enables the audit_log entries of create and revoke.
func (s *Service) SetAudit(a *audit.Recorder) { s.opts.Audit = a }

// RegisterResolver adds the resolver of one resource type.
func (s *Service) RegisterResolver(r Resolver) error {
	if r == nil || strings.TrimSpace(r.Type()) == "" {
		return errors.New("publiclink: resolver without a type")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, dup := s.resolvers[r.Type()]; dup {
		return fmt.Errorf("%w: %q", ErrDuplicateResolver, r.Type())
	}
	s.resolvers[r.Type()] = r
	s.order = append(s.order, r.Type())
	return nil
}

// MustRegisterResolver is RegisterResolver for startup wiring: a duplicate type
// is a programming error.
func (s *Service) MustRegisterResolver(r Resolver) {
	if err := s.RegisterResolver(r); err != nil {
		panic(err)
	}
}

func (s *Service) resolver(resourceType string) (Resolver, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.resolvers[resourceType]
	return r, ok
}

// MaxDays is the effective maximum lifetime, for the UI.
func (s *Service) MaxDays() int { return s.opts.MaxDays }

func requireManager(ctx context.Context) (scope.Scope, error) {
	sc, err := scope.RequireOrg(ctx)
	if err != nil {
		return scope.Scope{}, err
	}
	// An API key never manages links; people need the publiclink.manage key.
	if sc.APIKeyID != "" || !permission.Can(ctx, PermManage) {
		return scope.Scope{}, ErrForbidden
	}
	return sc, nil
}

// Create issues a link for a resource of the active organization. The raw token
// and URL are only available in the returned value.
func (s *Service) Create(ctx context.Context, in CreateInput) (CreatedLink, error) {
	sc, err := requireManager(ctx)
	if err != nil {
		return CreatedLink{}, err
	}
	res, ok := s.resolver(in.ResourceType)
	if !ok {
		return CreatedLink{}, ErrUnknownResourceType
	}
	resourceID := strings.TrimSpace(in.ResourceID)
	if resourceID == "" {
		return CreatedLink{}, ErrNotFound
	}
	ttl, err := ParseDuration(in.Duration, s.opts.MaxDays)
	if err != nil {
		return CreatedLink{}, err
	}
	// A resource of another organization answers exactly like a missing one.
	label, err := res.Lookup(ctx, sc, resourceID)
	if err != nil {
		return CreatedLink{}, err
	}
	now := s.now().UTC()
	n, err := s.repo.CountActive(ctx, sc, in.ResourceType, resourceID, now)
	if err != nil {
		return CreatedLink{}, err
	}
	if n >= MaxActivePerResource {
		return CreatedLink{}, ErrTooManyLinks
	}
	raw, hash, err := plink.Mint()
	if err != nil {
		return CreatedLink{}, err
	}
	l := Link{
		ID: uuid.NewString(), OrgID: sc.OrgID, ResourceType: in.ResourceType, ResourceID: resourceID,
		CreatedBy: sc.UserID, CreatedAt: now, ExpiresAt: now.Add(ttl),
	}
	if err := s.repo.Create(ctx, l, hash); err != nil {
		return CreatedLink{}, err
	}
	// Never the token nor its hash: only what identifies the resource and the expiry.
	s.opts.Audit.Record(ctx, audit.Entry{OrgID: sc.OrgID, Action: audit.ActionPublicLinkCreated,
		EntityType: audit.EntityPublicLink, EntityID: l.ID,
		Metadata: map[string]any{
			"label": label, "resource_type": l.ResourceType, "resource_id": l.ResourceID,
			"expires_at": l.ExpiresAt.Format(time.RFC3339),
		}})
	return CreatedLink{Link: l, Token: raw, URL: plink.URL(s.opts.BaseURL, raw)}, nil
}

// ListForResource returns the live links of one resource of the active
// organization, newest first. Revoked and expired links are not returned.
func (s *Service) ListForResource(ctx context.Context, resourceType, resourceID string) ([]Link, error) {
	sc, err := requireManager(ctx)
	if err != nil {
		return nil, err
	}
	if _, ok := s.resolver(resourceType); !ok {
		return nil, ErrUnknownResourceType
	}
	return s.repo.ListActive(ctx, sc, resourceType, strings.TrimSpace(resourceID), s.now().UTC())
}

// Revoke disables a link of the active organization. Revoking twice is a no-op
// (and is audited once).
func (s *Service) Revoke(ctx context.Context, id string) error {
	sc, err := requireManager(ctx)
	if err != nil {
		return err
	}
	l, changed, err := s.repo.Revoke(ctx, sc, id, s.now())
	if err != nil {
		return err
	}
	if changed {
		s.opts.Audit.Record(ctx, audit.Entry{OrgID: sc.OrgID, Action: audit.ActionPublicLinkRevoked,
			EntityType: audit.EntityPublicLink, EntityID: id,
			Metadata: map[string]any{"resource_type": l.ResourceType, "resource_id": l.ResourceID}})
	}
	return nil
}

// Resolve is the public path: it turns a raw token into the page of its
// resource. Every dead link — malformed, unknown, expired, revoked, with no
// registered resolver or whose resource is gone —
// returns ErrUnavailable and nothing else, so the caller can answer them all
// identically. Infrastructure failures are returned as-is (they say nothing
// about the token).
func (s *Service) Resolve(ctx context.Context, rawToken string) (Page, error) {
	if !plink.LooksLikeToken(rawToken) {
		return Page{}, ErrUnavailable
	}
	hash := plink.Hash(rawToken)
	l, stored, orgName, err := s.repo.FindByHash(ctx, hash)
	if errors.Is(err, ErrNotFound) {
		return Page{}, ErrUnavailable
	}
	if err != nil {
		return Page{}, err
	}
	if !plink.HashEqual(stored, hash) {
		return Page{}, ErrUnavailable
	}
	now := s.now()
	if !plink.Active(l.RevokedAt, l.ExpiresAt, now) {
		return Page{}, ErrUnavailable
	}
	res, ok := s.resolver(l.ResourceType)
	if !ok {
		slog.WarnContext(ctx, "public link with no registered resolver", "resource_type", l.ResourceType)
		return Page{}, ErrUnavailable
	}
	page, err := res.Render(ctx, l)
	if errors.Is(err, ErrResourceUnavailable) {
		return Page{}, ErrUnavailable
	}
	if err != nil {
		return Page{}, err
	}
	if err := s.repo.Touch(ctx, l.ID, now); err != nil {
		// Usage stats are best effort: never fail the visitor over them.
		slog.WarnContext(ctx, "public link touch failed", "err", err)
	}
	if page.Props == nil {
		page.Props = map[string]any{}
	}
	page.Props["publicLink"] = map[string]any{
		"organizationName": orgName,
		"expiresAt":        l.ExpiresAt.UTC().Format(time.RFC3339),
	}
	return page, nil
}
