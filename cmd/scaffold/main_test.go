package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"text/template"
)

type tmplData = struct{ Name, Plural, Title string }

var testData = tmplData{"widget", "widgets", "Widget"}

func render(t *testing.T, name, tmpl string) string {
	t.Helper()
	var buf bytes.Buffer
	if err := template.Must(template.New(name).Parse(tmpl)).Execute(&buf, testData); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return buf.String()
}

func TestTemplatesRenderValidGo(t *testing.T) {
	goTemplates := map[string]string{
		"model":       modelTmpl,
		"repository":  repoTmpl,
		"postgres":    repoPostgresTmpl,
		"service":     serviceTmpl,
		"handler":     handlerTmpl,
		"routes":      routesTmpl,
		"permissions": permissionsTmpl,
		"factory":     factoryTmpl,
		"dto":         dtoTmpl,
		"isolation":   isolationTestTmpl,
	}
	for name, tmpl := range goTemplates {
		out := render(t, name, tmpl)
		if _, err := parser.ParseFile(token.NewFileSet(), name+".go", out, 0); err != nil {
			t.Fatalf("%s no es Go válido: %v", name, err)
		}
		if strings.Contains(strings.ToLower(out), "sqlite") {
			t.Fatalf("%s menciona SQLite; el proyecto usa PostgreSQL", name)
		}
	}
}

func TestMigrationTemplateIsPostgres(t *testing.T) {
	out := render(t, "m", migrationTmpl)
	if !strings.Contains(out, "TIMESTAMPTZ") || !strings.Contains(out, "org_id") {
		t.Fatalf("migración inesperada:\n%s", out)
	}
}

// El feature generado debe nacer aislado por tenant.
func TestMigrationTemplateTiesRowsToOrganization(t *testing.T) {
	out := render(t, "m", migrationTmpl)
	if !strings.Contains(out, "org_id     TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE") {
		t.Fatalf("org_id debe ser NOT NULL con FK a organizations ON DELETE CASCADE:\n%s", out)
	}
}

func TestRepositoryTemplatesFilterByOrg(t *testing.T) {
	iface := render(t, "repository", repoTmpl)
	for _, sig := range []string{
		"List(ctx context.Context, sc scope.Scope)",
		"Get(ctx context.Context, sc scope.Scope, id string)",
		"Create(ctx context.Context, sc scope.Scope)",
	} {
		if !strings.Contains(iface, sig) {
			t.Fatalf("la interfaz del repositorio debe recibir scope.Scope en cada método; falta %q:\n%s", sig, iface)
		}
	}
	pg := render(t, "postgres", repoPostgresTmpl)
	if !strings.Contains(pg, "WHERE org_id = $1 ORDER BY") {
		t.Fatalf("List debe filtrar por org_id en el SQL:\n%s", pg)
	}
	if !strings.Contains(pg, "WHERE org_id = $1 AND id = $2") {
		t.Fatalf("Get por id debe filtrar por org_id Y id en el SQL:\n%s", pg)
	}
	if !strings.Contains(pg, "it.ID, it.OrgID, it.CreatedAt") || !strings.Contains(pg, "OrgID: sc.OrgID") {
		t.Fatalf("Create debe tomar org_id del scope:\n%s", pg)
	}
	if strings.Contains(pg, "WHERE id = $1") {
		t.Fatalf("ninguna consulta debe filtrar solo por id:\n%s", pg)
	}
}

func TestServiceTemplateUsesStrictScope(t *testing.T) {
	svc := render(t, "service", serviceTmpl)
	if got := strings.Count(svc, "scope.RequireOrg(ctx)"); got != 3 {
		t.Fatalf("cada método del servicio debe usar scope.RequireOrg (esperado 3, hay %d):\n%s", got, svc)
	}
	if strings.Contains(svc, "FromContext") {
		t.Fatalf("el servicio no debe usar un scope sin organización:\n%s", svc)
	}
}

func TestIsolationTestTemplateCoversCrossTenant(t *testing.T) {
	out := render(t, "isolation", isolationTestTmpl)
	for _, want := range []string{"SeedOrg", "ErrNotFound", "repo.Get(ctx, scA, itemB.ID)", "repo.List(ctx, scA)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("el test de aislamiento generado debe incluir %q:\n%s", want, out)
		}
	}
}

// El feature generado debe nacer con permisos: registra sus claves y protege las
// rutas con RequirePermission en vez de comparar roles.
func TestPermissionsTemplatesRegisterKeysAndGateRoutes(t *testing.T) {
	perms := render(t, "permissions", permissionsTmpl)
	for _, want := range []string{
		"permission.Register(",
		`PermView   = "widget.view"`,
		`PermManage = "widget.manage"`,
		"legacy.go",
	} {
		if !strings.Contains(perms, want) {
			t.Fatalf("permissions.go generado debe incluir %q:\n%s", want, perms)
		}
	}
	routes := render(t, "routes", routesTmpl)
	if !strings.Contains(routes, "appmw.RequirePermission(PermView)).Get(\"/\", h.List)") {
		t.Fatalf("la ruta de lectura debe ir protegida por RequirePermission:\n%s", routes)
	}
	for _, banned := range []string{"RequireOrgMember", ".Role"} {
		if strings.Contains(routes, banned) {
			t.Fatalf("las rutas generadas no deben comparar roles (%s):\n%s", banned, routes)
		}
	}
}
