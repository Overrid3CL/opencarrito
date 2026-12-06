# Tasks

Regla de este change: después de **cada** sección, `go build ./... && go vet ./...`
y `cd web && bunx tsc -b` deben pasar antes de seguir. Un commit por sección.

## 1. Inventario (no se cambia nada todavía)

- [ ] 1.1 Ejecutar y pegar en el PR la salida de:
      `grep -rln "feature/client\"" --include=*.go . | sort`,
      `grep -rln "feature/assistant\"" --include=*.go . | sort`,
      `grep -rlniE "clients?\b|assistant" web --include=*.ts --include=*.tsx --exclude-dir=node_modules | sort`.
- [ ] 1.2 Comparar con las tablas de `design.md`. Si aparece un uso que
      `design.md` no menciona y no es obvio qué hacer con él, **detente y pregunta en el issue**.

## 2. Servidor: asistente

- [ ] 2.1 Quitar `assistant` de `cmd/api/main.go` y `router.go`.
- [ ] 2.2 Reducir `internal/feature/assistant/` a `assistant.go` (migraciones) y
      `migrations/`. Quitar `internal/platform/config/assistant.go`, las variables
      `ASSISTANT_*` y `docs/asistente-ia.md`.
- [ ] 2.3 Quitar `assistant.use` de `permission/legacy.go`.

## 3. Servidor: clientes

- [ ] 3.1 `internal/feature/apiv1`: quitar `/clients`; `docs/openapi.yaml` y
      `docs/api.md`. `TestRoutesMatchOpenAPI` en verde.
- [ ] 3.2 Quitar `client` de `cmd/api/main.go` y `router.go` (rutas, búsqueda,
      enlaces públicos).
- [ ] 3.3 `internal/feature/home`: quitar el conteo de clientes.
- [ ] 3.4 `internal/platform/seed`: quitar la siembra de clientes; ajustar `seed_test.go`.
- [ ] 3.5 Adaptar `internal/feature/organization/repository_postgres_test.go`.
- [ ] 3.6 Reducir `internal/feature/client/` a `client.go` (migraciones) y `migrations/`.
- [ ] 3.7 `internal/platform/testutil/db/helpers.go`: quitar los ayudantes sin uso.
- [ ] 3.8 Quitar las claves `client.*` de `permission/legacy.go`. `TestSystemRoleKeysMatchRegistry` en verde.
- [ ] 3.9 `internal/platform/money`: `grep -rn "platform/money\"" --include=*.go .`;
      si no hay importadores, borrar el paquete y `web/lib/money*.ts` si tampoco se usan.
- [ ] 3.10 `go test ./internal/platform/migrateall/...`: el golden **no** cambió.
      `git diff --stat -- internal/platform/migrateall` vacío. Pegar en el PR.

## 4. Panel

- [ ] 4.1 Borrar páginas, componentes y bibliotecas de clientes y del asistente.
- [ ] 4.2 Navegación, búsqueda, migas de pan, permisos, auditoría y terminología:
      quitar las entradas; ajustar sus tests.
- [ ] 4.3 `web/pages/Home/Index.tsx`: los tres accesos.
- [ ] 4.4 `web/e2e`: borrar `clients.spec.ts` y su helper; adaptar los demás specs.

## 5. Herramientas y documentación

- [ ] 5.1 `cmd/scaffold` / `make feature NAME=prueba`: comprobar que sigue
      generando una feature que compila; borrar lo generado después.
- [ ] 5.2 `docs/base/ORIGEN.md`: sección «Retirado en f1a-11» con la lista de lo
      retirado y las tablas que quedan sin uso.
- [ ] 5.3 `docs/base/AGENTS.md` y `README.md`: quitar las referencias a clientes
      y al asistente como ejemplos.

## 6. Listo

- [ ] 6.1 `make lint && make test`.
- [ ] 6.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 6.3 `cd web && bunx playwright test` y `make e2e-shop`.
- [ ] 6.4 Base nueva: crear una base vacía, `go run ./cmd/migrate`, arrancar el
      servidor y entrar al panel. Pegar la salida de la migración en el PR.
- [ ] 6.5 Base existente: sobre una base migrada **antes** de este change,
      `go run ./cmd/migrate` no aplica nada nuevo y el servidor arranca.
- [ ] 6.6 En el PR: lista de archivos de test eliminados y de tests adaptados.
- [ ] 6.7 `openspec validate f1a-11-retirar-ejemplos --strict`.
- [ ] 6.8 CI en verde.
