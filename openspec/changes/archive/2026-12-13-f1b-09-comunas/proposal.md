# Proposal

## Why

La comuna de un despacho es hoy texto libre: «Stgo Centro», «providencia» y
«Providencia » son tres valores distintos. El comerciante recibe direcciones
sucias y no se puede cobrar el despacho por comuna
(`f1b-07-despacho-por-zona`) ni pedir la comuna de una factura
(`f1b-08-datos-factura`) sin una lista confiable.

Este change saca esa base a un change propio para que los otros dos no
dependan uno del otro.

## What Changes

- **Lista oficial de comunas** en el servidor (346, con su código territorial
  y su región) y una ruta pública para que el widget la lea.
- **La comuna se elige de una lista** en el checkout y el servidor comprueba
  que pertenezca a la región. Vale para todas las tiendas.
- **El pedido guarda** el nombre oficial y el código de la comuna.

**Fuera de alcance:** zonas, tarifas y peso (`f1b-07`); la dirección en la
cotización (`f1b-07`, que es quien la necesita); comunas en la factura
(`f1b-08`); localidades dentro de una comuna; direcciones fuera de Chile.

**Depende de:** `f1b-04-cotizacion`.

## Capabilities

### New Capabilities

- `comunas`: la lista oficial de comunas de Chile, su validación en el pedido
  y el selector del checkout.

## Impact

- **Contrato público**. Aditivo: `GET /comunas` y `comuna_code` en la
  dirección guardada. **No aditivo** (ADR-0013, punto 12):
  `shipping.address.comuna` debe ser una comuna de la región.
- **Base de datos**: sin migraciones (la dirección ya se guarda como JSON).
  Rango reservado: 375–379.
- **Datos de referencia**: la lista de comunas se toma de un repositorio
  público con licencia MIT, citado con commit y fecha en el archivo. Es una
  excepción anotada en el ADR-0011: las fuentes oficiales no se pudieron
  alcanzar.
- **Widget**: selector de comuna; una petición más (la lista) en el paso
  Datos.
- **Cuerpo del webhook**: `shipping_address.comuna_code`.
- **Sin dependencias nuevas.**
