package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/industry"
	"github.com/Overrid3CL/opencarrito/internal/platform/onboard"
)

func main() {
	flag.Usage = printUsage
	slug := flag.String("slug", "", "slug único de la organización (obligatorio)")
	legalName := flag.String("legal-name", "", "razón social (opcional)")
	industryCode := flag.String("industry", industry.Default, "rubro de la organización: "+strings.Join(industry.Codes(), ", "))
	adminName := flag.String("admin-name", "", "nombre visible del administrador")
	adminEmail := flag.String("admin-email", "", "correo del administrador (obligatorio)")
	adminPassword := flag.String("admin-password", "", "contraseña (obligatoria si el usuario no existe)")
	adminOrgRole := flag.String("admin-org-role", "owner", "rol en la org: owner, admin, member")
	platformRole := flag.String("platform-role", "", "rol de PLATAFORMA (users.role) para dar acceso a /admin: admin (vacío = no cambia; el admin del tenant NO lo recibe por defecto)")
	modulesFlag := flag.String("modules", "", "módulos opcionales: all o lista separada por comas")
	migrate := flag.Bool("migrate", false, "aplicar migraciones antes de crear el tenant")
	seed := flag.Bool("seed", false, "insertar datos demo (clientes)")
	updatePassword := flag.Bool("update-password", false, "actualizar contraseña si el usuario ya existe")
	yes := flag.Bool("yes", false, "confirmar ejecución en APP_ENV=production")
	flag.Parse()

	if flag.NArg() < 1 {
		printUsage()
		os.Exit(2)
	}
	orgName := strings.TrimSpace(flag.Arg(0))
	if orgName == "" {
		log.Fatal("el nombre de la organización no puede estar vacío")
	}

	industryFlag := strings.TrimSpace(*industryCode)
	if industryFlag == "" {
		industryFlag = industry.Default
	}
	if !industry.Valid(industryFlag) {
		log.Fatalf("rubro desconocido %q; los válidos son: %s", industryFlag, strings.Join(industry.Codes(), ", "))
	}

	cfg := config.Load()
	if cfg.IsProduction() && !*yes {
		log.Fatal("en producción usa --yes para confirmar el alta del tenant")
	}

	moduleCodes, err := onboard.ParseModulesFlag(*modulesFlag)
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	res, err := onboard.Run(context.Background(), db, cfg, onboard.Options{
		OrgName:          orgName,
		LegalName:        strings.TrimSpace(*legalName),
		Slug:             strings.TrimSpace(*slug),
		IndustryCode:     industryFlag,
		AdminEmail:       strings.TrimSpace(*adminEmail),
		AdminPassword:    *adminPassword,
		AdminDisplayName: strings.TrimSpace(*adminName),
		AdminOrgRole:     strings.TrimSpace(*adminOrgRole),
		PlatformRole:     strings.TrimSpace(*platformRole),
		Modules:          moduleCodes,
		Migrate:          *migrate,
		SeedDemo:         *seed,
		UpdatePassword:   *updatePassword,
	})
	if err != nil {
		log.Fatalf("onboard: %v", err)
	}

	log.Println("tenant onboarded")
	log.Printf("  org: %s (slug=%s, id=%s)", res.OrgName, res.OrgSlug, res.OrgID)
	log.Printf("  admin: %s (id=%s, nuevo=%v)", res.UserEmail, res.UserID, res.CreatedUser)
	if len(res.EnabledModules) > 0 {
		log.Printf("  módulos: %s", strings.Join(res.EnabledModules, ", "))
	}
	if res.SeededDemo {
		log.Println("  datos demo: sí")
	}
	log.Printf("  login: %s/login — activa la org «%s» en el switcher", cfg.Auth.AppBaseURL, res.OrgName)
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Uso:
  go run ./cmd/onboard-tenant "Nombre Empresa" --slug=acme --admin-email=admin@acme.com --admin-password='...' [flags]

Crea un tenant (organización) en la base compartida.

Flags principales:
  --slug                 Slug único (obligatorio)
  --admin-email          Correo del owner (obligatorio)
  --admin-password       Contraseña (obligatoria si el usuario no existe)
  --admin-name           Nombre visible
  --admin-org-role       Rol en la org (default: owner)
  --platform-role        Rol de plataforma users.role (admin = acceso a /admin; vacío = sin cambios)
  --legal-name           Razón social
  --industry             Rubro: general (default) | salud | educacion (define el vocabulario; ver docs/industrias-y-terminologia.md)
  --modules              all o lista separada por comas de módulos opcionales
  --migrate              Aplicar migraciones
  --seed                 Datos demo (clientes)
  --update-password      Actualizar contraseña de usuario existente
  --yes                  Requerido en APP_ENV=production

Ejemplos:

  # Alta con datos demo, aplicando migraciones
  go run ./cmd/onboard-tenant "Acme SpA" --slug=acme \
    --admin-name="Admin Acme" --admin-email=admin@acme.com --admin-password='Password123!' \
    --migrate --seed

  # Centro de salud: la app dice "Pacientes" en lugar de "Clientes"
  go run ./cmd/onboard-tenant "Centro Salud Sur" --slug=salud-sur --industry=salud \
    --admin-email=owner@saludsur.cl --admin-password='Password123!' --migrate

`)
}
