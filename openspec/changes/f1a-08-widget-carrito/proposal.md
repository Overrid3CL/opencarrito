# Proposal

## Why

El widget es el producto que ve el comprador. Este change entrega su primera
mitad, que no necesita servidor: convertir cualquier elemento HTML en un botón
de compra, mantener el carrito en el navegador y mostrarlo.

## What Changes

- `packages/core`: interpretación de los atributos `data-item-*`, operaciones
  del carrito y formato de montos. Código puro, sin DOM.
- `packages/widget`: detección de botones por delegación, carrito persistente
  en `localStorage`, panel lateral del carrito dentro de Shadow DOM, contadores
  en la página y la API JavaScript `window.Opencarrito`.

**Fuera de alcance:** checkout y llamadas al servidor (`f1a-09`), variantes de
producto, cupones, otros idiomas, plantillas reemplazables.

**Depende de:** `f0-03-workspace-js`. No depende de ningún change del servidor:
puede hacerse en paralelo con la cadena `f1a-01` → `f1a-04`.

## Capabilities

### New Capabilities

- `widget-carrito`: botones de compra, carrito en el navegador y su interfaz.
- `widget-api-js`: API JavaScript pública y eventos del widget.

### Modified Capabilities

Ninguna.

## Impact

- Código: `packages/core/src/`, `packages/widget/src/`.
- Dependencias nuevas: `preact` (MIT) en `packages/widget`;
  `@testing-library/preact` (MIT) como dependencia de desarrollo.
- No toca Go, migraciones ni el panel.
- Decisiones: ADR-0006, ADR-0010, ADR-0011.
