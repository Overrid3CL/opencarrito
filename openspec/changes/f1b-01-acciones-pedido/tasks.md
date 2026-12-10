# Tasks

Antes de empezar lee `internal/feature/payment/service_reconcile.go` (cómo se
toma el pedido con `GetForUpdate` y cómo corren los ganchos dentro de la
transacción), `internal/feature/payment/handler_settings.go` (modelo de una
acción con formulario en el panel) e `internal/feature/ordermail/` completo.

Este change comparte archivos con `f1a-11-retirar-ejemplos` (`cmd/api/main.go`,
`permission/legacy.go`, `web/lib/permissions.ts`, catálogo de migraciones). Si
ese change ya está en `main`, mezcla `main` antes de empezar.

## 1. Datos y servicio

- [x] 1.1 `migrations/340_order_fulfillment.sql` tal como está en `design.md`;
      catálogo y golden de `internal/platform/migrateall`. No edites `320_orders.sql`.
- [x] 1.2 Campos nuevos en `Order` (`model.go`) y en todas las lecturas del
      repositorio; métodos de repositorio para cancelar, marcar la entrega y
      guardar el seguimiento, todos con `org_id` en el `WHERE`.
- [x] 1.3 `actions.go`: `Cancel`, `Fulfill`, `UpdateTracking`, `OnCancelled`,
      `OnFulfilled`, `SetAudit`, validación de `Tracking` y del motivo.
- [x] 1.4 Constantes de auditoría en `internal/platform/audit/actions.go` y sus
      etiquetas en `web/lib/audit.ts`.
- [x] 1.5 `actions_test.go` contra Postgres: todos los escenarios de «Cancelar
      un pedido», «Cancelar exige haber visto el estado actual», «Marcar la
      entrega», «Datos de seguimiento», «Corregir el seguimiento», «Registro de
      auditoría», y que un gancho que falla revierte el cambio («Si el correo
      no se puede encolar»).
- [x] 1.6 En `internal/feature/payment`, **solo tests nuevos** (no cambies el
      código): «Pagos intactos», «Cancelación y pago casi a la vez» y «Pedido
      cancelado no admite pagos nuevos». Si alguno falla, detente y avisa en el
      PR: significaría que el núcleo de pagos no hace lo que este diseño supone.
- [x] 1.7 Test de concurrencia: `Cancel` y la reconciliación de un pago
      aprobado del mismo pedido, lanzados a la vez 50 veces con `-race`. Cada
      vez el resultado MUST ser uno de dos: pedido `paid` y cancelación
      rechazada con `ErrStale`, o pedido `cancelled` marcado para revisión.
      Nunca un pedido `cancelled` sin marca con un pago `paid`.
- [x] 1.8 `isolation_test.go`: «Pedido de otra organización» para las tres acciones.

## 2. Panel: servidor

- [x] 2.1 `PermManage` en `permissions.go`; clave en `permission/legacy.go`
      (solo admin) y en `web/lib/permissions.ts`.
- [x] 2.2 `handler_actions.go` y las tres rutas en `routes.go`.
- [x] 2.3 `dto_panel.go`: campos de entrega, seguimiento y cancelación, y `can`.
      `list.go`: filtro `Fulfillment` y campos nuevos de `ListRow`.
- [x] 2.4 `handler_actions_test.go`: «Usuario que solo puede ver», las cuatro
      filas de la tabla de respuestas de `design.md`, y que el cuerpo se lee
      como formulario y como JSON. Test de `can` para cada combinación de
      estado, entrega, método y permiso.
- [x] 2.5 `list_test.go`: «Por despachar», «Entregados», «Entrega inválida».
- [x] 2.6 En `handler_panel_test.go`, reemplaza el test «Sin rutas de
      escritura» por uno que compruebe que `PUT`, `PATCH` y `DELETE` sobre
      `/orders/{id}` siguen respondiendo 404 o 405. (La spec retira ese
      requisito: no es un test borrado para pasar CI.)

## 3. Correos

- [x] 3.1 Plantillas `buyer_fulfilled.html` y `buyer_cancelled.html`;
      `render.go` con una función por correo; `FulfilledHook` y `CancelledHook`
      en `ordermail.go`; registrarlos en `cmd/api/main.go`.
- [x] 3.2 Tests de render con archivos golden en `testdata/`: cada escenario de
      «Correo de pedido despachado», «Correo de pedido cancelado» y «Reglas
      comunes de los correos nuevos».
- [x] 3.3 Test de los ganchos: «Sin aviso», «Retiro en tienda», «Dos veces»
      (la clave de idempotencia impide el segundo correo).

## 4. Panel: páginas

- [x] 4.1 `web/lib/orders.ts`: etiquetas de entrega según el método, y su test.
- [x] 4.2 `Orders/Show.tsx` con `CancelDialog.tsx` y `FulfillDialog.tsx`, como
      describe `design.md`. Formularios con `useForm` y objetos simples.
- [x] 4.3 `Orders/Index.tsx`: columna «Entrega» y filtro «Entrega».
- [x] 4.4 Prueba de punta a punta nueva en `examples/astro-basic/e2e/order-actions.spec.ts`
      (no edites `shop.spec.ts`): comprar con la pasarela simulada, abrir el
      pedido en el panel, marcarlo como despachado con número de seguimiento,
      ver «Despachado» y el número en el detalle, y verlo en
      `/orders?mode=test&fulfillment=fulfilled`. Una segunda compra: cancelarla
      y ver «Cancelado» y el motivo. Las afirmaciones se hacen sobre la fila o
      la sección del pedido creado, no sobre la página entera.

## 5. Documentación

- [x] 5.1 `docs/pedidos.md` (créalo si no existe): estados de pago y de
      entrega, qué hace y qué no hace cancelar, y los dos correos.
- [x] 5.2 `README.md`: agrega las acciones a la lista de lo que ya funciona.

## 6. Pendientes de la revisión de `f1a-11-retirar-ejemplos` y `f1b-03-publicar-astro`

Restos chicos que no impedían mezclar esos PR. No cambian comportamiento.

- [ ] 6.1 `internal/feature/home`: `Repository` quedó como `interface{}` y
      `postgresRepository` sin métodos. Bórralos y quita el parámetro del
      servicio (`_ = s.repo`, `_ = ctx`, `_ = sc` incluidos).
- [ ] 6.2 `web/lib/semantic-styles.ts` (`semanticAiIcon`) y el token
      `--ai-accent` de `web/app.css`: eran del asistente. Bórralos si
      `grep -rn "ai-accent\|semanticAiIcon" web --exclude-dir=node_modules`
      no muestra otro uso.
- [ ] 6.3 `docs/industrias-y-terminologia.md` todavía nombra `/clients`,
      `useClientLabels()` y `web/pages/Clients/labels.ts`, que ya no existen.
      Reescribe esos ejemplos con lo que hay hoy; si un término ya no se usa en
      ninguna pantalla, dilo en vez de inventar un ejemplo.
- [ ] 6.4 `skills/deferred-tabs/SKILL.md` («Reference implementation») y
      `.claude/skills/go-test-guard/SKILL.md` (lista de specs E2E) apuntan a
      archivos y rutas eliminados. Actualízalos o quita la referencia.
- [ ] 6.5 `packages/astro/scripts/pack-smoke.mjs`: cuando una comprobación
      falla, deja `opencarrito-astro-<versión>.tgz` en `packages/astro/`.
      Bórralo también en ese camino y agrega `/packages/astro/*.tgz` a `.gitignore`.

## 7. Listo

- [ ] 7.1 `make lint && make test`.
- [ ] 7.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 7.3 `cd web && bunx playwright test` y la suite de `examples/astro-basic`.
- [ ] 7.4 Capturas en el PR: detalle con las acciones, los dos diálogos, detalle
      despachado con seguimiento, detalle cancelado, listado con la columna.
- [ ] 7.5 `openspec validate f1b-01-acciones-pedido --strict`.
- [ ] 7.6 CI en verde.
