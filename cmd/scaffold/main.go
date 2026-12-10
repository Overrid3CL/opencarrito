package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/scaffold <name>")
		os.Exit(1)
	}
	name := strings.ToLower(os.Args[1])
	if !nameRe.MatchString(name) {
		fmt.Fprintln(os.Stderr, "name must be lowercase alphanumeric, start with a letter")
		os.Exit(1)
	}
	plural := name + "s"
	dir := filepath.Join("internal", "feature", name)
	if err := os.MkdirAll(filepath.Join(dir, "migrations"), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}

	files := map[string]string{
		"model.go":                modelTmpl,
		"repository.go":           repoTmpl,
		"repository_postgres.go":  repoPostgresTmpl,
		"service.go":              serviceTmpl,
		"handler.go":              handlerTmpl,
		"routes.go":               routesTmpl,
		"permissions.go":          permissionsTmpl,
		name + ".go":              factoryTmpl,
		"migrations/001_init.sql": migrationTmpl,
		"dto.go":                  dtoTmpl,
		"isolation_test.go":       isolationTestTmpl,
	}
	pagePath := filepath.Join("web", "pages", strings.ToUpper(name[:1])+name[1:]+"s", "Index.tsx")
	title := strings.ToUpper(name[:1]) + name[1:]
	data := struct{ Name, Plural, Title string }{name, plural, title}
	for rel, tmpl := range files {
		if err := writeTemplate(filepath.Join(dir, rel), tmpl, data); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", rel, err)
			os.Exit(1)
		}
	}

	if err := os.MkdirAll(filepath.Dir(pagePath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}
	if err := writeTemplate(pagePath, pageTmpl, data); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", pagePath, err)
		os.Exit(1)
	}

	fmt.Printf("Created feature %q at %s/\n", name, dir)
	fmt.Println("Next steps:")
	fmt.Println("  1. Edit migrations/001_init.sql (conserva org_id + FK a organizations: aislamiento de tenant)")
	fmt.Printf("  2. Register %s.Migrations() in internal/platform/migrateall/catalog.go\n", name)
	fmt.Printf("  3. Wire %s.New(db, cfg) in cmd/api/main.go, add it to server.Features and call %s.RegisterRoutes in router.go,\n     dentro del grupo con appmw.RequireActiveOrg (junto a home, catalog y order)\n", name, name)
	fmt.Printf("  4. Edit web/pages/%ss/Index.tsx\n", title)
	fmt.Println("  5. Extiende isolation_test.go con cada operación nueva por id (toda consulta filtra por org_id en el SQL)")
	fmt.Println("  6. cd web && bun run build && cd .. && go test ./...  (TestSchemaTenantGuard exige org_id en tablas nuevas)")
	fmt.Printf("  7. Reparte las claves de permissions.go (%s.view, %s.manage) entre los roles de sistema en internal/platform/permission/legacy.go; protege cada ruta nueva con appmw.RequirePermission\n", name, name)
	fmt.Println("  8. (opcional) Búsqueda global: implementa search.Source en search_source.go y regístrala con searchFeature.Service.MustRegister en cmd/api/main.go (ver AGENTS.md)")
}

func writeTemplate(path, tmpl string, data any) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return template.Must(template.New("").Parse(tmpl)).Execute(f, data)
}
