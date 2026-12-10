# Tasks

Antes de empezar lee `docs/adr/0012-webhooks-salientes.md`, `docs/outbox.md`,
`internal/feature/ordermail/ordermail.go` (modelo del gancho),
`internal/feature/payment/credentials_postgres.go` (modelo del secreto cifrado)
e `internal/feature/apikey/handler.go` (modelo de «se muestra una vez»).

Este change comparte archivos con `f1a-11-retirar-ejemplos` y con
`f1b-01-acciones-pedido`. Mezcla `main` antes de empezar y antes de pedir revisión.

## 1. Firma, cuerpo y protección

- [x] 1.1 `sign.go` y `sign_test.go`: «Vector conocido» (la firma exacta de
      `design.md`), «Cuerpo alterado».
- [x] 1.2 `event.go`: `Envelope`, `NewOrderPaid`, y el evento `webhook.test`.
      Tests con archivo golden en `testdata/`: «Pedido con despacho», «Retiro
      en tienda», «Sin el token».
- [x] 1.2b Regla de tamaño de `design.md`, con los dos escenarios de «Un
      pedido grande no impide confirmar el pago» (el primero, además, de punta
      a punta en 3.5: el pedido queda `paid`).
- [x] 1.3 `guard.go`: `ValidateURL` y `DialControl`. Test con la tabla de
      `design.md` y cada escenario de «Validación de la dirección».
- [x] 1.4 `internal/platform/config`: `WebhookAllowPrivateHosts`
      (`WEBHOOK_ALLOW_PRIVATE_HOSTS`), con test; línea en `.env.example`.

## 2. Destinos

- [ ] 2.1 `migrations/345_webhook_endpoints.sql`; catálogo y golden de `migrateall`.
- [ ] 2.2 `endpoint.go`, `endpoint_postgres.go`. Tests contra Postgres:
      «Regenerar», «En la base de datos», y aislamiento por organización.

## 3. Entrega

- [ ] 3.1 `deliver.go`. Tests con `httptest`: cabeceras enviadas, «Entregado»,
      «Redirección» (el segundo servidor no recibe nada), «No responde» (con
      un tiempo de espera corto inyectado), y con la protección activa contra
      un `httptest.Server`: no llega ninguna petición («Nombre que resuelve a
      la máquina local»).
- [ ] 3.2 `sender.go`: cada fila de la tabla de resultados de `design.md`,
      «Dirección corregida entre intentos», «Deshabilitado con entregas
      pendientes», «Registros» (captura `slog` y comprueba que no aparecen el
      secreto, la firma ni la ruta).
- [ ] 3.3 `hook.go`: escenarios de «Destino por tienda y por modo» y de
      «Evento order.paid», «Mensaje encolado».
- [ ] 3.4 Conexión en `cmd/api/main.go` como dice `design.md`.
- [ ] 3.5 Test de integración en `internal/feature/webhook` contra Postgres,
      de punta a punta: reconciliar un pago aprobado con la pasarela simulada,
      ejecutar el trabajador del outbox, y comprobar en un `httptest.Server`
      que llegó una petición cuya firma verifica con el secreto mostrado al
      crear el destino. Luego «Error del servidor», «Se agotan los intentos» y
      «Reintento».

## 4. Outbox

- [ ] 4.1 `ListByOrg` y `RetryByOrg` en `internal/feature/outbox`, con tests
      contra Postgres: «Entrega de otra organización», «Lista de entregas»,
      «Correos no aparecen», «Entrega ya hecha». No cambies el trabajador.
- [ ] 4.2 `docs/outbox.md`: nombra el canal `webhook` y enlaza `docs/webhooks.md`.

## 5. Panel

- [ ] 5.1 `permissions.go` (`webhook.manage`), `permission/legacy.go` (solo
      admin), `web/lib/permissions.ts`.
- [ ] 5.2 `handler_settings.go`, `routes.go`, `dto.go`; montar en `router.go`.
      Constantes de auditoría y etiquetas en `web/lib/audit.ts`.
- [ ] 5.3 Tests de handler: «Usuario sin el permiso», «Primera vez»,
      «Después» (el secreto no está en las props), «Sin destino», «Secreto
      regenerado», modo inválido → 404, y que el cuerpo se lee como formulario
      y como JSON.
- [ ] 5.4 `web/lib/webhooks.ts` (textos de estado) y su test;
      `web/pages/Settings/Webhooks.tsx`; sección en `web/lib/settings-nav.ts`.
- [ ] 5.5 `web/e2e/webhooks.spec.ts`: la prueba levanta un servidor HTTP local
      dentro del propio test; guarda su dirección como destino de prueba, ve
      el secreto una vez, recarga y ya no lo ve; envía el evento de prueba y
      comprueba que la página dice «respondió 200» **y** que el servidor
      recibió un `POST` con las tres cabeceras y una firma que verifica con el
      secreto mostrado. Luego hace que el servidor responda 500 y comprueba
      «respondió 500».

## 6. Documentación

- [ ] 6.1 `docs/webhooks.md` con todo lo que lista `design.md`. El ejemplo de
      verificación a mano MUST ejecutarse en un test (o copiarse de uno) para
      que no quede desactualizado.
- [ ] 6.2 `README.md`: agrega el webhook a la lista de lo que ya funciona.

## 7. Listo

- [ ] 7.1 `make lint && make test`.
- [ ] 7.2 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 7.3 `cd web && bunx playwright test`.
- [ ] 7.4 Capturas en el PR: la página con el secreto recién creado, la página
      después, el resultado del evento de prueba y la lista de entregas con
      una fallida.
- [ ] 7.5 `openspec validate f1b-02-webhook-pedido-pagado --strict`.
- [ ] 7.6 CI en verde.
