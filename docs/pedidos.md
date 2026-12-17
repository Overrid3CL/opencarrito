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

## Cupones

Un pedido puede llevar un cupón (`orders.coupon_id`, `orders.coupon_code`) y
guarda su descuento en `discount_total`. El total es
`subtotal − discount_total + shipping_total`; el cupón no descuenta el despacho.
Editar o deshabilitar el cupón después no cambia pedidos ya creados.

**Usos.** El tope de usos no es un contador: un uso es un pedido del cupón, en
el mismo modo (real o prueba), que está `paid` o que está `pending_payment` y
aún no vence (`expires_at` en el futuro). Un pedido vencido o cancelado deja de
contar solo. Al crear un pedido con cupón, la fila del cupón se bloquea
(`SELECT … FOR UPDATE`) dentro de la transacción, así que dos compras del
último uso se atienden una tras otra.

**Fechas.** El panel ingresa y muestra las fechas de vigencia en la hora de
Chile (`America/Santiago`); en la base se guardan en UTC.

**Limitación conocida.** Un pedido `pending_payment` que vence libera su uso del cupón. Si su pago se confirma después del vencimiento, el cupón puede quedar con más usos pagados que `max_uses`. Es coherente con la definición de uso del diseño y se acepta en F1b; no hay arreglo previsto.

## Datos de factura

La tienda decide si ofrece factura (`stores.invoice_enabled`, Configuración →
Tienda; apagada por defecto). Con ella encendida, el comprador elige en el paso
Datos del widget, en el grupo «Tipo de documento», entre «Boleta» (elegida al
entrar) y «Factura». Con «Factura» el pedido trae `invoice` (razón social, RUT,
giro y dirección con región y comuna) y se guarda en `orders.invoice` con el RUT
normalizado y la comuna con su nombre en la lista de Opencarrito y su código.
Opencarrito no emite el documento: guarda los datos para que el comerciante
emita la factura en su sistema.

Un pedido sin `invoice` (`orders.invoice` nulo, `invoice: null` en el webhook)
va con boleta: el comprador eligió «Boleta» o la tienda no ofrece factura.
Opencarrito tampoco emite la boleta.

Los datos de factura no cambian ningún total, no se escriben en los registros
(`log`), no salen en la respuesta pública del pedido y no se pueden corregir
después de crear el pedido. Se muestran en el detalle del pedido, en el correo
al comerciante y en `invoice` del webhook `order.paid`; la lista de pedidos
los marca con «Factura» y filtra con `?invoice=1`.
