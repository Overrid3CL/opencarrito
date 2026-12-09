# Tasks

## 1. Outbox

- [x] 1.1 `internal/feature/outbox/drivers.go`: cuerpos HTML como HTML. Tests de
      los dos escenarios de «Cuerpos HTML enviados como HTML» con un `mail.Mailer`
      de prueba que captura el `mail.Message`.

## 2. Renderizado

- [x] 2.1 `internal/feature/order`: `ItemsTx` con test.
- [x] 2.2 `internal/feature/ordermail/{view.go,render.go}` y las dos plantillas.
- [x] 2.3 `render_test.go`: escenarios «Pedido con despacho», «Pedido con retiro»,
      «Tienda con correo de avisos», «Tienda sin correo de avisos», «Pedido de
      prueba», «Nombre con HTML» y «Sin recursos externos ni token». Además un
      caso con todos los campos opcionales vacíos y otro con nombres de 120 caracteres.
- [x] 2.4 Archivos dorados en `testdata/` para el correo del comprador y el del
      comerciante del escenario «Pedido con despacho»; el test compara byte a byte
      y se regenera con `-update`.

## 3. Encolado

- [ ] 3.1 `ordermail.go`: `Service` y `PaidHook`.
- [ ] 3.2 Tests contra Postgres: «La transacción se revierte» (hacer `Rollback` y
      contar `outbound_messages`) y «Encolado repetido».
- [ ] 3.3 `cmd/api/main.go`: registrar el hook.
- [ ] 3.4 Test de integración con el router completo y la pasarela simulada:
      pagar un pedido deja exactamente dos filas en `outbound_messages` con las
      claves esperadas; pagar con monto distinto («Pedido marcado para revisión») no deja ninguna.

## 4. Listo

- [ ] 4.1 `make lint && make test`.
- [ ] 4.2 Comprobación manual con `MAIL_DRIVER=log`: completar una compra con la
      pasarela simulada y pegar en el PR las dos líneas de log del envío. Adjuntar
      una captura de cada correo renderizado en un navegador (abrir los archivos de `testdata/`).
- [ ] 4.3 `openspec validate f1a-06-correos --strict`.
- [ ] 4.4 CI en verde.
