package onboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/seed"
	pwdcheck "github.com/Overrid3CL/opencarrito/internal/platform/password"
	"golang.org/x/crypto/bcrypt"
)

// Options configures tenant onboarding from CLI or scripts.
type Options struct {
	OrgName          string
	LegalName        string
	Slug             string
	IndustryCode     string
	AdminEmail       string
	AdminPassword    string
	AdminDisplayName string
	AdminOrgRole     string
	PlatformRole     string
	Modules          []string
	Migrate          bool
	SeedDemo         bool
	UpdatePassword   bool
}

// Result summarizes a successful onboarding run.
type Result struct {
	OrgID          string
	OrgName        string
	OrgSlug        string
	IndustryCode   string
	UserID         string
	UserEmail      string
	CreatedUser    bool
	CreatedOrg     bool
	EnabledModules []string
	SeededDemo     bool
}

// Run creates (or reuses) an admin user, organization, and optional demo data.
func Run(ctx context.Context, db *sql.DB, cfg config.Config, opts Options) (Result, error) {
	if err := validate(opts); err != nil {
		return Result{}, err
	}
	opts.AdminEmail = strings.ToLower(strings.TrimSpace(opts.AdminEmail))
	if opts.Migrate {
		if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
			return Result{}, fmt.Errorf("migrate: %w", err)
		}
	}

	authRepo, err := auth.OpenRepository(db)
	if err != nil {
		return Result{}, fmt.Errorf("auth: %w", err)
	}
	userID, createdUser, err := ensureAdminUser(ctx, authRepo, opts)
	if err != nil {
		return Result{}, err
	}

	orgRepo := organization.NewPostgresRepository(db)
	orgSvc := organization.NewService(orgRepo, cfg, mail.NewNoopMailer())

	org, createdOrg, err := ensureOrg(ctx, orgSvc, orgRepo, opts, userID)
	if err != nil {
		return Result{}, err
	}
	if opts.LegalName != "" {
		org, err = orgSvc.UpdateOrg(ctx, org.ID, organization.OrgUpdate{Name: org.Name, LegalName: opts.LegalName})
		if err != nil {
			return Result{}, err
		}
	}

	enabled, err := applyModules(ctx, orgSvc, org.ID, opts.Modules)
	if err != nil {
		return Result{}, err
	}

	seeded := false
	if opts.SeedDemo {
		if err := seed.TenantDemoData(ctx, db, org.ID, userID); err != nil {
			return Result{}, fmt.Errorf("seed demo: %w", err)
		}
		seeded = true
	}

	return Result{
		OrgID:          org.ID,
		OrgName:        org.Name,
		OrgSlug:        org.Slug,
		IndustryCode:   org.IndustryCode,
		UserID:         userID,
		UserEmail:      opts.AdminEmail,
		CreatedUser:    createdUser,
		CreatedOrg:     createdOrg,
		EnabledModules: enabled,
		SeededDemo:     seeded,
	}, nil
}

func validate(opts Options) error {
	if strings.TrimSpace(opts.OrgName) == "" {
		return errors.New("nombre de organización obligatorio (primer argumento posicional)")
	}
	if strings.TrimSpace(opts.Slug) == "" {
		return errors.New("--slug es obligatorio")
	}
	if strings.TrimSpace(opts.AdminEmail) == "" {
		return errors.New("--admin-email es obligatorio")
	}
	if strings.TrimSpace(opts.PlatformRole) != "" {
		if _, err := authctx.NormalizePlatformRole(opts.PlatformRole); err != nil {
			return err
		}
	}
	return nil
}

func ensureAdminUser(ctx context.Context, repo auth.Repository, opts Options) (id string, created bool, err error) {
	u, err := repo.FindByEmail(ctx, opts.AdminEmail)
	if err == nil {
		if opts.UpdatePassword && strings.TrimSpace(opts.AdminPassword) != "" {
			hash, herr := bcrypt.GenerateFromPassword([]byte(opts.AdminPassword), pwdcheck.Cost)
			if herr != nil {
				return "", false, herr
			}
			if err := repo.UpdatePassword(ctx, u.ID, string(hash)); err != nil {
				return "", false, err
			}
		}
		if name := strings.TrimSpace(opts.AdminDisplayName); name != "" {
			_ = repo.UpdateDisplayName(ctx, u.ID, name)
		}
		if err := applyPlatformRole(ctx, repo, u.ID, opts.PlatformRole); err != nil {
			return "", false, err
		}
		return u.ID, false, nil
	}
	if !errors.Is(err, auth.ErrNotFound) {
		return "", false, err
	}
	if strings.TrimSpace(opts.AdminPassword) == "" {
		return "", false, errors.New("usuario no existe: indica --admin-password")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(opts.AdminPassword), pwdcheck.Cost)
	if err != nil {
		return "", false, err
	}
	u, err = repo.Create(ctx, opts.AdminEmail, string(hash), true)
	if err != nil {
		return "", false, err
	}
	if name := strings.TrimSpace(opts.AdminDisplayName); name != "" {
		_ = repo.UpdateDisplayName(ctx, u.ID, name)
	}
	if err := applyPlatformRole(ctx, repo, u.ID, opts.PlatformRole); err != nil {
		return "", false, err
	}
	return u.ID, true, nil
}

// applyPlatformRole sets the GLOBAL platform role (users.role) ONLY when it was
// requested explicitly (--platform-role). The org-level role of the tenant admin
// (--admin-org-role, organization_members.role) never implies platform access:
// creating a tenant must not create a platform operator.
func applyPlatformRole(ctx context.Context, repo auth.Repository, userID, requested string) error {
	if strings.TrimSpace(requested) == "" {
		return nil
	}
	role, err := authctx.NormalizePlatformRole(requested)
	if err != nil {
		return err
	}
	if err := repo.SetRole(ctx, userID, role); err != nil {
		return fmt.Errorf("asignar rol de plataforma: %w", err)
	}
	return nil
}

func ensureOrg(ctx context.Context, svc *organization.Service, repo organization.Repository, opts Options, userID string) (organization.Organization, bool, error) {
	if existing, err := repo.GetOrgBySlug(ctx, opts.Slug); err == nil {
		return organization.Organization{}, false, fmt.Errorf("slug %q ya existe (org id %s)", opts.Slug, existing.ID)
	}
	org, err := svc.CreateOrgWithSlug(ctx, strings.TrimSpace(opts.OrgName), opts.Slug, opts.IndustryCode, userID)
	if err != nil {
		return organization.Organization{}, false, err
	}
	return org, true, nil
}


func applyModules(ctx context.Context, svc *organization.Service, orgID string, codes []string) ([]string, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	for _, code := range codes {
		if _, err := svc.SetModuleEnabled(ctx, orgID, code, true); err != nil {
			return nil, err
		}
	}
	org, err := svc.GetOrgByID(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return org.EnabledModules, nil
}

// ParseModulesFlag interprets --modules=all or a comma-separated list.
func ParseModulesFlag(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if strings.EqualFold(raw, "all") {
		return modules.AllOptionalCodes(), nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !modules.IsValid(p) {
			return nil, fmt.Errorf("módulo desconocido: %q", p)
		}
		out = append(out, p)
	}
	return out, nil
}
