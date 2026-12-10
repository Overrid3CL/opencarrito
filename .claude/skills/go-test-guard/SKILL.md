---
name: go-test-guard
description: >-
  Reglas de testing para Opencarrito: backend Go (_test.go siempre que crees un .go nuevo,
  testutil/memRepo/table-driven/t.Cleanup), frontend TypeScript (Vitest,
  web/lib/**/*.test.ts, web/lib/schemas/**/*.test.ts, web/pages/**/*.test.ts)
  y E2E Playwright (web/e2e/**/*.spec.ts, flujos críticos del PRD).
  Ejecuta go test y bun run test antes de terminar cualquier tarea que toque código
  Go o TypeScript respectivamente. Evalúa impacto E2E en cada cambio que un usuario
  final pueda notar en el navegador — rutas, handlers, formularios, navegación, permisos.
---

# Test Guard — Go + Frontend + E2E

## Regla principal

> Cada archivo `.go` nuevo necesita su `_test.go`.  
> Cada archivo `lib/*.ts` o `lib/schemas/*.ts` nuevo necesita su `*.test.ts`.  
> Cada cambio debe dejar los tests en verde. No terminar la tarea hasta que ambas suites pasen.  
> **Si el cambio afecta un flujo cubierto por E2E, actualizar o crear el spec correspondiente.**

---

## Frontend TypeScript (Vitest)

### Estructura

```
web/
  vitest.config.ts          # env: node, alias @/ → web/
  package.json              # scripts: "test": "vitest run", "test:watch": "vitest"
  lib/
    *.test.ts               # un archivo de test por cada lib/*.ts con lógica
    schemas/
      *.test.ts             # un archivo de test por cada lib/schemas/*.ts
    <módulo>/
      *.test.ts             # test por cada archivo de módulo con lógica
  pages/
    <Módulo>/
      *.test.ts             # mappers y lógica de página (no componentes React)
```

**Regla de cobertura:** cada archivo `lib/*.ts` o `lib/schemas/*.ts` con lógica pura necesita su `*.test.ts` en el mismo directorio. Nunca dejar un archivo de lógica sin test.

### Correr tests frontend

```bash
cd web && bun run test           # suite completa (vitest run)
cd web && bun run test:watch     # modo watch en desarrollo
```

### Patrón de test TypeScript

```typescript
import { describe, expect, it } from 'vitest'
import { myFunction } from '@/lib/my-module'

describe('myFunction', () => {
  it('descripción del caso', () => {
    expect(myFunction('input')).toBe('expected')
  })
})
```

**Reglas frontend:**
- Un archivo `*.test.ts` por cada `lib/*.ts` o `lib/schemas/*.ts` con lógica
- Usar `describe` + `it` (no `test`)
- Alias `@/` mapea a `web/` (configurado en vitest.config.ts)
- Sin mocks si se puede testear la función pura directamente
- El identificador fiscal (`tax_id`) es texto libre (máximo 64). No hay dígito verificador.
- Schemas Zod: testear `.safeParse(x).success` para casos válidos e inválidos

### Qué NO testear en frontend (por ahora)
- Componentes React y páginas Inertia (requieren jsdom + Testing Library, pendiente)
- El hook `useInertiaRHF` (depende del router Inertia, requiere mock complejo)
- Archivos de constantes/estilos (sin lógica)

### CI

`bun run test` corre en el job `test` de `.github/workflows/ci.yml` **antes** del `bun run build`.

---

## E2E Playwright

### Setup

```
web/
  playwright.config.ts       # Playwright 1.56.0, webServer: go run o ./server, env de test
  e2e/
    helpers/
      auth.ts                # uniqueEmail(), uniqueOrgName(), registerUser, loginUser,
                             # createOrg, skipSubscription, clearSession, logoutViaUI
    onboarding.spec.ts       # registro → org → home, login, logout
    orders.spec.ts           # panel de pedidos
    catalog.spec.ts          # catálogo
    payments.spec.ts         # configuración de pagos
```

### Correr tests E2E (requiere servidor levantado)

```bash
# Opción 1: dejar que Playwright levante el servidor (go run)
cd web && bun run test:e2e

# Opción 2: servidor ya corriendo en :8080
E2E_SKIP_SERVER=1 \
  PLAYWRIGHT_BROWSERS_PATH=/opt/pw-browsers \
  PLAYWRIGHT_EXECUTABLE_PATH=/opt/pw-browsers/chromium \
  cd web && bun run test:e2e
```

El servidor necesita estas variables de entorno para los tests:
```
APP_ENV=development  DB_DATABASE=opencarrito_test  MULTITENANT=true
REQUIRE_EMAIL_VERIFICATION=false  ALLOW_REGISTRATION=true
LOGIN_RATE_LIMIT_PER_MIN=100  STORAGE_DRIVER=local  MAIL_DRIVER=log
```

### Cuándo evaluar impacto E2E

**Regla general:** ante cualquier cambio de código, preguntarse:

> *¿Puede un usuario final notar este cambio en el navegador?*  
> Si la respuesta es sí → revisar si algún spec existente lo cubre y actualizarlo, o crear uno nuevo si el flujo no está cubierto aún.

Esta regla aplica a **cualquier módulo o funcionalidad**, no solo auth/onboarding.

#### Señales que obligan a revisar los specs

| Tipo de cambio | Qué hacer |
|---|---|
| Nueva ruta o cambio de URL | Verificar si algún spec navega a esa URL; actualizar `toHaveURL` o `page.goto` |
| Nuevo handler o endpoint que el usuario activa | Evaluar si el flujo merece spec nuevo o ampliar uno existente |
| Campo nuevo o eliminado en un formulario | Actualizar el helper o spec que rellena ese formulario |
| Cambio en mensajes de error o validación | Actualizar aserciones `toContainText` que validan esos mensajes |
| Texto de botón o label renombrado (usado como selector) | Actualizar el locator en el spec afectado |
| Nuevo flujo completo (CRUD de entidad, ciclo de vida, wizard) | Crear `web/e2e/<feature>.spec.ts` cubriendo el happy path |
| Cambio en comportamiento de sesión, permisos o redirecciones | Revisar specs que dependen de ese estado |
| Cambio en layout de navegación (sidebar, menú, breadcrumbs) | Verificar que helpers de navegación siguen funcionando |
| Nueva integración crítica del PRD (OT, DTE, facturación, etc.) | Crear spec para el flujo principal descrito en el PRD |

#### Decidir entre actualizar vs. crear

- **Actualizar** spec existente: el cambio afecta un flujo ya cubierto (misma entidad, misma ruta, mismo formulario).
- **Crear** spec nuevo: flujo completamente nuevo que ningún spec cubre. Nombre del archivo: `web/e2e/<modulo>.spec.ts`.
- **Actualizar helper** (`web/e2e/helpers/`): el cambio afecta pasos de setup reutilizados por múltiples specs (login, creación de entidad base, etc.).

### Reglas E2E

- Nunca hardcodear datos que puedan colisionar entre corridas (emails, nombres de org, slugs) — usar funciones generadoras con UUID o timestamp
- Cada spec es independiente: no asumir estado de tests anteriores ni orden de ejecución
- Selectors por texto visible o atributo semántico (`role`, `aria-*`, `data-*`), no por clase CSS
- El job E2E en CI corre **solo en PRs a main y push a main** (no en cada PR de feature)
- Un spec cubre el happy path completo del flujo; los edge cases de validación van en unit/integration tests

### Estructura de un spec E2E

```typescript
import { expect, test } from '@playwright/test'
// Importar solo los helpers que el flujo realmente necesita
import { loginUser, uniqueEmail } from './helpers/auth'

test.describe('Nombre del módulo o flujo', () => {
  test('happy path: descripción del escenario completo', async ({ page }) => {
    // 1. Setup: estado inicial (usuario, org, datos previos si aplica)
    const email = uniqueEmail()
    await loginUser(page, email)   // o el setup que corresponda al flujo

    // 2. Navegar al punto de entrada del flujo
    await page.goto('/mi-modulo')

    // 3. Ejecutar la acción del usuario
    await page.fill('#campo', 'valor')
    await page.click('button[type="submit"]')

    // 4. Afirmar el resultado esperado
    await expect(page).toHaveURL(/\/resultado/)
    await expect(page.locator('body')).toContainText('texto esperado')
  })
})
```

---

## Backend Go (_test.go)

### Cuándo crear el `_test.go`

| Archivo creado | Qué crear |
|---|---|
| `model.go` | `model_test.go` (si hay lógica de dominio) |
| `repository_postgres.go` | `repository_postgres_test.go` (integration DB) |
| `service.go` | `service_test.go` (memRepo) |
| `handler.go` | `handler_test.go` (httptest) |
| `internal/platform/*/foo.go` | `foo_test.go` (unit o table-driven) |
| `cmd/**/main.go` | solo `go build ./cmd/...` — sin test file |

---

### Patrones por tipo de archivo

#### Unit / Platform utility

```go
package mypkg_test

import "testing"

func TestMyFunc(t *testing.T) {
    cases := []struct {
        in   string
        arg  string
        want string
    }{
        {"input-a", "x", "expected-a"},
        {"input-b", "y", "expected-b"},
    }
    for _, tc := range cases {
        t.Run(tc.in, func(t *testing.T) {
            if got := MyFunc(tc.in, tc.arg); got != tc.want {
                t.Fatalf("got %v want %v", got, tc.want)
            }
        })
    }
}
```

**Reglas:**
- Tabla de casos con `[]struct{ ... }` + `t.Run`
- Sin frameworks externos, solo `testing`
- Errores con `t.Fatalf`, no `t.Errorf` (falla rápido)

---

#### Repository (integration DB)

```go
package mypkg_test

import (
    "context"
    "database/sql"
    "testing"

    "github.com/opencarrito/opencarrito/internal/platform/testutil/db"
    "github.com/opencarrito/opencarrito/internal/platform/database"
)

func setupRepo(t *testing.T) (Repository, *sql.DB, context.Context) {
    t.Helper()
    d := testdb.Open(t)                         // skip si DB no disponible
    if err := database.RunMigrations(d, Migrations(d)); err != nil {
        t.Fatalf("migrations: %v", err)
    }
    return NewPostgresRepository(d), d, context.Background()
}

func TestRepository_CreateAndGet(t *testing.T) {
    repo, db, ctx := setupRepo(t)

    id, err := repo.Create(ctx, ...)
    if err != nil {
        t.Fatalf("create: %v", err)
    }
    got, err := repo.GetByID(ctx, id)
    if err != nil || got.Field != "expected" {
        t.Fatalf("get: err=%v got=%+v", err, got)
    }
}
```

**Reglas:**
- `testdb.Open(t)` — skip automático si la DB no está disponible (nunca `t.Fatal` aquí)
- `t.Cleanup(func() { db.Exec(...) })` para limpiar datos
- Usar helpers de `testutil/db/helpers.go`: `SeedOrg`, `SeedClient`, `SeedResource`, `SeedSubject`
- Migrations en el orden correcto (auth primero, luego feature, luego dependencias)
- Variables: `rec`, `req`, `db`, `ctx`, `err`

---

#### Service (memRepo in-memory)

```go
package mypkg_test

import (
    "context"
    "sync"
    "testing"
)

type memRepo struct {
    mu    sync.Mutex
    items map[string]MyEntity
}

func newMemRepo() *memRepo {
    return &memRepo{items: map[string]MyEntity{}}
}

func (m *memRepo) GetByID(_ context.Context, id string) (MyEntity, error) {
    m.mu.Lock()
    defer m.mu.Unlock()
    v, ok := m.items[id]
    if !ok {
        return MyEntity{}, ErrNotFound
    }
    return v, nil
}

func newTestService(t *testing.T) (*Service, *memRepo) {
    t.Helper()
    repo := newMemRepo()
    return NewService(repo), repo
}

func TestService_HappyPath(t *testing.T) {
    svc, _ := newTestService(t)
    ctx := context.Background()

    result, err := svc.DoSomething(ctx, ...)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result.Field != "expected" {
        t.Fatalf("field = %q, want %q", result.Field, "expected")
    }
}
```

**Reglas:**
- `memRepo` implementa la interfaz Repository completa del paquete
- `sync.Mutex` siempre (aunque el test sea single-goroutine)
- Implementar solo los métodos que el service realmente usa
- Un `newTestService(t)` helper que devuelve service + repo para inspección

---

#### Handler HTTP (httptest + Inertia)

```go
package mypkg_test

import (
    "net/http"
    "testing"

    "github.com/opencarrito/opencarrito/internal/platform/testutil"
    testdb "github.com/opencarrito/opencarrito/internal/platform/testutil/db"
)

func setupHandler(t *testing.T) http.Handler {
    t.Helper()
    db := testdb.Open(t)
    // ... migrations, router wiring ...
    return router
}

func TestHandler_List(t *testing.T) {
    router := setupHandler(t)
    orgID, userID := testdb.SeedOrg(t, db)
    _ = userID

    req := testutil.NewRequest(http.MethodGet, "/my-feature", nil)
    testutil.WithInertia(req)
    rec := testutil.Perform(router, req)

    if rec.Code != http.StatusOK {
        t.Fatalf("status %d body %s", rec.Code, rec.Body)
    }
    testutil.AssertInertiaPage(t, rec, "MyFeature/Index")
}

func TestHandler_Create(t *testing.T) {
    router := setupHandler(t)
    token := testutil.NewCSRFToken(t)

    body := strings.NewReader("field=value&csrf_token=" + token)
    req := testutil.NewRequest(http.MethodPost, "/my-feature", body)
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    req.Header.Set("X-CSRF-Token", token)
    req.AddCookie(&http.Cookie{Name: "csrf_token", Value: token})

    rec := testutil.Perform(router, req)
    if rec.Code != http.StatusSeeOther {
        t.Fatalf("status %d body %s", rec.Code, rec.Body)
    }
}
```

**Reglas:**
- `testutil.NewRequest` + `testutil.Perform` — no usar `httptest` directamente
- GET con Inertia → `testutil.WithInertia(req)` + `testutil.AssertInertiaPage`
- POST → siempre incluir CSRF token (`testutil.NewCSRFToken`) en header y cookie
- Form data: `application/x-www-form-urlencoded`

---

### Protocolo de ejecución Go

El hook `go-test-guard` corre automáticamente tras cada edición. Cuando reporta fallo:

1. Leer el error completo del output del hook
2. Identificar la causa (firma cambiada, lógica rota, test desactualizado)
3. Aplicar el fix mínimo — no refactorizar alrededor
4. El hook volverá a correr en el siguiente edit
5. No terminar la tarea hasta ver `✅ Tests passed`

Para iterar rápido:
```bash
go test ./internal/features/mypkg/... -v -count=1 -run TestConcrete
```

---

## Prohibiciones absolutas (todos los stacks)

- `t.Skip` / `it.skip` / `test.skip` o `//nolint` para silenciar un test roto
- Tests sin aserciones (no-op tests)
- Hardcodear IDs o timestamps — usar `uuid.NewString()` y `time.Now().UTC()` en Go; `uniqueEmail()` / `uniqueOrgName()` en E2E
- `t.Error` cuando se puede usar `t.Fatal` (Go — el test debe fallar rápido)
- El identificador fiscal en tests TypeScript es texto libre (máximo 64 caracteres).
- Emails o nombres de org hardcodeados en E2E — siempre `uniqueEmail()` / `uniqueOrgName()` (el slug persiste entre corridas en `opencarrito_test`)
- Selectors por clase CSS en Playwright — usar texto visible, `role`, o atributos `data-*` semánticos
