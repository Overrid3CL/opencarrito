# ADR-0007: Núcleo de pagos: consulta autoritativa y transiciones bajo bloqueo

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

Después de que el comprador paga, el servidor se entera por tres vías que
llegan en cualquier orden, repetidas o nunca: la notificación de la pasarela,
el retorno del navegador y una revisión periódica propia. Si cada vía actualiza
el pedido por su cuenta aparecen pedidos pagados dos veces o nunca.

## Decisión

### Una sola operación cambia estados

Las tres vías llaman a la misma función, `Reconcile(paymentID)`. Ninguna otra
parte del código cambia el estado de un pago ni marca un pedido como pagado.

```
Reconcile(paymentID):
  1. Leer el pago, sin bloqueo.
  2. Consultar el estado a la pasarela (Gateway.Fetch).   ← fuera de toda transacción
  3. BEGIN
     SELECT … FROM payments WHERE id = $1 FOR UPDATE
     Si el estado observado no produce una transición válida → no hacer nada.
     Aplicar la transición.
     Si pasa a paid: comprobar monto y moneda contra el pedido,
                     marcar el pedido, encolar los correos en el outbox.
     Registrar el evento en payment_events.
     COMMIT
```

### Reglas

1. **Nunca se confía en el contenido de una notificación ni del retorno.** Solo
   sirven de aviso para ejecutar `Reconcile`.
2. **Nunca se llama a la pasarela dentro de una transacción.**
3. **Las URLs de notificación y de retorno llevan el id del pago.** Así se
   conoce la tienda y el pago sin interpretar el cuerpo:
   `POST /api/hooks/{gateway}/{payment_id}` y
   `…/orders/{token}/payments/{payment_id}/return`.
4. **Transiciones permitidas del pago:**

   | Desde | Hacia |
   |---|---|
   | `created` | `pending`, `failed` |
   | `pending` | `paid`, `failed`, `cancelled`, `expired` |
   | `failed`, `cancelled`, `expired` | `paid` |
   | `paid` | ninguna en F1a |

   Si la pasarela dice que cobró, el dinero existe: `paid` gana aunque el pago
   estuviera vencido.
5. **Monto o moneda distintos, o pedido ya pagado por otro intento:** el pago
   queda `paid`, el pedido **no** pasa a `paid` y se marca `needs_review` con el
   motivo. No se envía confirmación al comprador.
6. **Un solo pago abierto por pedido**, garantizado por un índice único parcial.
7. **Revisión periódica:** un job consulta los pagos `pending` y vence los que
   pasaron su plazo. Cubre notificaciones perdidas y pestañas cerradas.
8. Todo efecto del paso a `paid` ocurre en la misma transacción y es idempotente
   por clave (outbox, ADR-0008).

### Contrato del adaptador

Una pasarela implementa una interfaz mínima: crear el cobro y consultar su
estado. El adaptador **no** decide estados del pedido ni toca la base de datos.
La interfaz exacta está en el `design.md` de `f1a-04-pagos`.

Las capacidades que algunas pasarelas necesitan más adelante (confirmar el
cobro al volver, reembolsar, cobros recurrentes) se agregan como **interfaces
opcionales** que el núcleo detecta, no ampliando la interfaz base.

### Credenciales

Las credenciales de pasarela se guardan por organización y por modo, cifradas
con AES-256-GCM. La clave maestra llega por la variable `OPENCARRITO_SECRETS_KEY`
y es obligatoria en producción. Las credenciales nunca se devuelven por la API
ni se escriben en logs; el panel solo muestra si están configuradas.

## Consecuencias

- Repetir una notificación, recargar la página de retorno o correr el job al
  mismo tiempo produce el mismo resultado.
- Cada vía cuesta una consulta a la pasarela. Es aceptable y es lo que hace
  seguro al sistema.
- Agregar una pasarela es un paquete nuevo y una línea de registro.

## Alternativas descartadas

- **Tabla de eventos entrantes como mecanismo de idempotencia:** no funciona con
  pasarelas que no envían un identificador de evento. `payment_events` existe
  solo como bitácora.
- **Consultar a la pasarela con la fila bloqueada:** una pasarela lenta
  agotaría las conexiones a la base de datos.
