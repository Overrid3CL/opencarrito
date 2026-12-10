# Contribuir a Opencarrito

## Convenciones

- Arquitectura **vertical slice**: un dominio por carpeta en `internal/feature/<name>/`.
- UI con **Go + Inertia.js + React** (`web/pages/`), no una API JSON paralela para pantallas principales.
- Handlers renderizan con `internal/platform/inertia` (`Render`, `Redirect`, `ValidationError`, `SetFlash`).
- Props tipadas en `dto.go` (tags `json`); formularios con **React Hook Form + Zod + shadcn `Form`**, envío vía `useInertiaRHF` (`web/lib/inertia-form.ts`).
- CSRF: prop compartida `csrfToken` + header `X-CSRF-Token` (configurado en `web/app.tsx`).
- Errores de usuario: redirects con query/flash o `ValidationError` (422), no solo `WriteHeader`.

## Antes de un PR

1. Si tocaste el frontend: `cd web && bun install && bun run build` (CI compila `web/` antes de los tests Go).
2. `make test` y `make lint` (golangci-lint, incluye `unused`) deben pasar; en el frontend `cd web && bun run lint && bunx tsc -b && bun run test` (`make lint-all` corre ambos linters).
   - El lint del frontend usa [Biome](https://biomejs.dev) (`web/biome.json`; excluye `web/components/ui/`, los componentes shadcn generados). CI solo exige `bun run lint`; `bun run format` formatea con Biome pero **no** es obligatorio y el código existente no está formateado con él, así que aplícalo solo a los archivos que toques.
   - Opcional: `govulncheck ./...` (`go install golang.org/x/vuln/cmd/govulncheck@latest`) y `docker build .`, que también corren en CI.
3. Nuevos features: sigue la estructura de un feature existente (`internal/feature/client` como referencia).
4. **Aislamiento entre tenants** (si tocaste tablas o consultas con datos de organización): la tabla nueva lleva `org_id`/`organization_id` (o se declara global en `globalTables` de `internal/platform/migrateall/schema_guard_test.go`); toda consulta filtra por organización **en el SQL** (también las operaciones por `id`: `WHERE org_id = $1 AND id = $2`); servicios y handlers obtienen el scope con `scope.RequireOrg(ctx)`; las rutas van dentro del grupo con `RequireActiveOrg`; y agregas un test de aislamiento cruzado entre dos organizaciones (patrón en `internal/feature/client/isolation_test.go`). Ver [docs/multitenant-organizations.md](docs/multitenant-organizations.md#aislamiento-entre-tenants).
5. **Autorización por permisos en el servidor**: ocultar un botón en la UI no autoriza nada. Toda ruta que muta datos (y la lectura de datos restringidos, p. ej. notas internas) comprueba una **clave de permiso** de la organización activa en el servidor (`appmw.RequirePermission`; 403 con la página de error; en `/api/v1`, 403 JSON; la API usa además el alcance de la API key). No compares `m.Role`. Patrón: `internal/feature/client/permissions.go` + `routes.go`, y un test por rol de sistema (`internal/feature/client/roles_test.go`). Guía completa en [Permisos](#permisos).
6. **API pública** (`/api/v1`): ver [docs/api.md](docs/api.md); cada ruta nueva se documenta en `docs/openapi.yaml` (un test falla si no coinciden).
7. **Búsqueda global**: si tu feature tiene entidades que el usuario busca por texto, registra una `search.Source` (archivo `search_source.go`, cableado con `searchFeature.Service.MustRegister` en `cmd/api/main.go`) siguiendo `internal/feature/client/search_source.go`: scope con `scope.RequireOrg`, filtro por organización en el SQL, permisos de lectura respetados y un test de aislamiento entre dos organizaciones. Detalles en [AGENTS.md](AGENTS.md).
8. **Mensajes salientes**: si tu feature manda avisos que pueden esperar y no deben perderse (recordatorios, notificaciones), encólalos con `outbox.Enqueue(ctx, tx, ...)` dentro de tu transacción y una clave de idempotencia determinista, en vez de enviar inline; los correos que el usuario espera al instante o que llevan secretos (verificación, reseteo) siguen siendo directos. Ver [docs/outbox.md](docs/outbox.md).

## Desarrollo local

| Terminal | Comando |
|----------|---------|
| API | `go run ./cmd/api` o `make dev-air` (recarga con Air) |
| Frontend (HMR) | `make dev-web` (o `bun dev` en `web/`) |

## Permisos

La autorización de organización se decide por claves de permiso (`<feature>.<acción>`), registradas por cada feature y repartidas entre los **roles de sistema** (`owner`, `admin`, `member`) en `internal/platform/permission/legacy.go`. Cada organización puede además crear **roles personalizados** (`/settings/roles`, tablas `org_roles` y `org_role_permissions`): un rol es un conjunto de claves elegido desde la matriz que se genera sola con `permission.Catalog()`, así que una clave registrada aparece ahí sin tocar la UI. Los roles de sistema NO se guardan en BD: su conjunto vive en `legacy.go`. Un rol personalizado declara un **rol base** (`admin`|`member`) que se escribe también en `organization_members.role` y alimenta la jerarquía y la guardia del último owner. Reglas anti-escalada y modelo completo: [docs/multitenant-organizations.md](docs/multitenant-organizations.md#roles-y-permisos-rbac-por-organización).

**1. Registrar las claves de una feature nueva** (`permissions.go` de la feature; `make feature NAME=foo` lo genera):

```go
const PermEdit = "foo.edit"

func init() {
	permission.Register(
		permission.Definition{Key: PermEdit, Label: "Editar foos", Group: "foo", GroupLabel: "Foos"},
	)
}
```

`Register` hace panic con claves vacías o duplicadas. `OwnerOnly: true` reserva una clave al owner (ningún rol personalizado podrá recibirla). Después decide quién la tiene en `legacy.go`: `legacyAdminKeys` (admin) y `legacyMemberKeys` (member); el owner recibe todas las registradas. Si se te olvida, `TestSystemRoleKeysMatchRegistry` (`internal/platform/server`) falla; sin asignar, solo el owner la tendría. Los roles personalizados no necesitan nada más: la clave aparece en la matriz de `/settings/roles` y cada organización decide quién la recibe (un no-owner solo puede conceder claves que él mismo tiene; las `OwnerOnly` nunca). Añadir una clave NO cambia lo que ya tienen los roles personalizados existentes: empiezan sin ella.

**2. Proteger rutas**: `r.With(appmw.RequirePermission(foo.PermEdit)).Post("/{id}", h.Update)`. Con la ruta dentro de `RequireActiveOrg` (o tras `RequireOrgMember(resolver, secret, secure)` sin roles). Para decisiones dentro de un service o handler: `permission.Can(ctx, key)` o `permission.MemberCan(member, key)`. Los datos restringidos de una lectura permitida (p. ej. notas internas) se redactan en el servidor con el mismo permiso.

**3. Consultar en el frontend**: `nav.permissions` llega en las props compartidas; `const { can } = usePermissions()` y `can(PERM.fooEdit)` (agrega la clave a `PERM` en `web/lib/permissions.ts`). Solo oculta navegación y botones; el servidor decide.

**4. Tests**: un test de matriz por rol de sistema que fije qué rutas mutantes responden 403 (ver `internal/feature/organization/routes_test.go` y `internal/feature/client/roles_test.go`). Los tests que arman un `orgctx.OrgMember` a mano sin `Perms` usan el conjunto de su rol de sistema.

### Rol de sistema → permisos

| Clave | owner | admin | member | api_key |
|-------|:-----:|:-----:|:------:|:-------:|
| `client.create` | sí | sí | sí | no |
| `client.edit`, `client.archive`, `client.restore`, `client.view_internal_notes` | sí | sí | no | no |
| `settings.manage` (`/settings/` general, módulos, impuestos y zona de peligro; equipo y roles no lo piden) | sí | sí | no | no |
| `settings.delete_org` (owner-only) | sí | no | no | no |
| `team.view`, `team.manage` (miembros, invitaciones y roles; bastan por sí solos) | sí | sí | no | no |
| `apikey.manage` | sí | sí | no | no |
| `payment.manage` (Configuración → Pagos) | sí | sí | no | no |
| `audit.view` (pantalla y CSV) | sí | sí | no | no |
| `publiclink.manage` (crear, listar y revocar enlaces públicos) | sí | sí | no | no |

Las lecturas de clientes (listado y ficha) están abiertas a todo miembro. `api_key` es el pseudo-rol de las peticiones con API key: no tiene permisos web; `/api/v1` se autoriza con el alcance (`read`/`read_write`). El panel `/admin` usa el rol de plataforma, fuera de este sistema. Las reglas de jerarquía de miembros (un admin no puede cambiar ni quitar a otro admin u owner) siguen en `organization.Service` porque comparan el rol del objetivo, no son un permiso.

## Sección nueva de Configuración en el sidenav

Al entrar en `/settings/*` la barra lateral desliza a un panel con las secciones de Configuración y un enlace «Volver» (`app-sidebar.tsx`). Todas salen de `SETTINGS_SECTIONS` en `web/lib/settings-nav.ts`, que también alimenta el hub, los breadcrumbs y los tests:

1. Añade una entrada a `SETTINGS_SECTIONS` con `code`, `title`, `description`, `url`, `icon` (lucide-react), `menuGroup` (`workspace` o `advanced`) y `permissions` (claves de `PERM` que el usuario necesita **todas**; copia exactamente lo que exige el middleware de la ruta en Go). Opcionales: `requiredModule`, `destructive`, y `extraUrls` si la sección abarca rutas hermanas (p. ej. `/settings/taxes` dentro de General). La entrada se resalta también en subrutas.
2. La página usa `SettingsLayout`. Si la sección tiene sub-pestañas por ruta, sigue el patrón de `GeneralTabs`/`TeamTabs`; no repitas en pestañas lo que ya es una entrada del sidenav.
3. Si la ruta no cuelga de `/settings/<code>` o necesita crumbs propios, añádelo en `web/lib/page-breadcrumbs.ts`.
4. Actualiza `web/lib/settings-nav.test.ts` (visibilidad por permisos, `findSettingsSection`).

## Industrias y terminología

La app habla el vocabulario de la industria de la organización ("Pacientes" en lugar de "Clientes"). Guía completa: [docs/industrias-y-terminologia.md](docs/industrias-y-terminologia.md). Reglas de código:

- **Nunca escribas a mano un texto que nombre la entidad principal** ("Clientes", "Nuevo cliente"...) en pantallas nuevas: en Go `terminology.T(ctx, terminology.KeyClientPlural)`, en React `const { t, lower } = useTerminology()`. Las rutas, tablas y nombres internos no se traducen.
- **Clave nueva:** constante en `internal/platform/terminology/keys.go`, texto por defecto en `defaults.go` (el del perfil `general`; si ya existía como texto fijo, **idéntico**: los E2E de `web/e2e/` lo buscan), la misma clave en `DEFAULT_TERMS` de `web/lib/terminology.ts` (un test de Go compara ambos lados) y, si una industria la cambia, su pack en `packs.go`. Agrégala a `declaredKeys` en `packs_test.go`.
- **Perfil nuevo:** `internal/platform/industry/industry.go` (+ `INDUSTRY_CODES` en `web/lib/schemas/org.ts`, que un test comprueba) y, si cambia palabras, un pack en `packs.go`. Sin migración: la columna no lleva CHECK.
- **No ramifiques por el código de industria** (`if code == industry.CodeSalud`): si una industria necesita una capacidad, agrégala como campo de `industry.Profile`.
- **Cambiar la industria** exige `settings.manage`, se valida en el servidor con `industry.Valid` y se audita (`organization.updated`, `industry_code`); ya invalida el resolver y el nav.

## Orden de listados y recarga parcial

Patrón vivo: listado de clientes (`internal/feature/client`, `web/pages/Clients/Index.tsx`) y listados de `/admin`. Para añadir orden a un listado nuevo:

1. **Backend**: declara una lista blanca `listsort.Spec` en el repositorio (`Columns` clave pública → expresión SQL fija con el alias de tabla, `Default` con su desempate, `Tiebreak`) y concatena `spec.Clause(f.Sort, f.SortDir)` en lugar de un `ORDER BY` literal. Lo que llega por `?sort=&dir=` nunca entra al SQL: una clave desconocida cae al orden por defecto. No toques el `WHERE org_id` ni la paginación.
2. **Handler**: lee `sort` y `dir` de la URL hacia el filtro y publica en las props el orden realmente aplicado (`spec.Valid` + `listsort.NormalizeDir`, ver `appliedSort`) para que la flecha de la cabecera no marque una columna ignorada.
3. **Frontend**: `parseSort(list.sort)`, cabeceras `<SortableHeader column="clave" sort onSort>` (la clave debe existir en el `Spec`), `withSort`/`nextSort` de `web/lib/list-sort.ts` y `useListReload(url, ONLY)` para que filtrar, ordenar o paginar recargue solo la prop del listado (`ONLY` debe ser una constante de módulo). Al cambiar el orden vuelve a la página 1.
4. **Tests**: orden ascendente/descendente, columna no permitida (cae al defecto) y aislamiento por organización con paginación; ver `TestRepository_List_Sort*` en `internal/feature/client`.

Props diferidas: `web/hooks/use-lazy-props.ts` (`useLazyProps`, `useLazyPropsWhenMissing`) pide con una recarga parcial props declaradas como `gonertia.Optional` la primera vez que hacen falta (una pestaña, un diálogo). El opencarrito aún no tiene ninguna prop opcional; el hook queda disponible para cuando una ficha cargue datos por pestaña.

## Migraciones

- SQL versionado en `internal/feature/<name>/migrations/`.
- Registrar en `Migrations()` del feature y, si el feature es nuevo, en el catálogo `internal/platform/migrateall/catalog.go` (lo usan `cmd/migrate`, el seed y `onboard-tenant`).
- Las versiones son claves únicas globales (`schema_migrations`): no repitas una versión ya usada por otro feature.
- Probar con `make migrate` en una DB limpia.
- **Guardia de renumeración**: `database.RunMigrations` falla (con mensaje claro) si una versión ya aplicada figura en `schema_migrations` con otro nombre que el del catálogo, porque eso significa que un número se reutilizó y la migración nueva nunca correría en esa base. Dale siempre un número libre a la migración nueva. `knownRenumbered` (`internal/platform/database/migrate.go`) debe seguir vacío salvo para colisiones ya desplegadas, y siempre junto a una migración de reparación.
- **Golden del catálogo**: `internal/platform/migrateall/testdata/catalog.golden` congela el mapa versión→nombre (`TestCatalog_GoldenVersions`). Al añadir una migración el test falla pidiendo registrarla; regenera con:

  ```bash
  go test ./internal/platform/migrateall -run TestCatalog_GoldenVersions -update-catalog-golden
  ```

  y revisa el diff: solo deben aparecer **líneas nuevas**. Si cambió o desapareció una línea existente estás renumerando y romperás bases ya desplegadas.
- **Fechas**: toda columna de fecha/hora es `TIMESTAMPTZ` (nunca `TEXT`); usa `DATE` solo si la columna guarda un día calendario (p. ej. `issued_on`, periodos `YYYY-MM-DD`). Desde Go se pasan `time.Time` en UTC (`time.Now().UTC()`) como parámetros y se escanea a `time.Time` / `sql.NullTime` (ver `database.NullTimePtr` y `database.TimeParam`); no formatees ni parsees strings RFC3339 ni compares fechas como texto en SQL. Los cortes de los jobs de limpieza (`jobs.DeleteBatched`) también son `time.Time`.
- **Cambiar el tipo de una columna ya publicada**: edita el `CREATE TABLE` / `AddColumnIfNotExists` original (bases nuevas) y agrega al final de `Migrations()` del feature dueño una migración nueva e idempotente con `database.ConvertTextColumns(q, database.ConvertToTimestamptz, ...)` (o `ConvertTextColumnToTimestamptz` / `ConvertTextColumnToDate`), que solo convierte las columnas que sigan siendo `TEXT` conservando el instante.

## Tests contra la base de datos

- Los tests de integración usan la base `opencarrito_test`. `testutil/dbenv.Default()` fija `DB_DATABASE=opencarrito_test` cuando el entorno no la trae (un valor explícito, como en CI, siempre manda); `testutil/db.Open` ya lo llama. Si un paquete arma su configuración con `config.Load()` en los tests, agrega un `main_test.go` con `dbenv.Default()` antes de `m.Run()` (ver `internal/platform/database/main_test.go`), para que `go test ./...` no escriba en la base de desarrollo `opencarrito`.
- Configuración del pool y flags `Secure` de cookies: `cfg.CookiesSecure()` decide el flag de toda cookie nueva (no uses `cfg.IsProduction()` para eso).

## Commits

Mensajes claros en español o inglés, enfocados en el *por qué* del cambio.


## Publicar `@opencarrito/astro`

La publicación es solo por CI, nunca desde una máquina local.

1. Sube el campo `version` en `packages/astro/package.json` (semver).
2. Mezcla el cambio en `main`.
3. Crea y empuja la etiqueta `astro-vX.Y.Z` (misma versión que `package.json`):

   ```bash
   git tag astro-v0.1.0
   git push origin astro-v0.1.0
   ```

4. El flujo `.github/workflows/publish-astro.yml` corre tests, `pack:smoke` y
   `npm publish`. Si la etiqueta no coincide con `version`, falla sin publicar.

Requisitos del repositorio (solo el dueño): organización `opencarrito` en npm y
secreto `NPM_TOKEN` (token granular de escritura).
