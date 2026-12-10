package shopdemo

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/feature/apikey"
	"github.com/Overrid3CL/opencarrito/internal/feature/auth"
	"github.com/Overrid3CL/opencarrito/internal/feature/organization"
	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/authctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/mail"
	"github.com/Overrid3CL/opencarrito/internal/platform/orgctx"
	"github.com/Overrid3CL/opencarrito/internal/platform/scope"
)

const (
	demoEmail   = "demo@opencarrito.test"
	demoOrgName = "Tienda Demo"
	apiKeyName = "seed-shop-demo" //nolint:gosec // G101: nombre de la clave, no un secreto
	defaultAPI  = "http://localhost:8080"
)

type Result struct {
	UserEmail string // demo@opencarrito.test
	OrgID     string
	OrgName   string // "Tienda Demo"
	TestKey   string // pk_test_…
	LiveKey   string
	APIKey    string // secret; only returned, never logged
}

type Options struct {
	EnvFile string // default: examples/astro-basic/.env
	APIURL  string // default: http://localhost:8080
}

// Run is idempotent. It refuses to run when cfg.IsProduction().
func Run(ctx context.Context, db *sql.DB, cfg config.Config) (Result, error) {
	return RunWithOptions(ctx, db, cfg, Options{})
}

// RunWithOptions igual que Run, con ruta del .env y URL del API configurables.
func RunWithOptions(ctx context.Context, db *sql.DB, cfg config.Config, opts Options) (Result, error) {
	if cfg.IsProduction() {
		return Result{}, fmt.Errorf("seed-shop-demo: deshabilitado en producción (APP_ENV=production)")
	}

	authRepo, err := auth.OpenRepository(db)
	if err != nil {
		return Result{}, fmt.Errorf("auth: %w", err)
	}
	user, err := authRepo.FindOrCreateDevUser(ctx, demoEmail, time.Now().UTC())
	if err != nil {
		return Result{}, fmt.Errorf("usuario demo: %w", err)
	}

	orgRepo := organization.NewPostgresRepository(db)
	orgSvc := organization.NewService(orgRepo, cfg, mail.NewNoopMailer())
	org, err := ensureDemoOrg(ctx, orgSvc, user.ID)
	if err != nil {
		return Result{}, err
	}

	memberCtx := ownerContext(org.ID, user.ID, user.Email)
	sc := scope.Scope{OrgID: org.ID, UserID: user.ID}

	storeSvc := store.NewService(store.NewPostgresRepository(db))
	storeSvc.SetAudit(nil)
	if _, err := storeSvc.Ensure(memberCtx, sc); err != nil {
		return Result{}, fmt.Errorf("tienda Ensure: %w", err)
	}
	if _, err := storeSvc.Update(memberCtx, sc, store.UpdateInput{
		PublicName:         demoOrgName,
		NotificationEmail:  "ventas@opencarrito.test",
		DeliveryEnabled:    true,
		ShippingFlatCost:   "3990",
		PickupEnabled:      true,
		PickupInstructions: "Lunes a viernes de 10 a 18",
	}); err != nil {
		return Result{}, fmt.Errorf("tienda Update: %w", err)
	}

	testKey, liveKey, err := storeSvc.ActiveKeys(memberCtx, org.ID)
	if err != nil {
		return Result{}, fmt.Errorf("claves publicables: %w", err)
	}

	apiKeySvc := apikey.NewService(apikey.NewPostgresRepository(db))
	apiKeySvc.SetAudit(nil)
	plaintext, err := rotateAPIKey(memberCtx, apiKeySvc)
	if err != nil {
		return Result{}, err
	}

	apiURL := strings.TrimSpace(opts.APIURL)
	if apiURL == "" {
		apiURL = defaultAPI
	}
	envFile := strings.TrimSpace(opts.EnvFile)
	if envFile == "" {
		envFile = filepath.Join("examples", "astro-basic", ".env")
	}
	if err := writeEnvFile(envFile, testKey, apiURL, plaintext); err != nil {
		return Result{}, err
	}

	return Result{
		UserEmail: demoEmail,
		OrgID:     org.ID,
		OrgName:   org.Name,
		TestKey:   testKey,
		LiveKey:   liveKey,
		APIKey:    plaintext,
	}, nil
}

func ownerContext(orgID, userID, email string) context.Context {
	ctx := authctx.WithUser(context.Background(), authctx.User{ID: userID, Email: email})
	return orgctx.WithOrgMember(ctx, orgctx.OrgMember{
		OrgID:  orgID,
		UserID: userID,
		Role:   orgctx.RoleOwner,
	})
}

func ensureDemoOrg(ctx context.Context, orgSvc *organization.Service, userID string) (organization.Organization, error) {
	orgs, err := orgSvc.ListOrgsByUser(ctx, userID)
	if err != nil {
		return organization.Organization{}, fmt.Errorf("listar organizaciones: %w", err)
	}
	for _, org := range orgs {
		if org.Name == demoOrgName {
			return org, nil
		}
	}
	org, err := orgSvc.CreateOrg(ctx, demoOrgName, "", userID)
	if err != nil {
		return organization.Organization{}, fmt.Errorf("crear organización: %w", err)
	}
	return org, nil
}

func rotateAPIKey(ctx context.Context, svc *apikey.Service) (string, error) {
	keys, err := svc.List(ctx)
	if err != nil {
		return "", fmt.Errorf("listar API keys: %w", err)
	}
	now := time.Now().UTC()
	for _, k := range keys {
		if k.Name == apiKeyName && k.StatusAt(now) == apikey.StatusActive {
			if err := svc.Revoke(ctx, k.ID); err != nil {
				return "", fmt.Errorf("revocar API key anterior: %w", err)
			}
		}
	}
	created, err := svc.Create(ctx, apikey.CreateInput{Name: apiKeyName, Scope: apikey.ScopeReadWrite})
	if err != nil {
		return "", fmt.Errorf("crear API key: %w", err)
	}
	return created.Plaintext, nil
}

func writeEnvFile(path, publicKey, apiURL, secretKey string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("crear directorio .env: %w", err)
	}
	content := strings.Join([]string{
		"PUBLIC_OPENCARRITO_KEY=" + publicKey,
		"OPENCARRITO_API_URL=" + apiURL,
		"OPENCARRITO_SECRET_KEY=" + secretKey,
		"",
	}, "\n")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		return fmt.Errorf("escribir .env: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("renombrar .env: %w", err)
	}
	return nil
}
