# Proposal

## Why

El primer sitio que usará Opencarrito está hecho con Astro. La integración
resuelve los dos pasos manuales que quedan: poner el script del widget en cada
página y mantener el catálogo del servidor igual a los botones del sitio. Este
change agrega además la tienda de ejemplo y la prueba de punta a punta que
demuestra que F1a funciona completa.

## What Changes

- Paquete `@opencarrito/astro`: integración de Astro que inserta el widget,
  arma el catálogo leyendo el HTML compilado y lo sincroniza.
- `examples/astro-basic`: tienda mínima de ejemplo.
- `cmd/seed-shop-demo`: prepara una organización de demostración con tienda,
  claves y una API key, para desarrollo y pruebas.
- Prueba de punta a punta con Playwright: compra aprobada, compra rechazada con
  reintento, precio manipulado y producto fuera del catálogo.
- Guía `docs/guia-astro.md`.

**Fuera de alcance:** publicar el paquete en npm, páginas renderizadas en el
servidor (SSR), otras herramientas de sitios, herramienta de línea de comandos.

**Depende de:** `f1a-02-catalogo`, `f1a-09-widget-checkout`.

## Capabilities

### New Capabilities

- `integracion-astro`: integración de Opencarrito para sitios Astro.
- `tienda-de-ejemplo`: datos y sitio de demostración, y la prueba de punta a punta de F1a.

### Modified Capabilities

Ninguna.

## Impact

- Código nuevo: `packages/astro/`, `examples/astro-basic/`, `cmd/seed-shop-demo/`,
  `internal/platform/seed/shopdemo/`, `docs/guia-astro.md`.
- Archivos compartidos: `.github/workflows/ci.yml` (job nuevo `e2e-shop`),
  `Makefile`, `.gitignore`, `bun.lock`.
- Dependencias nuevas: `astro` (MIT) como `peerDependency` de `packages/astro` y
  dependencia de `examples/astro-basic`; `node-html-parser` (MIT) en
  `packages/astro`; `@playwright/test` (Apache-2.0) como dependencia de
  desarrollo de `examples/astro-basic`, en la misma versión que usa `web/`.
- Migraciones: ninguna.
- Decisiones: ADR-0005, ADR-0010.
