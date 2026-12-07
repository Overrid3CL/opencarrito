package migrateall_test

import (
	"database/sql"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/Overrid3CL/opencarrito/internal/platform/config"
	"github.com/Overrid3CL/opencarrito/internal/platform/database"
	"github.com/Overrid3CL/opencarrito/internal/platform/migrateall"
	"github.com/google/uuid"
)

// globalTables lista las tablas que NO pertenecen a un tenant, cada una con el
// motivo. Es una decisión consciente: una tabla ausente de esta lista y sin columna
// de organización hace fallar TestSchemaTenantGuard.
//
// Al agregar una tabla nueva (en cualquier migración del catálogo) clasifícala:
//
//  1. Contiene datos de una organización  -> agrega la columna org_id (o
//     organization_id) NOT NULL con FK a organizations(id) ON DELETE CASCADE, un
//     índice que la incluya y filtra por ella en TODAS las consultas del repositorio
//     (ver docs/multitenant-organizations.md y el patrón de isolation_test.go).
//  2. Es realmente global (identidad de cuenta, catálogo, infraestructura) -> agrégala
//     aquí con una razón breve. Una tabla scopeada solo por usuario NO es de tenant: un
//     usuario puede pertenecer a varias organizaciones.
var globalTables = map[string]string{
	// Raíz del tenant: su propia id ES la organización.
	"organizations": "raíz del tenant (id = organización)",

	// Identidad de cuenta: un usuario es global y puede pertenecer a N organizaciones.
	"users":            "cuentas de usuario (globales)",
	"sessions":         "sesiones de usuario (incluye impersonación de plataforma)",
	"user_preferences": "preferencias personales del usuario",
	"auth_events":      "auditoría de autenticación, por usuario",

	// Catálogos compartidos que ya no forman parte del esquema.

	// Infraestructura.
	"schema_migrations":   "control de migraciones",
	"rate_limit_counters": "contadores de rate limit por clave (IP/ruta), no por tenant",
}

func guardEnv(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fb
}

// openFreshDB crea una base de datos vacía y temporal (el catálogo completo debe
// aplicarse desde cero, y tablas sobrantes de otras ejecuciones en la BD de tests
// no deben contaminar el resultado). Se elimina al terminar.
func openFreshDB(t *testing.T) *sql.DB {
	t.Helper()
	cfg := config.DatabaseConfig{
		Host: guardEnv("DB_HOST", "127.0.0.1"), Port: guardEnv("DB_PORT", "5432"),
		Name: guardEnv("DB_DATABASE", "opencarrito_test"), User: guardEnv("DB_USERNAME", "postgres"),
		Password: guardEnv("DB_PASSWORD", ""), SSLMode: guardEnv("DB_SSLMODE", "disable"),
	}
	admin, err := database.Open(cfg)
	if err != nil {
		t.Skipf("skipping schema guard (database unavailable): %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	name := "guard_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	if _, err := admin.Exec(`CREATE DATABASE ` + name); err != nil {
		t.Skipf("skipping schema guard (cannot create temporary database): %v", err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`) })

	cfg.Name = name
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open temporary database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// TestSchemaTenantGuard aplica el catálogo COMPLETO de migraciones y falla si alguna
// tabla no tiene columna de organización (org_id u organization_id) y tampoco figura
// en globalTables. Es la red de seguridad contra tablas de tenant sin aislamiento.
func TestSchemaTenantGuard(t *testing.T) {
	db := openFreshDB(t)
	if err := database.RunMigrations(db, migrateall.Catalog(db)); err != nil {
		t.Fatalf("apply full migration catalog: %v", err)
	}

	rows, err := db.Query(`
		SELECT t.table_name,
		       EXISTS (SELECT 1 FROM information_schema.columns c
		               WHERE c.table_schema = t.table_schema AND c.table_name = t.table_name
		                 AND c.column_name IN ('org_id', 'organization_id'))
		FROM information_schema.tables t
		WHERE t.table_schema = 'public' AND t.table_type = 'BASE TABLE'
		ORDER BY t.table_name`)
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	defer rows.Close()

	seen := map[string]bool{}
	var unclassified, redundant []string
	for rows.Next() {
		var name string
		var hasOrg bool
		if err := rows.Scan(&name, &hasOrg); err != nil {
			t.Fatalf("scan: %v", err)
		}
		seen[name] = true
		_, isGlobal := globalTables[name]
		switch {
		case !hasOrg && !isGlobal:
			unclassified = append(unclassified, name)
		case hasOrg && isGlobal:
			redundant = append(redundant, name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}

	if len(unclassified) > 0 {
		sort.Strings(unclassified)
		t.Errorf(`tablas sin aislamiento de tenant: %s

Cada tabla del esquema debe ser de tenant o estar declarada global a propósito.
Qué hacer con la tabla nueva:
  * Guarda datos de una organización: agrégale la columna org_id TEXT NOT NULL
    REFERENCES organizations(id) ON DELETE CASCADE (u organization_id), un índice que
    la incluya, y filtra por ella en el SQL de TODAS las consultas del repositorio.
    Copia el patrón de internal/feature/client/isolation_test.go.
  * Es realmente global (identidad de cuenta, catálogo, infraestructura): agrégala a
    globalTables en %s con una razón breve.
Detalle del modelo: docs/multitenant-organizations.md (sección "Aislamiento entre tenants").`,
			strings.Join(unclassified, ", "), "internal/platform/migrateall/schema_guard_test.go")
	}
	if len(redundant) > 0 {
		sort.Strings(redundant)
		t.Errorf("tablas listadas en globalTables que ahora tienen columna de organización (quítalas de la lista): %s",
			strings.Join(redundant, ", "))
	}
	var stale []string
	for name := range globalTables {
		if !seen[name] {
			stale = append(stale, name)
		}
	}
	if len(stale) > 0 {
		sort.Strings(stale)
		t.Errorf("tablas listadas en globalTables que ya no existen en el catálogo (límpialas): %s",
			strings.Join(stale, ", "))
	}
	if t.Failed() {
		return
	}
	t.Log(fmt.Sprintf("%d tablas verificadas (%d globales declaradas)", len(seen), len(globalTables)))
}
