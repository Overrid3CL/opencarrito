# Tasks

Lee `docs/adr/0007-nucleo-de-pagos.md` antes de empezar. Si algún paso de
`design.md` te parece mejorable, **no lo cambies**: dilo en el issue.

## 1. Datos y tipos

- [x] 1.1 `migrations/330_payments.sql` con el esquema de `design.md`; `payment.go`
      con `Migrations()` y `New`; registrar en `migrateall/catalog.go` (después de
      `order.Migrations()`) y regenerar el golden.
- [x] 1.2 `gateway.go`, `registry.go`, `model.go`, `errors.go` con las firmas
      exactas de `design.md`. Tests del registro: ids duplicados, id vacío, orden de
      `EnabledGateways`.
- [x] 1.3 `transitions.go` y `transitions_test.go`: un caso por fila de la tabla de
      `design.md`, recorriendo **todas** las combinaciones de estado actual ×
      estado observado × vencido (6 × 5 × 2 = 60 casos).
- [x] 1.4 `repository.go`, `repository_postgres.go`. Tests contra Postgres,
      incluido que insertar un segundo pago abierto para el mismo pedido falla por
      el índice único.

## 2. Pasarela simulada

- [x] 2.1 `gateway/fake/fake.go`: `Gateway`, `ConfigSource` y los ayudantes de test.
- [x] 2.2 `gateway/fake/page.go`: página y `Mount`.
- [x] 2.3 `fake_test.go`: escenarios de `specs/pasarela-simulada/spec.md`
      («Aprobar», «Rechazar y cancelar», «Antes de elegir», «Cobro inexistente»,
      «Monto distinto», «Clave real en desarrollo»).

## 3. Iniciar un pago

- [x] 3.1 `request.go` y `service_start.go` con los nueve pasos de `design.md`.
- [x] 3.2 Tests de servicio para los requisitos «Iniciar un pago», «Condiciones
      para iniciar un pago», «Un solo pago abierto por pedido» y «Fallo de la
      pasarela al crear el cobro».
- [x] 3.3 Test «Peticiones simultáneas»: diez goroutines; un solo pago y
      `fake.CreateCalls() == 1`. Correr con `-race`.

## 4. Reconciliar

- [x] 4.1 `service_reconcile.go` con los pasos de `design.md` y `OnPaid`.
- [x] 4.2 Tests para «Reconciliación como única vía de cambio», «Un cobro
      confirmado siempre se registra» y «Cobros que no calzan requieren revisión».
- [x] 4.3 `concurrency_test.go`: «Veinte reconciliaciones simultáneas» (un hook
      que cuenta sus ejecuciones debe terminar en 1) y «La fila no está bloqueada
      durante la consulta» (con `fake.BlockFetch`).
- [x] 4.4 Test «Una acción falla»: hook que devuelve error la primera vez.
- [x] 4.5 Test «Historia de un pago aprobado» sobre `payment_events`, y uno que
      comprueba que `detail` no contiene las claves de `GatewayConfig.Credentials`.

## 5. HTTP y tarea periódica

- [x] 5.1 `dto.go`, `handler_public.go` (`Start`, `Return`, `Hook`). Tests de
      handler para cada fila de la tabla de errores, y para los requisitos
      «Notificación de la pasarela» y «Retorno del navegador».
- [x] 5.2 `jobs.go`. Tests de «Revisión periódica» con un reloj inyectado.
- [x] 5.3 `internal/feature/order/`: `ExpireDue` con la condición nueva (tests de
      «El pedido no vence con un pago abierto») y `last_payment_status` (test de
      «Pedido con un pago rechazado»).
- [x] 5.4 `isolation_test.go`: «Pagar el pedido de otra tienda», y que
      `LastStatus` con el `org_id` de B nunca devuelve el pago de A.

## 6. Conexión

- [x] 6.1 `cmd/api/main.go` y `internal/platform/server/router.go` según
      `design.md`. Test del escenario «Producción»: con `APP_ENV=production` la
      ruta `/api/dev/fake-gateway/x` responde 404 y `fake` no está registrado.
- [x] 6.2 Tests de «Pasarelas habilitadas en la configuración pública».
- [x] 6.3 Test de integración de punta a punta en Go, con el router completo y
      sin red: configurar tienda → sincronizar catálogo → crear pedido → iniciar
      pago → `POST` a la página de `fake` con `result=approve` → seguir la
      redirección de retorno → `GET` del pedido responde `paid`.
- [x] 6.4 `TestRoutesMatchContract` sigue en verde.

## 7. Listo

- [x] 7.1 `make lint && make test` (los tests de concurrencia con `-race`).
- [x] 7.2 `grep -rn "MarkPaid(" internal/ --include=*.go | grep -v _test` muestra
      una sola llamada, en `service_reconcile.go`. Pegar la salida en el PR.
- [x] 7.3 `grep -rn "Fetch(\|\.Create(ctx, cfg" internal/feature/payment/service_*.go`:
      revisar a mano que ninguna llamada queda entre un `BeginTx` y su `Commit`.
      Declararlo en el PR.
- [x] 7.4 Comprobación manual en el navegador con la pasarela simulada: un pago
      aprobado y uno rechazado. Captura o salida en el PR.
- [x] 7.5 `openspec validate f1a-04-pagos --strict`.
- [x] 7.6 CI en verde. Los jobs `test`, `lint`, `docker` y `govulncheck` pasaron en el PR; `e2e` no corrió ahí porque el PR estaba apilado sobre otra rama, y pasó sobre `main` después de mezclar.
