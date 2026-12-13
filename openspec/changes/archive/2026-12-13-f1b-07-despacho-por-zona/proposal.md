# Proposal

## Why

Un costo fijo de despacho para todo Chile obliga al comerciante a elegir entre
perder plata en los envíos lejanos o cobrar de más en los cercanos. El PRD
pide para F1b «despacho por región y comuna con tramos de peso».

Para cobrar según la comuna, la comuna tiene que ser un dato confiable. Eso
lo deja resuelto `f1b-09-comunas`: lista oficial, validación en el pedido y
selector en el checkout.

## What Changes

- **La cotización recibe el destino** (región y comuna) y lo valida igual
  que el pedido.
- **Peso de los productos**: `weight_grams` en el catálogo y
  `data-item-weight` en el botón.
- **Zonas de despacho** en el panel (Configuración → Despacho): cada zona
  agrupa regiones completas y comunas, y tiene una tabla de tarifas por
  tramos de peso. La comuna manda sobre la región.
- **Modo de despacho de la tienda**: costo fijo (como hoy) o por zonas.
- **Cálculo**: en modo por zonas, el despacho es la tarifa de la zona del
  destino para el peso del carrito. Sin zona o sin tramo, no se puede
  despachar a ese destino.
- **El pedido guarda** la zona y el peso con que se calculó.

**Fuera de alcance:** integración con transportistas (cotizar, generar
etiquetas, seguimiento); varias opciones de envío para un mismo destino
(normal y express); despacho gratis sobre cierto monto; peso por opción;
dimensiones y peso volumétrico; despacho fuera de Chile.

**Depende de:** `f1b-06-cupones` y `f1b-09-comunas`.

## Capabilities

### New Capabilities

- `despacho-por-zona`: zonas, tarifas por peso y el cálculo del despacho.

### Modified Capabilities

- `comunas`: la regla de la comuna vale también para la cotización.
- `pedidos`: el costo de envío puede salir de una zona; el orden de las
  validaciones incluye el destino.
- `api-publica`: la configuración pública informa el modo de despacho.

## Impact

- **Contrato público**. Aditivo: `shipping.address` en `QuoteRequest`;
  `shipping.delivery.mode` en `Config`; error
  `422 shipping_destination_unavailable`. **No aditivo** (ADR-0013, punto
  12): `shipping.delivery.cost` puede ser `null`.
- **API privada**: `weight_grams` en el catálogo.
- **Base de datos**: migraciones `365` (modo de despacho de la tienda), `366`
  (zonas, áreas y tarifas), `367` (peso en el catálogo) y `368` (zona y peso
  en el pedido).
- **Widget**: la cotización lleva el destino; mensajes cuando no hay
  despacho a la comuna.
- **`@opencarrito/astro`**: lee `data-item-weight`. Sube la versión menor.
- **Cuerpo del webhook**: zona y peso.
- **Sin dependencias nuevas.**
