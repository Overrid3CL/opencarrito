# Proposal

## Why

Un costo fijo de despacho para todo Chile obliga al comerciante a elegir entre
perder plata en los envíos lejanos o cobrar de más en los cercanos. El PRD
pide para F1b «despacho por región y comuna con tramos de peso».

Para cobrar según la comuna, la comuna tiene que ser un dato confiable. Hoy es
texto libre.

## What Changes

- **Lista oficial de comunas** en el servidor (346, con su código territorial
  y su región) y una ruta pública para que el widget la lea.
- **La comuna se elige de una lista** en el checkout y el servidor comprueba
  que pertenezca a la región. Vale para todas las tiendas, con costo fijo o
  por zonas.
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

**Depende de:** `f1b-06-cupones`.

## Capabilities

### New Capabilities

- `comunas`: la lista oficial de comunas de Chile y su validación.
- `despacho-por-zona`: zonas, tarifas por peso y el cálculo del despacho.

### Modified Capabilities

- `pedidos`: el costo de envío puede salir de una zona; el orden de las
  validaciones incluye el destino.
- `api-publica`: la configuración pública informa el modo de despacho.

## Impact

- **Contrato público**. Aditivo: `GET /comunas`; `shipping.address` en
  `QuoteRequest`; `shipping.delivery.mode` en `Config`; error
  `422 shipping_destination_unavailable`. **No aditivo** (ADR-0013, punto
  12): `shipping.address.comuna` debe ser una comuna de la región, y
  `shipping.delivery.cost` puede ser `null`.
- **API privada**: `weight_grams` en el catálogo.
- **Base de datos**: migraciones `365` (modo de despacho de la tienda), `366`
  (zonas, áreas y tarifas), `367` (peso en el catálogo) y `368` (zona y peso
  en el pedido).
- **Datos de referencia**: la lista de comunas se toma de una fuente oficial
  pública, citada con fecha en el archivo (ADR-0011).
- **Widget**: selector de comuna; una petición más (la lista) en el paso
  Datos.
- **`@opencarrito/astro`**: lee `data-item-weight`. Sube la versión menor.
- **Cuerpo del webhook**: zona, peso y código de comuna.
- **Sin dependencias nuevas.**
