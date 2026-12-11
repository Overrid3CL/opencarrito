# Proposal

## Why

Las cuatro funcionalidades que siguen (opciones con precio, cupones, despacho
por zona, datos de factura) cambian el total de un pedido con reglas que el
widget no puede ni debe conocer. Hoy el widget calcula el total por su cuenta.
Antes de agregar la primera regla nueva hace falta que el total lo calcule un
solo lugar y que el widget pueda preguntarlo.

Este change no agrega nada que el comprador note. Deja la base sobre la que
los cuatro siguientes agregan una regla cada uno
([ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md)).

## What Changes

- **Una sola calculadora**: `pricing.Compute` reemplaza a `CheckCart` + `Total`
  como única entrada del paquete. La usan la cotización y la creación del
  pedido por el mismo camino.
- **`POST /api/public/v1/quotes`**: recibe los productos y el método de
  entrega, y devuelve las líneas y los totales. No guarda nada.
- **`discount_total` en los totales** del pedido, de la cotización, de
  `error.preview`, del panel y del cuerpo del webhook. Vale 0 hasta que
  existan los cupones.
- **El Resumen del widget muestra los números de la cotización** y envía su
  `total` como `expected_total`. El widget deja de calcular el total.

**Fuera de alcance:** opciones, cupones, tarifas por zona y datos de factura
(cada uno tiene su change); guardar cotizaciones o carritos en el servidor;
mostrar una fila «Descuento» (llega con los cupones).

**Depende de:** `f1b-01-acciones-pedido` y `f1b-02-webhook-pedido-pagado`.

## Capabilities

### New Capabilities

- `cotizacion`: calcular el detalle y el total de un carrito sin crear un
  pedido.

### Modified Capabilities

- `pedidos`: los totales incluyen `discount_total`.
- `widget-checkout`: los montos del Resumen vienen de la cotización.

## Impact

- **Contrato público** (`docs/contracts/public-api.openapi.yaml`): ruta nueva
  `POST /quotes`; campo nuevo y obligatorio `discount_total` en `OrderTotals`.
  Es aditivo para quien lee.
- **Base de datos**: migración `350`, que agrega `orders.discount_total` y
  reemplaza la restricción del total.
- **Configuración**: variable nueva `PUBLIC_QUOTE_RATE_LIMIT_PER_MIN`
  (por defecto 60).
- **Widget**: una petición más al llegar al Resumen.
- **Cuerpo del webhook `order.paid`**: campo nuevo `discount_total`.
- **Sin dependencias nuevas.**
