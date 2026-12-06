# Proposal

## Why

El widget y la integración de Astro son paquetes TypeScript separados del
panel. Hoy el repositorio solo sabe compilar `web/`. Hace falta el espacio de
trabajo, la compilación del widget a un archivo, cómo lo sirve el servidor y la
comprobación de tamaño en CI, antes de escribir la primera línea de carrito.

## What Changes

- Workspace de bun en la raíz con `packages/*` y `examples/*`. `web/` queda
  fuera y conserva su propio `bun.lock`.
- `packages/core`: TypeScript puro, sin DOM, con tests.
- `packages/widget`: compila a `static/widget/opencarrito.js` (IIFE). En este
  change el widget solo anuncia que cargó.
- El servidor sirve el widget en `/static/widget/opencarrito.js` con caché corta.
- CI y `Dockerfile` compilan y prueban los paquetes. CI falla si el widget
  supera 25 kB comprimido.

**Fuera de alcance:** carrito, botones, checkout (`f1a-08`, `f1a-09`);
integración de Astro y tienda de ejemplo (`f1a-10`).

**Depende de:** `f0-01-importar-base`.

## Capabilities

### New Capabilities

- `widget-distribucion`: cómo se entrega el widget al sitio del comerciante y qué expone al cargar.

### Modified Capabilities

Ninguna.

## Impact

- `package.json` raíz, `bun.lock` raíz (nuevo), `packages/`, `.gitignore`,
  `internal/platform/server/static.go`, `Dockerfile`, `.github/workflows/ci.yml`, `Makefile`.
- Dependencias nuevas de desarrollo: `preact` (MIT), `vite` (MIT), `vitest` (MIT),
  `jsdom` (MIT), `typescript` (Apache-2.0), `@preact/preset-vite` (MIT).
- Decisión: ADR-0010.
