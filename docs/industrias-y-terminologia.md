# Industrias y terminología

Cada organización pertenece a una **industria** (rubro) y la aplicación habla con el **vocabulario** de esa industria: una organización de salud ve "Pacientes" donde una general ve "Clientes". Las rutas, tablas y nombres internos no cambian (por ejemplo las claves `clientPlural` / `client`): solo cambian los textos que ve el usuario.

> Los tres perfiles incluidos (`general`, `salud`, `educacion`) son **ejemplos** pensados para sustituirse por los del producto que construyas sobre este opencarrito. La mecánica (registro, resolución, props compartidas, selector, auditoría) es lo que se conserva.

## Piezas

| Pieza | Dónde | Qué hace |
| --- | --- | --- |
| Registro de industrias | `internal/platform/industry` | Perfiles en código: `Code`, `Label`, `Description`. `Valid`, `Get`, `Codes`, `All`. |
| Términos | `internal/platform/terminology` | `keys.go` (claves), `defaults.go` (textos por defecto), `packs.go` (packs por industria), `resolver.go` (precedencia). |
| Columna | `organizations.industry_code` | `TEXT NOT NULL DEFAULT 'general'`, **sin CHECK**: el registro vive en código (`industry.Valid` valida las escrituras; un código retirado degrada a `general`). Migración `235`. |
| Middleware | `terminology.WithTerminology` | Monta el resolver de la organización activa en el contexto. El código de industria viaja en `orgctx.OrgMember.IndustryCode` (lo llena `ResolveMember` con la misma fila que el nombre de la organización: sin consulta extra). |
| Props compartidas | `nav.terms` (`internal/platform/inertia/nav.go`) | Todos los términos ya resueltos, en cada respuesta Inertia. Nunca se cachean (el nav sí se cachea por organización, los términos no). |
| Frontend | `web/lib/terminology.ts`, `web/hooks/use-terminology.ts` | `term()` puro y hook `useTerminology()`. |
| Selector | Alta de organización (`/onboarding/organization`) y Configuración → General | Componente `web/components/industry-radio-group.tsx`. Cambiarlo en ajustes exige `settings.manage` y queda en `audit_log`. |
| CLIs | `cmd/onboard-tenant --industry=salud`, `cmd/seed-tenant-demo --industry=salud` | Validan con `industry.Valid`. |

## Precedencia

Para cada clave el resolver devuelve, en este orden, el primero no vacío:

1. **Override de la organización** (`StoreLoader.LoadOverrides(orgID)`).
2. **Pack de la industria** (`packs.go`, `StoreLoader.LoadPack(code)`).
3. **Defaults** (`defaults.go`).
4. La propia clave (así un typo se ve en pantalla en vez de quedar en blanco).

Un código de industria sin pack (como `general`, a propósito) o desconocido resuelve directamente a los defaults. Un error del loader degrada esa capa a vacía: nunca rompe la petición por una etiqueta.

### Overrides por organización (punto de extensión)

Hoy `StaticStore.LoadOverrides` devuelve siempre un mapa vacío: no hay tabla ni pantalla de overrides. El resolver ya compone `override > pack > default`, así que implementarlos es **cambiar el store, no los puntos de uso**:

1. Migración con una tabla con `organization_id` (cumple `internal/platform/migrateall/schema_guard_test.go`), por ejemplo `org_terms(organization_id, key, value)`.
2. Un `StoreLoader` que lea esa tabla en `LoadOverrides` (y delegue `LoadPack` en `StaticStore`), pasado a `terminology.WithTerminology` en `internal/platform/server/router.go`.
3. Al editar un override: `terminology.InvalidateCache(orgID)` (el resolver se cachea por proceso y organización).
4. Valida las claves contra `terminology.Keys()` y audita el cambio.

## Añadir un perfil de industria

1. `internal/platform/industry/industry.go`: constante `CodeXxx`, entrada en `codes` (el orden es el del selector) y en `profiles` (`Label` y `Description` para el selector).
2. `web/lib/schemas/org.ts`: agrega el código a `INDUSTRY_CODES` (un test de Go, `industry/web_sync_test.go`, falla si las listas se desvían).
3. Opcional, el vocabulario: un pack en `internal/platform/terminology/packs.go` con las claves que esa industria cambia. Lo que no definas cae a los defaults.
4. No hace falta migración: no hay CHECK en la columna.
5. Tests: `industry_test.go` (el orden de `Codes()`), `terminology/packs_test.go` (los casos de resolución).

Para **quitar** un perfil: si ya hay organizaciones con ese código, siguen funcionando (leen como `general`), pero conviene migrarlas (`UPDATE organizations SET industry_code = 'general' WHERE industry_code = '...'`) en una migración nueva.

Si una industria necesita **capacidades** (campos extra, flujos), agrégalas como campos de `industry.Profile` y consúltalas con `industry.Get(code).Campo`. No hagas `if code == industry.CodeSalud`: cada vertical nueva obligaría a editar cada rama.

## Añadir una clave de término

1. `terminology/keys.go`: la constante (`KeyXxx = "grupo.nombre"`).
2. `terminology/defaults.go`: su texto por defecto (el del perfil `general`; si ya existía como texto fijo en la UI, el **mismo texto exacto**: hay E2E en `web/e2e/` que lo buscan).
3. `web/lib/terminology.ts`: la misma clave y el mismo texto en `DEFAULT_TERMS`. Un test de Go (`terminology/web_sync_test.go`) falla si Go y TypeScript se desvían.
4. `terminology/packs_test.go`: agrega la clave a `declaredKeys` (el test `TestEveryKeyHasADefault` obliga a que toda clave declarada tenga default).
5. Si una industria la cambia, su entrada en `packs.go`.

Prefiere una clave propia para las frases con género o número ("Nuevo paciente") antes que concatenar `"Nuevo " + client`: la concordancia pertenece al pack de la industria. Para sustantivos sueltos en medio de una frase ("este paciente") se usa `lower()`/`lowerTerm`.

## Usarla en Go

```go
import "github.com/Overrid3CL/opencarrito/internal/platform/terminology"

// En un handler o servicio con el ctx de la petición:
label := terminology.T(ctx, terminology.KeyClientPlural) // "Clientes" | "Pacientes" | ...
```

`terminology.T` nunca devuelve vacío: sin organización en el contexto (CLIs, tests, rutas públicas) usa los defaults. Si el texto va dentro de una respuesta JSON de un feature, resuélvelo en el handler. Las fuentes de búsqueda global lo hacen así en su `Label(ctx)` (por ejemplo el catálogo).

En tests de handlers, instala el resolver a mano:

```go
ctx = terminology.WithResolver(ctx, terminology.NewResolver(terminology.StaticStore{}, orgID, industry.CodeSalud))
t.Cleanup(func() { terminology.InvalidateCache(orgID) })
```

## Usarla en React

```tsx
import { useTerminology } from '@/hooks/use-terminology'

function Titulo() {
  const { t, lower } = useTerminology()
  return (
    <>
      <h1>{t('clientPlural')}</h1>                  {/* Clientes | Pacientes */}
      <p>Este {lower('client')} está archivado.</p> {/* este cliente | este paciente */}
    </>
  )
}
```

Fuera de componentes (helpers puros, tests) usa `term(nav.terms, 'clientPlural')` de `@/lib/terminology`, por ejemplo en `lib/global-search.ts` y `lib/page-breadcrumbs.ts`. Ya no hay pantallas de «Clientes» de ejemplo: el término `client`/`clientPlural` sigue en el pack para el vocabulario de la industria, pero no alimenta un CRUD propio.

`TermKey` está tipado: una clave inexistente no compila.

## Aislamiento y caché

- El resolver se cachea por proceso y por `(organización, industria)`: dos organizaciones nunca comparten entrada.
- Cambiar la industria en Configuración → General invalida el resolver (`terminology.InvalidateCache`) y el nav de todos los miembros (`inertia.InvalidateNavCacheForOrg`). Como `ResolveMember` lee la industria en cada petición, la siguiente página ya habla el vocabulario nuevo.
- La industria de una organización solo se cambia con `settings.manage` (owner y admin por defecto; un `member` recibe 403) y el cambio queda en `audit_log` como `organization.updated` con `fields: ["industry_code"]`, `industry_from` e `industry_to`.

## Probarlo en local

```bash
make migrate
go run ./cmd/seed-tenant-demo --industry=salud   # la organización demo dice "Pacientes"
go run ./cmd/onboard-tenant "Centro Sur" --slug=centro-sur --industry=educacion \
  --admin-email=owner@centrosur.cl --admin-password='Password123!'
```
