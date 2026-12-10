package seed

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/google/uuid"
)

const (
	demoOrgSlug      = "demo"
	demoOrgName      = "Demo Organization"
	demoOrgLegalName = "Climatización Demo Organization SpA"
	demoUserDisplay  = "Usuario Demo"
)

type Options struct {
	Reset bool
	// WipeAll elimina TODOS los tenants (organizaciones) y usuarios antes de
	// sembrar, dejando únicamente la organización demo. Es destructivo e
	// independiente de Reset (que solo limpia datos del demo).
	WipeAll bool
	// AllowProduction permite ejecutar el seed demo cuando APP_ENV=production.
	// Por defecto el seed se rechaza en producción para no crear un usuario
	// admin con contraseña conocida (SEED-01).
	AllowProduction bool
	// IndustryCode es el rubro de la organización demo (internal/platform/industry);
	// vacío = industry.Default. Probar "salud" muestra "Pacientes" en toda la app.
	IndustryCode string
	Config       config.Config
}

// Result summarizes what the demo seed provides (for CLI output).
type Result struct {
	UserEmail      string
	OrgName        string
	OrgSlug        string
	IndustryCode   string
	EnabledModules []string
}

// Run applies migrations and ensures the demo user and organization.
// Reset is kept for CLI compatibility; after f1a-11 it is a no-op because the
// sample client seed was removed (users are never removed).
func Run(ctx context.Context, db *sql.DB, opts Options) (Result, error) {
	cfg := opts.Config
	if cfg.AppEnv == "" {
		cfg = config.Load()
	}

	// The demo seed creates an admin with a well-known password and verified
	// email. Refuse to run in production unless explicitly allowed (SEED-01).
	if cfg.IsProduction() && !opts.AllowProduction {
		return Result{}, fmt.Errorf("seed: demo seeding is disabled in production (APP_ENV=production); set AllowProduction to override")
	}

	industryCode := strings.TrimSpace(opts.IndustryCode)
	if industryCode == "" {
		industryCode = industry.Default
	}
	if !industry.Valid(industryCode) {
		return Result{}, fmt.Errorf("seed: rubro desconocido %q; los válidos son: %s", industryCode, strings.Join(industry.Codes(), ", "))
	}

	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		return Result{}, fmt.Errorf("migrations: %w", err)
	}

	if opts.WipeAll {
		if err := wipeAllTenants(ctx, db); err != nil {
			return Result{}, err
		}
	}

	userID, err := ensureDemoUser(ctx, db, cfg)
	if err != nil {
		return Result{}, err
	}

	orgID, err := ensureDemoOrg(ctx, db, userID, industryCode)
	if err != nil {
		return Result{}, err
	}

	_ = userID
	_ = opts.Reset // la siembra de clientes de ejemplo se retiró en f1a-11; Reset queda como no-op.
	customerEmail := strings.ToLower(strings.TrimSpace(cfg.Auth.SeedUserEmail))

	enabledModules, err := ensureDemoModules(ctx, db, orgID)
	if err != nil {
		return Result{}, err
	}

	return Result{
		UserEmail:      customerEmail,
		OrgName:        demoOrgName,
		OrgSlug:        demoOrgSlug,
		IndustryCode:   industryCode,
		EnabledModules: enabledModules,
	}, nil
}

// TenantDemoData is kept for callers that previously seeded demo clients.
// After f1a-11 it is a no-op: the seed only ensures user and organization.
func TenantDemoData(ctx context.Context, db *sql.DB, orgID, userID string) error {
	_, _, _ = ctx, db, orgID
	_ = userID
	return nil
}

// wipeAllTenants elimina TODOS los tenants y usuarios. Usa TRUNCATE ... CASCADE
// sobre organizations y users: PostgreSQL trunca en cascada toda tabla que las
// referencie (members, clients, sessions, etc.) sin importar el orden de los
// FK RESTRICT. schema_migrations no referencia estas tablas y se preserva.
func wipeAllTenants(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `TRUNCATE TABLE organizations, users RESTART IDENTITY CASCADE`); err != nil {
		return fmt.Errorf("wipe all tenants: %w", err)
	}
	return nil
}

// demoUserRole is the PLATFORM role of the demo user: "user" unless
// SEED_USER_ROLE=admin is set explicitly (development convenience for the
// /admin panel). It is never admin in production, even with AllowProduction,
// because the demo password is well known.
func demoUserRole(cfg config.Config) string {
	if cfg.IsProduction() {
		return auth.RoleUser
	}
	role, err := authctx.NormalizePlatformRole(cfg.Auth.SeedUserRole)
	if err != nil {
		return auth.RoleUser
	}
	return role
}

func ensureDemoUser(ctx context.Context, db *sql.DB, cfg config.Config) (string, error) {
	email := strings.ToLower(strings.TrimSpace(cfg.Auth.SeedUserEmail))
	role := demoUserRole(cfg)
	var id string
	err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE LOWER(email) = LOWER($1)`, email).Scan(&id)
	if err == nil {
		// WorkOS handles authentication - no password needed
		hash := []byte{}
		if _, err := db.ExecContext(ctx,
			`UPDATE users SET password_hash = $1, role = $2, display_name = $3, email_verified_at = COALESCE(email_verified_at, $4) WHERE id = $5`,
			string(hash), role, demoUserDisplay, time.Now().UTC(), id,
		); err != nil {
			return "", fmt.Errorf("sync demo user: %w", err)
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", fmt.Errorf("find demo user: %w", err)
	}

	// WorkOS handles authentication - no password needed
	hash := []byte{}
	id = uuid.NewString()
	now := time.Now().UTC()
	_, err = db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, created_at, email_verified_at, role, display_name, workos_user_id) VALUES ($1, $2, $3, $4, $5, $6, $7, NULL)`,
		id, email, string(hash), now, now, role, demoUserDisplay,
	)
	if err != nil {
		return "", fmt.Errorf("create demo user: %w", err)
	}
	return id, nil
}

func ensureDemoOrg(ctx context.Context, db *sql.DB, userID, industryCode string) (string, error) {
	var orgID string
	err := db.QueryRowContext(ctx, `SELECT id FROM organizations WHERE slug = $1`, demoOrgSlug).Scan(&orgID)
	if err == nil {
		now := time.Now().UTC()
		if _, err := db.ExecContext(ctx,
			`UPDATE organizations SET name = $2, legal_name = $3, industry_code = $4, updated_at = $5 WHERE id = $1`,
			orgID, demoOrgName, demoOrgLegalName, industryCode, now,
		); err != nil {
			return "", fmt.Errorf("sync demo org: %w", err)
		}
		if err := ensureDemoOrgMember(ctx, db, orgID, userID, now); err != nil {
			return "", err
		}
		return orgID, nil
	}
	if err != sql.ErrNoRows {
		return "", fmt.Errorf("find demo org: %w", err)
	}

	orgID = uuid.NewString()
	now := time.Now().UTC()
	_, err = db.ExecContext(ctx,
		`INSERT INTO organizations (id, name, slug, legal_name, industry_code, created_by, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $7)`,
		orgID, demoOrgName, demoOrgSlug, demoOrgLegalName, industryCode, userID, now,
	)
	if err != nil {
		return "", fmt.Errorf("create demo org: %w", err)
	}
	if err := ensureDemoOrgMember(ctx, db, orgID, userID, now); err != nil {
		return "", err
	}
	return orgID, nil
}

func ensureDemoModules(ctx context.Context, db *sql.DB, orgID string) ([]string, error) {
	desired := demoOptionalModules()
	var raw string
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(enabled_modules::text, '[]') FROM organizations WHERE id = $1`, orgID,
	).Scan(&raw); err != nil {
		return nil, fmt.Errorf("read enabled modules: %w", err)
	}
	current := parseModulesJSON(raw)
	merged := mergeModules(current, desired)
	encoded, err := json.Marshal(merged)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if _, err := db.ExecContext(ctx,
		`UPDATE organizations SET enabled_modules = $2::jsonb, updated_at = $3 WHERE id = $1`,
		orgID, string(encoded), now,
	); err != nil {
		return nil, fmt.Errorf("sync enabled modules: %w", err)
	}
	return merged, nil
}

func parseModulesJSON(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

func mergeModules(current, desired []string) []string {
	seen := make(map[string]struct{}, len(current)+len(desired))
	out := make([]string, 0, len(current)+len(desired))
	for _, code := range current {
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	for _, code := range desired {
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	return out
}

func ensureDemoOrgMember(ctx context.Context, db *sql.DB, orgID, userID string, now time.Time) error {
	memberID := uuid.NewString()
	_, err := db.ExecContext(ctx,
		`INSERT INTO organization_members (id, organization_id, user_id, role, created_at)
		 VALUES ($1, $2, $3, 'owner', $4)
		 ON CONFLICT (organization_id, user_id) DO UPDATE SET role = 'owner'`,
		memberID, orgID, userID, now,
	)
	if err != nil {
		return fmt.Errorf("ensure demo org member: %w", err)
	}
	return nil
}
