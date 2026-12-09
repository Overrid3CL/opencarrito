# Tasks

Antes de empezar lee `internal/feature/client/handler.go` (método `Index`) y
`web/pages/Clients/Index.tsx`: son el modelo de un listado con filtros en esta base.

## 1. Lecturas

- [x] 1.1 `internal/feature/order/list.go` y la consulta en el repositorio. Tests
      contra Postgres de «Listado de pedidos», «Separación por modo» y cada
      escenario de «Filtros y búsqueda» (incluida una búsqueda con `%` y `_` literales).
- [x] 1.2 `internal/feature/payment/panel.go`: `ListByOrder` y `ListForPanel`. Test
      de «Pedido con un intento fallido y uno pagado».
- [x] 1.3 `isolation_test.go` de `order` y de `payment`: escenarios de
      «Aislamiento entre organizaciones».

## 2. Servidor

- [x] 2.1 `permissions.go`; claves en `permission/legacy.go` (admin y member) y
      `web/lib/permissions.ts`.
- [x] 2.2 `handler_panel.go`, `dto_panel.go`, `routes.go`; montar en `router.go`;
      pasar `paymentFeature.Service` como `PaymentLister` en `cmd/api/main.go`.
- [x] 2.3 Tests de handler: «Usuario sin el permiso», «Estado inválido», «Pedido
      de otra organización», «Sin rutas de escritura», y las props de `Show` para
      «Pedido pagado con despacho» y «Pedido sin intentos».
- [x] 2.4 `internal/feature/order/handler_public.go`: antes de cada
      `httpx.WriteAPIInternalError`, registrar el error con `slog.Error` (con la
      ruta ya pasada por `redact.Path`; nunca el token). Hoy un 500 de la API de
      pedidos no deja rastro en los logs. Test que captura la salida de `slog`.

## 3. Panel

- [x] 3.1 `web/lib/orders.ts` con la tabla de textos de `design.md` y su test.
- [x] 3.2 `web/pages/Orders/Index.tsx`: tabla, selector de modo, filtros,
      búsqueda, paginación, estado vacío.
- [x] 3.3 `web/pages/Orders/Show.tsx`: cabecera, aviso de revisión, aviso de
      prueba, líneas, totales, comprador, entrega, pagos con su bitácora.
- [x] 3.4 Menú lateral y migas de pan.
- [x] 3.5 Prueba de punta a punta en `web/e2e/orders.spec.ts`: entrar con el login
      de desarrollo, abrir `/orders` y `/orders?mode=test` y ver el estado vacío
      con su enlace a Configuración → Tienda. La prueba con un pedido real en el
      listado llega en `f1a-10-astro`, que trae los datos de ejemplo.

## 4. Listo

- [ ] 4.1 `make lint && make test`.
- [ ] 4.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 4.3 `cd web && bunx playwright test`.
- [ ] 4.4 Capturas del listado y del detalle (con aviso de revisión) en el PR.
- [ ] 4.5 `openspec validate f1a-07-panel-pedidos --strict`.
- [ ] 4.6 CI en verde.
