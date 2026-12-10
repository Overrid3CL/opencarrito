# Tasks

Regla de este change: después de **cada** sección, `go build ./... && go vet ./...`
y `cd web && bunx tsc -b` deben pasar antes de seguir. Un commit por sección.

## 1. Inventario (no se cambia nada todavía)

- [x] 1.1 Ejecutar y pegar en el PR la salida de:
      `grep -rln "feature/client\"" --include=*.go . | sort`,
      `grep -rln "feature/assistant\"" --include=*.go . | sort`,
      `grep -rlniE "clients?\b|assistant" web --include=*.ts --include=*.tsx --exclude-dir=node_modules | sort`.
- [x] 1.2 Comparar con las tablas de `design.md`. Si aparece un uso que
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

## 6. Pendientes de la revisión de `f1a-10-astro`

Nada de esto impedía mezclar `f1a-10`: el comportamiento se comprobó a mano. Son
aserciones que prueban menos de lo que dice su escenario y tres mejoras chicas.

- [ ] 6.1 `examples/astro-basic/e2e/shop.spec.ts`, «Botón inventado»: la
      aserción `not.toContainText('Producto fantasma')` sobre `/orders` no
      prueba que no se creó un pedido, porque la lista no muestra nombres de
      producto. Reemplazarla: esperar la respuesta de `POST
      /api/public/v1/orders` y comprobar estado 422 y `error.code`
      `cart_invalid`, y que no sale ninguna petición a `…/payments`.
- [ ] 6.2 `e2e/styles.spec.ts`, «Página hostil»: el escenario dice que el
      tamaño de letra del botón «Continuar» es el del widget; el test solo
      comprueba que no es `40px`. Medir el mismo botón en `/` y comparar que
      en `/pruebas/hostil` da exactamente el mismo valor.
- [ ] 6.3 `shop.spec.ts`, «Compra aprobada»: «Pagado» se busca en todo el
      `body`; cualquier otro pedido pagado lo cumple. Buscarlo en la fila del
      pedido (`getByRole('row')` filtrada por el enlace con su número).
- [ ] 6.4 Borrar `e2e/global-setup.ts` y su referencia en
      `playwright.config.ts`. Playwright arranca `webServer` antes que
      `globalSetup` (el diseño de `f1a-10` suponía lo contrario), así que
      `e2e/serve-preview.mjs` ya migra, siembra y compila. Hoy todo eso corre
      dos veces: la segunda rota otra vez la API key y recompila `dist`
      mientras `astro preview` lo está sirviendo.
- [ ] 6.5 `packages/astro/src/index.ts` escribe `.opencarrito/catalog.json` en
      `process.cwd()`. El requisito dice «en la raíz del proyecto»: guardar la
      raíz de Astro en `astro:config:setup` (`config.root`; confirma el nombre
      y el tipo en la referencia de la Integration API) y escribir ahí. Test:
      compilar con un `cwd` distinto de la raíz del sitio.
- [ ] 6.6 `packages/astro/src/sync.ts`: ante un 422 el mensaje solo dice
      `error.code=validation_failed`. El servidor manda además `error.fields`
      (producto y campo). Agregar esas entradas al mensaje, una por línea. El
      mensaje sigue sin incluir la clave. Test con un servidor de prueba que
      responde 422 con `fields`.

## 7. Listo

- [ ] 7.1 `make lint && make test`.
- [ ] 7.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 7.3 `cd web && bunx playwright test` y `make e2e-shop`.
- [ ] 7.4 Base nueva: crear una base vacía, `go run ./cmd/migrate`, arrancar el
      servidor y entrar al panel. Pegar la salida de la migración en el PR.
- [ ] 7.5 Base existente: sobre una base migrada **antes** de este change,
      `go run ./cmd/migrate` no aplica nada nuevo y el servidor arranca.
- [ ] 7.6 En el PR: lista de archivos de test eliminados y de tests adaptados.
- [ ] 7.7 `openspec validate f1a-11-retirar-ejemplos --strict`.
- [ ] 7.8 CI en verde.
