# Tasks

Antes de empezar lee `internal/feature/apikey/` completo: es el modelo de
estructura, de rutas de configuración y de tests para este change.

## 1. Datos de la tienda

- [ ] 1.1 `internal/feature/store/migrations/300_stores.sql` con el esquema exacto
      de `design.md`. `store.go` con `Migrations()` y `New`. Registrar en
      `internal/platform/migrateall/catalog.go` y regenerar el golden.
- [ ] 1.2 `host.go`: `NormalizeHost`. Test de tabla con los escenarios
      «Normalización» y «Entrada que no es un dominio», más `localhost`,
      `127.0.0.1`, `Tienda.CL`, `a.b.c.cl` y un host de 254 caracteres.
- [ ] 1.3 `key.go`: generación y validación de formato. Tests del escenario
      «Claves generadas» y de que 1000 claves generadas son distintas y cumplen el patrón.
- [ ] 1.4 `model.go`, `errors.go`, `repository.go`, `repository_postgres.go`. Tests
      de repositorio contra Postgres (`testutil/db`), todos filtrando por `org_id`.
- [ ] 1.5 `service.go`: `Ensure`, `Get`, `Update`, dominios, `ActiveKeys`,
      `RotateKey`, `ResolveKey`, `HostAllowed`, con auditoría. Tests de los
      requisitos «Una tienda por organización», «Datos y métodos de entrega»,
      «Dominios permitidos», «Una clave activa por modo».
- [ ] 1.6 `isolation_test.go`: escenario «Eliminar un dominio ajeno», y además que
      `Get`, `ListDomains` y `ActiveKeys` de A nunca devuelven datos de B.

## 2. Panel

- [ ] 2.1 `permissions.go` y la clave en `internal/platform/permission/legacy.go`
      (`legacyAdminKeys`). El test `TestSystemRoleKeysMatchRegistry` debe pasar.
- [ ] 2.2 `handler.go`, `dto.go`, `routes.go` con la tabla de rutas de `design.md`.
      Tests de handler: escenarios «Primera visita», «Segunda visita», «Miembro sin
      permiso», «Rotar una clave» y cada error de validación.
- [ ] 2.3 `web/lib/permissions.ts` (`storeManage`) y `web/lib/settings-nav.ts`
      (sección `store`). Actualizar sus tests.
- [ ] 2.4 `web/pages/Settings/Store.tsx` con las cuatro secciones y
      `web/lib/store-settings.ts` (armado del fragmento de instalación) con test.

## 3. API pública

- [ ] 3.1 `internal/platform/config`: `PublicAPIRateLimitPerMin` y
      `PublicOrderRateLimitPerMin`. `.env.example`.
- [ ] 3.2 `internal/feature/publicapi/{publicapi.go,principal.go,routes.go}` con
      los tipos de `design.md`.
- [ ] 3.3 `middleware.go`: CORS, límite por IP, clave y origen. Un test por
      escenario de los requisitos «Autenticación por clave publicable», «Origen
      permitido», «CORS», «Límite de peticiones por IP» y «Errores con un solo formato».
- [ ] 3.4 `handler_config.go`. Tests de «Configuración pública de la tienda» y de
      «Modo según la clave». Comprobar con el JSON crudo que `gateways` es `[]`.
- [ ] 3.5 `contract_test.go`: `TestRoutesMatchContract` y el test de `Routes{}`.
- [ ] 3.6 Test del límite propio de `CreateOrder` con un handler vacío: con el
      límite en 2, la tercera petición de la misma IP responde 429 `rate_limited`.

## 4. Conexión

- [ ] 4.1 `internal/platform/server/router.go` y `cmd/api/main.go` según «Conexión».
- [ ] 4.2 Test de integración en `internal/platform/server/`: con el router
      completo, `POST /api/public/v1/orders` con cuerpo JSON y sin token CSRF **no**
      responde 403 de CSRF (responde 404 `not_found` porque aún no hay handler).
      Este test protege la regla 9 de `AGENTS.md`.

## 5. Listo

- [ ] 5.1 `make lint && make test`.
- [ ] 5.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 5.3 Comprobación manual, con la salida pegada en el PR:
      `curl -i -H "X-Opencarrito-Key: <pk_test>" -H "Origin: http://localhost:4321" http://localhost:8080/api/public/v1/config`.
- [ ] 5.4 `openspec validate f1a-01-tienda --strict`.
- [ ] 5.5 CI en verde.
