# Proposal

## Why

El widget pesa 23 675 bytes comprimido (medición de CI después de
`f1b-05-variantes`) y el límite es 25 000. Cupones, despacho por zona, datos de
factura y comunas no caben. El [ADR-0014](../../../docs/adr/0014-widget-en-dos-archivos.md)
decide entregar el widget en dos archivos: la entrada, que carga toda página, y
el checkout, que se carga cuando el comprador va a pagar.

## What Changes

- La compilación de `packages/widget` produce dos archivos IIFE en
  `static/widget/`: `opencarrito.js` y `opencarrito-checkout.js`.
- La entrada conserva configuración, carrito, botones, panel con el paso
  Carrito, API de JavaScript y eventos. Los pasos Datos, Resumen y Resultado,
  la máquina del checkout y sus llamadas a la API pasan al segundo archivo.
- La entrada carga el segundo archivo en segundo plano al abrir el panel con
  productos, y lo exige al continuar desde el Carrito y al volver de la
  pasarela.
- Contrato versionado entre los dos archivos; aviso de recarga si no coincide.
- Estados nuevos visibles: cargando el checkout, no se pudo cargar (con
  reintento) y versión distinta (con recarga).
- Presupuestos: entrada 18 000 bytes, checkout 25 000 bytes, ambos en CI.

## Qué no cambia

- El fragmento de instalación, la integración de Astro, la dirección
  `/static/widget/opencarrito.js`, `window.OpencarritoSettings`, la API de
  JavaScript, los eventos y la API pública del servidor.
- Lo que el comprador ve en cada paso, salvo los tres estados nuevos.
- El servidor: ya sirve todo `static/widget/` con `Cache-Control: public,
  max-age=300`.

## Impact

- `packages/widget` (compilación, entrada, un punto de entrada nuevo para el
  checkout, comprobación de tamaño) y sus pruebas.
- `openspec/specs/widget-distribucion` y `widget-checkout`.
- `README.md`, `docs/` donde se nombra el archivo único.
- Sin migraciones, sin cambios en Go salvo una prueba de que el segundo
  archivo se sirve.

## Dependencias

`f1b-05-variantes` en `main`. `f1b-07`, `f1b-08` y `f1b-09` entran después de
este change.
