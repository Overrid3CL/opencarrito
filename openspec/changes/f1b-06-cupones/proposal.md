# Proposal

## Why

Un código de descuento es la promoción más simple que puede hacer una tienda
chica: lo pone en una historia de Instagram o lo manda por correo. El PRD lo
pide para F1b («cupones de código»).

## What Changes

- **Cupones en el panel**: página «Cupones» para crear, editar y habilitar o
  deshabilitar códigos. Un cupón descuenta un porcentaje (1 a 100) o un monto
  fijo, y puede tener compra mínima, tope de usos y fechas de vigencia.
- **Cupón en el checkout**: en el Resumen, «¿Tienes un cupón?». El descuento
  lo calcula la cotización y se ve antes de pagar.
- **Cupón en el pedido**: el pedido guarda el código y el descuento. El uso
  se cuenta al crear el pedido, con bloqueo, y se libera si el pedido vence o
  se cancela.
- **Se ve en todas partes**: pedido público, detalle del pedido en el panel,
  correos y cuerpo del webhook.

**Fuera de alcance:** más de un cupón por pedido; cupones que descuentan el
despacho o lo dejan gratis; cupones limitados a ciertos productos o a un
comprador; tope de usos por comprador; descuentos automáticos sin código;
borrar cupones (se deshabilitan).

**Depende de:** `f1b-05-variantes`.

## Capabilities

### New Capabilities

- `cupones`: códigos de descuento, desde el panel hasta el pedido.

### Modified Capabilities

- `pedidos`: el orden de las validaciones incluye el cupón.

## Impact

- **Contrato público**: `coupon` en `QuoteRequest` y `CreateOrderRequest`;
  `coupon` en `Quote` y en `Order`; error nuevo `422 coupon_invalid`.
  Aditivo.
- **Base de datos**: migración `360` (tabla `coupons`) y `361` (columnas
  `coupon_id` y `coupon_code` en `orders`).
- **Permisos**: `coupon.manage`, que reciben los administradores.
- **Panel**: entrada «Cupones» en la navegación.
- **Auditoría**: `coupon.created`, `coupon.updated`, `coupon.enabled`,
  `coupon.disabled`.
- **Cuerpo del webhook**: `coupon` en el pedido.
- **Sin dependencias nuevas.**
