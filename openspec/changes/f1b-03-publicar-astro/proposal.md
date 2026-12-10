# Proposal

## Why

La guía de Astro promete una instalación de una línea, pero el paquete
`@opencarrito/astro` no existe en npm: hoy solo se puede usar desde una copia
de este repositorio. Nadie fuera del proyecto puede probar Opencarrito.

## What Changes

- `packages/astro` se compila a JavaScript con sus tipos y se empaqueta de
  forma que funciona instalado desde npm, sin el resto del repositorio.
- Una prueba en CI que empaqueta, instala el paquete en un sitio **fuera** del
  workspace y lo compila.
- Un flujo de publicación que se dispara con una etiqueta de git.
- La guía de Astro pasa a decir `npm install @opencarrito/astro` **cuando el
  paquete esté publicado**, no antes.

Esto resuelve la decisión abierta 4 del PRD: por npm se publica **solo la
integración de Astro**. El widget se sigue sirviendo desde el servidor de
Opencarrito y no se publica; `@opencarrito/core` tampoco (va incluido dentro
del paquete de Astro).

**Fuera de alcance:** publicar el widget o `core`, integraciones para otros
generadores, un registro de cambios automático.

**Depende de:** `f1a-10-astro`.

**Necesita al dueño del repositorio:** la organización `opencarrito` en npm y
un token de publicación (sección 4 de `tasks.md`). Sin eso el change se puede
terminar y mezclar igual; solo queda pendiente la primera publicación.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

- `integracion-astro`: se agrega cómo se distribuye el paquete.

## Impact

- Código nuevo: `packages/astro/{vite.config.ts,tsconfig.build.json,README.md,LICENSE}`,
  `packages/astro/scripts/pack-smoke.mjs`, `packages/astro/fixtures/pack-site/`,
  `.github/workflows/publish-astro.yml`.
- Modifica: `packages/astro/package.json`, `bun.lock`, `README.md`,
  `CONTRIBUTING.md`, `docs/PRD.md` (decisión 4), `.gitignore` si hace falta.
- Archivos compartidos: `.github/workflows/ci.yml`.
- Migraciones: ninguna.
- Dependencias nuevas: `vite` como dependencia de desarrollo de
  `packages/astro` (MIT; ya se usa en `packages/widget` y en el ejemplo).
- Contrato público: sin cambios.
