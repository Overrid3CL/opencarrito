# Tasks

## 1. Compra de prueba (autor del proyecto)

- [ ] 1.1 Tener credenciales del ambiente de pruebas de Flow. Guardarlas en
      Configuración → Pagos, modo de prueba, y habilitar Flow.
- [ ] 1.2 Hacer la compra siguiendo «Cómo se hace la compra» de `design.md`.
- [ ] 1.3 Pegar en el issue la evidencia de «Evidencia» de `design.md`, sin
      credenciales, firmas ni correos reales, y anotar cualquier cosa que no
      haya ocurrido como dice `docs/pasarelas/flow.md`.

- [ ] 1.4 Iniciar un segundo pago con Flow y **no** pagarlo. Pasados 30
      minutos, anotar en el issue qué `status` devuelve `getStatus` (queda en
      `payment_events.provider_status` y en los logs). `docs/pasarelas/flow.md`
      no lo sabe: si Flow devuelve un valor fuera de 1 a 4, el adaptador lo
      trata como error y el pago queda `pending` para siempre. Se corrige en
      la sección 2.

Si la compra no terminó con el pedido `paid`, **no** sigas con la sección 3:
primero se corrige en la sección 2 y se repite la compra.

## 2. Corregir lo que difiera

- [ ] 2.1 Por cada diferencia anotada en 1.3: corregir `docs/pasarelas/flow.md`
      con su fuente, el servidor de prueba de `flow_test.go`, agregar un test que
      falle por esa diferencia y corregir el adaptador. Si no hubo diferencias,
      marcar esta tarea y decirlo en el PR.
- [ ] 2.2 Si una diferencia obliga a cambiar `payment.Gateway`,
      `payment.CreateInput` o el contrato público, **detente** y pregunta en el issue.

## 3. Quitar el bloqueo

- [ ] 3.1 Borrar `LiveReady` de `internal/feature/payment/gateway/flow/flow.go`.
- [ ] 3.2 En `handler_settings_test.go`, reemplazar los tests de «Flow sin modo
      real hasta la compra de prueba» por los de «Habilitar Flow en modo real» y
      «Aviso retirado del panel». Los tests de «Modo real solo para pasarelas
      verificadas» (con la pasarela de prueba) **no** se tocan.
- [ ] 3.3 Reescribir la sección «Estado de verificación» de
      `docs/pasarelas/flow.md` con el formato de `design.md` y los datos de 1.3.

## 4. Listo

- [ ] 4.1 `make lint && make test`.
- [ ] 4.2 `git grep -n "LiveReady" -- internal/feature/payment/gateway/flow/` no
      devuelve nada.
- [ ] 4.3 `openspec validate f1a-12-verificar-flow --strict`.
- [ ] 4.4 CI en verde.
- [ ] 4.5 El PR lleva las capturas de 1.3.
