package organization

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/Overrid3CL/opencarrito/internal/platform/audit"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/inertia"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/modules"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
)

//go:embed migrations/032_organizations.sql
var migration032 string

//go:embed migrations/033_organization_members.sql
var migration033 string

//go:embed migrations/034_organization_invitations.sql
var migration034 string

// Feature is the wired-up organization feature ready to mount on the router.
type Feature struct {
	Handler  *Handler
	Resolver orgctx.OrgResolver
	Service  *Service
	// Roles lee org_roles; su RoleGrants es el permission.GrantsReader del resolver de permisos.
	Roles RolesRepository
}

//go:embed migrations/079_orgs_currency.sql
var migration079 string

//go:embed migrations/080_tax_rates.sql
var migration080 string

//go:embed migrations/084_chile_default_tax.sql
var migration084 string

//go:embed migrations/085_doc_pdf_settings.sql
var migration085 string

//go:embed migrations/142_org_identity.sql
var migration142 string

//go:embed migrations/220_org_roles.sql
var migration220 string

//go:embed migrations/221_org_members_role_id.sql
var migration221 string

//go:embed migrations/222_org_roles_backfill.sql
var migration222 string

//go:embed migrations/223_org_roles_triggers.sql
var migration223 string

//go:embed migrations/235_org_industry_general.sql
var migration235 string

//go:embed migrations/242_drop_subscription_tables.sql
var migration242 string

//go:embed migrations/243_drop_chile_identity.sql
var migration243 string

func Migrations(db *sql.DB) []database.Migration {
	return []database.Migration{
		{Version: "032", Name: "organizations", SQL: migration032},
		{Version: "033", Name: "org_members", SQL: migration033},
		{Version: "034", Name: "org_invitations", SQL: migration034},
		{Version: "035", Name: "tasks_org_id", Apply: func(q database.ExecQuerier) error { return nil }},
		{Version: "036", Name: "notes_org_id", Apply: func(q database.ExecQuerier) error { return nil }},
		{Version: "037", Name: "tasks_org_id_index", Apply: func(q database.ExecQuerier) error { return nil }},
		{Version: "038", Name: "notes_org_id_index", Apply: func(q database.ExecQuerier) error { return nil }},
		{Version: "039", Name: "orgs_industry_code", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "organizations", "industry_code", "TEXT NOT NULL DEFAULT 'default'")
		}},
		{Version: "063", Name: "drop_tasks_notes", SQL: `DROP TABLE IF EXISTS notes; DROP TABLE IF EXISTS tasks;`},
		{Version: "064", Name: "orgs_legal_name", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "organizations", "legal_name", "TEXT NOT NULL DEFAULT ''")
		}},
		{Version: "073", Name: "orgs_enabled_modules", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "organizations", "enabled_modules", "JSONB NOT NULL DEFAULT '[]'")
		}},
		{Version: "079", Name: "orgs_currency", SQL: migration079},
		{Version: "098", Name: "orgs_module_settings", Apply: func(q database.ExecQuerier) error {
			return database.AddColumnIfNotExists(q, "organizations", "module_settings", "JSONB NOT NULL DEFAULT '{}'")
		}},
		// RBAC por organización (roles de sistema + personalizados).
		{Version: "220", Name: "org_roles", SQL: migration220},
		{Version: "221", Name: "org_members_role_id", SQL: migration221},
		{Version: "222", Name: "org_roles_backfill", SQL: migration222},
		{Version: "223", Name: "org_roles_triggers", SQL: migration223},
		// Rubro por defecto 'default' -> 'general' (internal/platform/industry).
		{Version: "235", Name: "org_industry_general", SQL: migration235},
		{Version: "242", Name: "drop_subscription_tables", SQL: migration242},
		// Date columns were TEXT (RFC3339) in older databases; convert to TIMESTAMPTZ.
		// No-op on databases created with the TIMESTAMPTZ definitions above.
		{Version: "161", Name: "organization_timestamptz", Apply: func(q database.ExecQuerier) error {
			return database.ConvertTextColumns(q, database.ConvertToTimestamptz, map[string][]string{
				"organizations":            {"created_at", "updated_at"},
				"organization_members":     {"created_at"},
				"organization_invitations": {"expires_at", "accepted_at", "created_at"},
			})
		}},
	}
}

// PostClientMigrations returns org migrations that depend on the clients schema
// (tax_rates alters client_locations). Apply after client.Migrations() in migrateall.
func PostClientMigrations(_ *sql.DB) []database.Migration {
	return []database.Migration{
		{Version: "080", Name: "tax_rates", SQL: migration080},
		{Version: "084", Name: "chile_default_tax", SQL: migration084},
		{Version: "085", Name: "doc_pdf_settings", SQL: migration085},
		{Version: "142", Name: "org_identity", SQL: migration142},
		{Version: "243", Name: "drop_chile_identity", SQL: migration243},
		{Version: "162", Name: "organization_post_client_timestamptz", Apply: func(q database.ExecQuerier) error {
			return database.ConvertTextColumns(q, database.ConvertToTimestamptz, map[string][]string{
				"tax_rates":        {"created_at", "updated_at"},
				"doc_pdf_settings": {"updated_at"},
			})
		}},
	}
}

// FeatureOptions wires optional dependencies for the organization feature.
type FeatureOptions struct {
	LogoStore *OrgLogoStore
}

func New(db *sql.DB, cfg config.Config, mailer mail.Mailer, deps HandlerDeps, opts FeatureOptions) (*Feature, error) {
	if mailer == nil {
		mailer = mail.NewNoopMailer()
	}
	if err := database.RunMigrations(db, Migrations(db)); err != nil {
		return nil, err
	}
	repo := NewPostgresRepository(db)
	svc := NewServiceWithLogoStore(repo, cfg, mailer, opts.LogoStore)
	svc.SetAudit(audit.NewRecorder(db))
	if rr, ok := repo.(RolesRepository); ok {
		svc.SetRoles(rr)
	}
	h := NewHandler(svc, cfg, deps)
	rolesRepo, _ := repo.(RolesRepository)
	return &Feature{Handler: h, Resolver: repo, Service: svc, Roles: rolesRepo}, nil
}

// EnabledModulesForOrg implements middleware.OrgModulesReader.
// System-disabled modules are filtered out regardless of what is stored in the DB.
func (f *Feature) EnabledModulesForOrg(ctx context.Context, orgID string) ([]string, error) {
	org, err := f.Service.GetOrgByID(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := org.EnabledModules[:0:0]
	for _, code := range org.EnabledModules {
		if !modules.IsDisabled(code) {
			out = append(out, code)
		}
	}
	return out, nil
}

// ModuleFlagEnabled reports whether a module flag is enabled for the org.
func (f *Feature) ModuleFlagEnabled(ctx context.Context, orgID, module, flag string) (bool, error) {
	return f.Service.ModuleFlagEnabled(ctx, orgID, module, flag)
}

// ListOrgsForNav implements inertia.NavOrgLister for sidebar enrichment.
func (f *Feature) ListOrgsForNav(ctx context.Context, userID string) ([]inertia.OrgNavItem, error) {
	orgs, err := f.Service.ListOrgsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	items := make([]inertia.OrgNavItem, len(orgs))
	for i, o := range orgs {
		items[i] = inertia.OrgNavItem{ID: o.ID, Name: o.Name, Slug: o.Slug}
	}
	return items, nil
}
