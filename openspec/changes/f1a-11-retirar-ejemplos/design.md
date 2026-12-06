# Design

## Context

Lo que se sabe de la base al momento de escribir este documento (commit
`26a3ad3` de `boilerplate-saas-workos`). **Verifícalo de nuevo**: los changes
de F1a pueden haber movido cosas.

Quién usa `internal/feature/client` fuera de su propio directorio:

| Archivo | Uso |
|---|---|
| `cmd/api/main.go` | crea la feature; fuente de búsqueda; resolvedor de enlaces públicos; contexto del asistente; `apiv1.NewHandler` |
| `internal/platform/server/router.go` | `client.RegisterRoutes` |
| `internal/platform/migrateall/catalog.go` | `client.Migrations()` |
| `internal/feature/apiv1/{handler,dto,request}.go`, `api_test.go` | rutas `/api/v1/clients` |
| `internal/feature/home/repository_postgres.go` | `SELECT COUNT(1) FROM clients` |
| `internal/feature/organization/organization.go` | `PostClientMigrations` altera `client_locations` |
| `internal/feature/organization/repository_postgres_test.go` | prueba de borrado en cascada |
| `internal/platform/seed/{clients.go,seed.go,seed_test.go}` | datos de demostración |
| `internal/platform/testutil/db/helpers.go` | `SeedClient` y ayudantes que dependen de él |
| `internal/feature/search/{ports.go,handler_test.go}` | menciona la fuente de clientes |

Quién usa `internal/feature/assistant`: `cmd/api/main.go`, `router.go`,
`migrateall/catalog.go` y `internal/feature/client/assistant_context*.go`.

En el panel: `web/pages/Clients/`, `web/components/clients/`,
`web/components/assistant/`, `web/lib/{client-*,assistant-api,schemas/client}.ts`,
`web/pages/Home/Index.tsx`, `web/lib/{global-search,nav-groups,page-breadcrumbs,permissions,terminology,audit}.ts`,
`web/components/{app-sidebar,navbar-search}.tsx`, `web/e2e/{clients.spec.ts,helpers/clients.ts}`
y los specs de `web/e2e` que crean un cliente como parte de otro flujo.

## Goals / Non-Goals

**Goals:**
- Que el comerciante no vea nada que no sea de la tienda.
- Que una base de datos nueva y una existente sigan migrando igual que antes.

**Non-Goals:**
- Dejar el esquema «limpio». Las tablas de ejemplo quedan, vacías y sin uso.

## Decisions

### El historial de migraciones no se toca

Las migraciones de `client` (057–074, 163 y las que haya) y de `assistant`
(215) **siguen registradas y se siguen aplicando**. Motivos:

- `organization.PostClientMigrations` altera `client_locations`: sin las
  migraciones de `client`, una base nueva no migra.
- Una migración ya mezclada no se edita ni se elimina (regla 10 de `AGENTS.md`).
- El test dorado de `migrateall` compara el catálogo completo.

Por eso los paquetes no se borran enteros: quedan reducidos a sus migraciones.

```
internal/feature/client/
  client.go          solo los //go:embed y Migrations()
  migrations/        sin cambios
internal/feature/assistant/
  assistant.go       solo los //go:embed y Migrations()
  migrations/        sin cambios
```

Cada `client.go` / `assistant.go` reducido empieza con este comentario:

```go
// Package client keeps ONLY the database migrations of the sample "clients"
// feature that came with the base. The feature itself was removed in
// f1a-11-retirar-ejemplos; the migrations stay because later migrations depend
// on these tables and applied migrations are never edited.
```

`internal/platform/migrateall/catalog.go` y `testdata/catalog.golden` **no cambian**.
Si el golden cambia, algo se hizo mal.

No se agrega una migración que borre las tablas: se decidirá en un change
aparte, con un plan para instalaciones existentes.

### Qué se borra y qué se adapta

| Pieza | Acción |
|---|---|
| `internal/feature/client/*.go` salvo `client.go` | borrar, con sus tests |
| `internal/feature/assistant/*.go` salvo `assistant.go` | borrar, con sus tests |
| `cmd/api/main.go`, `router.go` | quitar la creación y el montaje de ambas features, `Features.Client` y `Features.Assistant` |
| `internal/feature/apiv1` | quitar rutas, handlers, DTO y cuerpos de `/clients`; `NewHandler(catalog)`; quitar `/clients` de `docs/openapi.yaml` y `docs/api.md` |
| `internal/feature/search` | queda sin fuentes registradas. Ajustar comentarios y tests que nombran clientes |
| `internal/feature/publiclink` | queda sin resolvedores. No se toca más |
| `internal/feature/home` | quitar `ClientCount` y su consulta; la página de inicio no recibe conteos |
| `internal/platform/seed` | quitar `clients.go` y lo que siembra clientes; el seed deja usuario y organización |
| `internal/platform/testutil/db/helpers.go` | quitar `SeedClient` y los ayudantes que solo existen para él, **solo si** ningún test restante los usa |
| `internal/feature/organization/repository_postgres_test.go` | la prueba de borrado en cascada usa `orders` en lugar de `clients` |
| `internal/platform/permission/legacy.go`, `web/lib/permissions.ts` | quitar las claves `client.*` y `assistant.use` |
| `internal/platform/config/assistant.go` y variables `ASSISTANT_*` | quitar, junto con su validación, `.env.example` y documentación |
| `internal/platform/money` | borrar **solo si** ya no tiene ningún importador |
| `web/pages/Clients`, `web/components/clients`, `web/components/assistant`, `web/lib/client-*`, `web/lib/assistant-api*`, `web/lib/schemas/client.ts` | borrar, con sus tests |
| `web/lib/{nav-groups,global-search,page-breadcrumbs,audit,terminology}.ts`, `web/components/{app-sidebar,navbar-search}.tsx` | quitar las entradas de clientes y del asistente; ajustar tests |
| `web/pages/Home/Index.tsx` | tres accesos: Pedidos, Catálogo, Configuración → Tienda, cada uno visible según su permiso |
| `web/e2e/clients.spec.ts`, `web/e2e/helpers/clients.ts` | borrar |
| otros specs de `web/e2e` que crean un cliente | reemplazar ese paso por abrir `/orders` |
| `docs/asistente-ia.md` y menciones de clientes como ejemplo en `docs/` | borrar o ajustar |
| `cmd/scaffold` y `make feature` | si su plantilla copia de `client`, dejarla funcionando con una plantilla mínima propia; si no depende de `client`, no tocar |

### Sobre la regla «no se borra un test»

La regla 12 de `AGENTS.md` prohíbe borrar un test **para que CI pase**. Aquí
se borran los tests de código que se elimina, y solo esos. Un test que cubre
código que **queda** (por ejemplo, la cascada de borrado de una organización)
se adapta, no se borra. El PR lista cada archivo de test eliminado y cada test
adaptado.

### `industry` y `terminology`

Se quedan. El vocabulario por rubro está entrelazado con organizaciones,
onboarding y navegación. Solo se quitan los términos que nombran clientes si
ya nadie los usa.

## Risks / Trade-offs

- **Tablas huérfanas** (`clients`, `client_*`, `assistant_usages`) en todas las
  instalaciones. Vacías y sin costo. Se documentan en `docs/base/ORIGEN.md`.
- **Búsqueda global sin resultados** hasta que exista una fuente de pedidos
  (F1b). El cuadro de búsqueda sigue visible; si resulta confuso, se oculta en
  ese change.
- **Divergencia con la base:** después de este change, traer mejoras futuras de
  `boilerplate-saas-workos` es más manual. Se acepta: Opencarrito ya es un
  producto distinto.
- **Change grande y de puro borrado:** el riesgo es borrar de más. Mitigación:
  inventario primero, compilación y tests después de cada grupo de tareas, y el
  golden de migraciones como alarma.
