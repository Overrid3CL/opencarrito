# Pedidos

## Estados de pago

`orders.status` es lo que mira el núcleo de pagos y lo que ve el widget:

| Estado | Significado |
|---|---|
| `pending_payment` | Creado; se puede pagar mientras no venza |
| `paid` | Hay un pago confirmado por la pasarela |
| `expired` | Venció sin pagar |
| `cancelled` | El comerciante lo canceló desde el panel |

## Estados de entrega

La entrega **no** es un estado del pedido. Vive en `fulfillment_status`:

| Valor | En el panel |
|---|---|
| `unfulfilled` | Pendiente (solo si el pedido está `paid`) |
| `fulfilled` | «Despachado» si es despacho, «Entregado» si es retiro |

## Cancelar

Se puede cancelar un pedido `pending_payment` o `paid` que aún no tiene la
entrega marcada. Cancelar un pedido **pagado no reembolsa**: el dinero se
devuelve desde la pasarela hasta que exista F2. El diálogo y el correo lo
advierten.

Si un pago llega después de cancelar, el pedido sigue `cancelled` y queda
marcado para revisión con `order_not_payable`.

## Correos

| Evento | Correo |
|---|---|
| Pedido despachado (con aviso) | `Tu pedido N de <tienda> va en camino` |
| Pedido cancelado (con aviso) | `Cancelamos tu pedido N de <tienda>` |

Un retiro en tienda no envía correo al marcarlo entregado. Editar el
seguimiento tampoco.
