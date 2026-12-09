# Tasks

## 1. Datos

- [x] 1.1 `internal/feature/catalog/migrations/310_catalog.sql` con el esquema de
      `design.md`; `catalog.go` con `Migrations()` y `New`; registrar en
      `internal/platform/migrateall/catalog.go` y regenerar el golden.
- [x] 1.2 `model.go`, `repository.go`, `repository_postgres.go`: leer todo, upsert
      por lotes, archivar los ausentes, registrar la sincronización, `FindActive`,
      listado paginado con búsqueda. Tests contra Postgres.
- [x] 1.3 `service.go`: `Sync` con el algoritmo de `design.md`, `List`,
      `FindActive`. Tests: los cuatro escenarios de «Sincronización completa del
      catálogo» y uno que comprueba que `updated_at` de un producto sin cambios no se modifica.
- [x] 1.4 Test de concurrencia (escenario «Dos sincronizaciones simultáneas»): dos
      goroutines con listas disjuntas de 200 productos; al terminar, los ids activos
      son exactamente los de una lista. Correr con `-race`.
- [x] 1.5 `isolation_test.go`: escenario «Mismo identificador en dos organizaciones».

## 2. API

- [x] 2.1 `internal/feature/apiv1/request_catalog.go`: lectura y validación del
      cuerpo. Tests de tabla para «Validación todo o nada» y «Límites de la
      sincronización» (un caso por cada regla de campo).
- [x] 2.2 `handler_catalog.go`, `routes.go`, `handler.go` (`NewHandler` con el
      catálogo). Actualizar las llamadas a `NewHandler` en `cmd/api/main.go` y en los tests.
- [x] 2.3 `catalog_test.go`: escenarios de «Solo claves con permiso de escritura» y
      «Lectura del catálogo» de punta a punta con una API key real de test, como
      hace `api_test.go`.
- [x] 2.4 `docs/openapi.yaml` y `docs/api.md`: documentar `GET` y `PUT /catalog`.
      `TestRoutesMatchOpenAPI` debe pasar.

## 3. Panel

- [x] 3.1 `permissions.go`; claves en `internal/platform/permission/legacy.go`
      (admin y member) y en `web/lib/permissions.ts` (`catalogView`).
- [x] 3.2 `handler.go`, `dto.go`, `routes.go`: `GET /catalog`. Montar en
      `internal/platform/server/router.go`. Tests de handler: «Catálogo vacío»,
      «Búsqueda», y 403 sin el permiso.
- [x] 3.3 `web/lib/clp.ts` con test (`0`, `990`, `12990`, `1234567`).
- [x] 3.4 `web/pages/Catalog/Index.tsx` e ítem del menú lateral.

## 4. Listo

- [x] 4.1 `make lint && make test`.
- [x] 4.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [x] 4.3 Comprobación manual con la salida pegada en el PR: crear una API key
      `read_write` en el panel, sincronizar dos productos con `curl -X PUT` y ver
      la página `/catalog`.
- [x] 4.4 `openspec validate f1a-02-catalogo --strict`.
- [x] 4.5 CI en verde. Los jobs `test`, `lint`, `docker` y `govulncheck` pasaron en el PR; `e2e` no corrió ahí porque el PR estaba apilado sobre otra rama, y pasó sobre `main` después de mezclar.
