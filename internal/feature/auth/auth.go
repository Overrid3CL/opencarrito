package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/session"
)

type Feature struct {
	Handler  *Handler
	Store    *session.Store
	Resolver authctx.Resolver
	Svc      *Service
}

// Options wires the auth feature without a large constructor parameter list.
type Options struct {
	Config        config.Config
	Mailer        mail.Mailer
	Sessions      *session.Store
	Audit         AuditLogger
	Export        UserDataExport
	AvatarStore   *AvatarStore
	PostLoginHook func(w http.ResponseWriter, r *http.Request, userID string)
}

func New(db *sql.DB, opts Options) (*Feature, error) {
	cfg := opts.Config
	if opts.Mailer == nil {
		opts.Mailer = mail.NewNoopMailer()
	}
	repo, err := OpenRepository(db)
	if err != nil {
		return nil, err
	}
	if err := seedDemoUser(context.Background(), repo, cfg); err != nil {
		return nil, fmt.Errorf("seed user: %w", err)
	}
	audit := opts.Audit
	if audit == nil {
		audit = NewPostgresAuditLogger(db)
	}
	svc := NewServiceWithAvatar(repo, nil, audit, opts.Mailer, cfg, opts.AvatarStore)
	sess := opts.Sessions
	if sess == nil {
		sess = session.NewStore(cfg, session.NewCachedBackend(repo.Sessions()))
	}
	resolver := NewCachedResolver(NewUserResolver(svc))
	
	// Create WorkOS authenticator
	workosAuth := NewWorkOSAuthenticator(cfg.WorkOS, repo, cfg.CookiesSecure())

	handler := NewHandler(svc, sess, cfg, audit, opts.Export, workosAuth)
	workosAuth.SetSessionHooks(handler.establishSession, sess.Clear)
	handler.postLoginHook = opts.PostLoginHook
	handler.invalidateUser = resolver.InvalidateUser
	return &Feature{
		Handler:  handler,
		Store:    sess,
		Resolver: resolver,
		Svc:      svc,
	}, nil
}

func seedDemoUser(ctx context.Context, repo *PostgresRepository, cfg config.Config) error {
	// WorkOS handles authentication - seed user must be created in WorkOS dashboard
	// This function is kept as a placeholder for compatibility
	if cfg.IsProduction() {
		return nil
	}
	email := strings.ToLower(strings.TrimSpace(cfg.Auth.SeedUserEmail))
	if email == "" {
		return nil
	}
	
	// Check if user exists, but don't create with password (WorkOS will handle this)
	existingUser, err := repo.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if err == nil {
		// User exists - set role if needed
		role, err := authctx.NormalizePlatformRole(cfg.Auth.SeedUserRole)
		if err != nil {
			log.Printf("seed user: SEED_USER_ROLE ignored: %v", err)
			return nil
		}
		if role != RoleUser {
			if err := repo.SetRole(ctx, existingUser.ID, role); err != nil {
				return err
			}
		}
	}
	return nil
}
