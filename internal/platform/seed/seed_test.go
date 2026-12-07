package seed

import (
	"context"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
)

func seedTestConfig(base config.Config) config.Config {
	return config.Config{
		AppEnv:   "development",
		Database: base.Database,
		Auth: config.AuthConfig{
			SeedUserEmail: "demo@opencarrito.local",
			SeedUserRole:  "admin",
		},
	}
}

func TestRun_IdempotentDemoData(t *testing.T) {
	cfg := config.Load()
	db, err := database.Open(cfg.Database)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	seedCfg := seedTestConfig(cfg)
	ctx := context.Background()
	if _, err := Run(ctx, db, Options{Config: seedCfg}); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	// Running twice must be idempotent (no duplicate users/orgs/clients).
	if _, err := Run(ctx, db, Options{Config: seedCfg}); err != nil {
		t.Fatalf("second seed: %v", err)
	}

	var users, clients int
	var userRole, orgLegal, memberRole string

	if err := db.QueryRowContext(ctx,
		`SELECT role FROM users WHERE LOWER(email) = LOWER($1)`, seedCfg.Auth.SeedUserEmail).Scan(&userRole); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM users WHERE LOWER(email) = LOWER($1)`, seedCfg.Auth.SeedUserEmail).Scan(&users); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(legal_name,'') FROM organizations WHERE slug = 'demo'`).Scan(&orgLegal); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT om.role FROM organization_members om
		 JOIN organizations o ON o.id = om.organization_id
		 JOIN users u ON u.id = om.user_id
		 WHERE o.slug = 'demo' AND LOWER(u.email) = LOWER($1)`, seedCfg.Auth.SeedUserEmail).Scan(&memberRole); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM clients c JOIN organizations o ON o.id = c.org_id WHERE o.slug = 'demo'`).Scan(&clients); err != nil {
		t.Fatal(err)
	}

	if users != 1 {
		t.Fatalf("users: got %d", users)
	}
	if clients != 3 {
		t.Fatalf("clients: got %d", clients)
	}
	if userRole != "admin" {
		t.Fatalf("user role: got %q want admin", userRole)
	}
	if memberRole != "owner" {
		t.Fatalf("org member role: got %q want owner", memberRole)
	}
	if orgLegal == "" {
		t.Fatal("expected demo org legal_name")
	}
}

func TestRun_ResetKeepsUserClearsClients(t *testing.T) {
	cfg := config.Load()
	db, err := database.Open(cfg.Database)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	seedCfg := seedTestConfig(cfg)
	ctx := context.Background()
	if _, err := Run(ctx, db, Options{Config: seedCfg}); err != nil {
		t.Fatal(err)
	}
	// Reset clears demo data then re-seeds; the demo user must survive.
	if _, err := Run(ctx, db, Options{Reset: true, Config: seedCfg}); err != nil {
		t.Fatal(err)
	}

	var demoUsers, clients int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM users WHERE LOWER(email) = LOWER($1)`, seedCfg.Auth.SeedUserEmail,
	).Scan(&demoUsers); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM clients c JOIN organizations o ON o.id = c.org_id WHERE o.slug = 'demo'`).Scan(&clients); err != nil {
		t.Fatal(err)
	}

	if demoUsers != 1 {
		t.Fatalf("reset must not delete demo user, got %d", demoUsers)
	}
	if clients != 3 {
		t.Fatalf("after reset+seed expected 3 clients; got %d", clients)
	}
}

func TestDemoUserRole_IsOptInAndNeverAdminInProduction(t *testing.T) {
	cases := []struct {
		name, env, role, want string
	}{
		{"unset means no platform access", "development", "", "user"},
		{"explicit admin in development", "development", "admin", "admin"},
		{"typo does not grant", "development", "adm1n", "user"},
		{"production never admin", "production", "admin", "user"},
	}
	for _, tc := range cases {
		cfg := config.Config{AppEnv: tc.env, Auth: config.AuthConfig{SeedUserRole: tc.role}}
		if got := demoUserRole(cfg); got != tc.want {
			t.Errorf("%s: demoUserRole = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestRun_DemoOrgIndustry(t *testing.T) {
	cfg := config.Load()
	db, err := database.Open(cfg.Database)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()
	ctx := context.Background()
	seedCfg := seedTestConfig(cfg)

	industryOf := func() string {
		var code string
		if err := db.QueryRowContext(ctx, `SELECT industry_code FROM organizations WHERE slug = 'demo'`).Scan(&code); err != nil {
			t.Fatal(err)
		}
		return code
	}
	// Leave the demo organization as the other tests expect it (general).
	t.Cleanup(func() { _, _ = Run(ctx, db, Options{Config: seedCfg}) })

	if _, err := Run(ctx, db, Options{Config: seedCfg, IndustryCode: "taller_barcos"}); err == nil {
		t.Fatal("an unregistered industry must be rejected")
	}

	res, err := Run(ctx, db, Options{Config: seedCfg, IndustryCode: "salud"})
	if err != nil {
		t.Fatalf("seed salud: %v", err)
	}
	if res.IndustryCode != "salud" || industryOf() != "salud" {
		t.Fatalf("result=%q stored=%q, want salud", res.IndustryCode, industryOf())
	}

	// Default: general (the seed re-syncs the demo org on every run).
	res, err = Run(ctx, db, Options{Config: seedCfg})
	if err != nil {
		t.Fatalf("seed default: %v", err)
	}
	if res.IndustryCode != "general" || industryOf() != "general" {
		t.Fatalf("result=%q stored=%q, want general", res.IndustryCode, industryOf())
	}
}
