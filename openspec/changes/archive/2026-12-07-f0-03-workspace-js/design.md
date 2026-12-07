# Design

## Context

`web/` tiene su propio `package.json` y `bun.lock`, y el `Dockerfile` y CI los
usan directamente. Se comprobó que un workspace de bun en la raíz que **no**
incluye `web/` convive con él: `bun install --frozen-lockfile` dentro de `web/`
sigue usando `web/bun.lock` sin cambios.

El servidor ya sirve `static/` en `/static/*` (`internal/platform/server/static.go`),
así que un archivo en `static/widget/` queda publicado sin rutas nuevas.

## Goals / Non-Goals

**Goals:**
- Compilar, probar y servir el widget con un comando.
- No alterar la compilación del panel.

**Non-Goals:**
- Publicar paquetes en npm.
- Cualquier función del carrito.

## Decisions

### Estructura

```
package.json                 ← agrega "workspaces" y scripts
bun.lock                     ← nuevo, del workspace raíz
packages/
  core/
    package.json             name: @opencarrito/core, private, type: module
    tsconfig.json
    vitest.config.ts
    src/index.ts             export const VERSION = '0.0.0'
    src/index.test.ts
  widget/
    package.json             name: @opencarrito/widget, private
    tsconfig.json
    vite.config.ts
    vitest.config.ts         environment: jsdom
    src/main.ts              punto de entrada del IIFE
    src/main.test.ts
    scripts/check-size.mjs
static/widget/.gitkeep
```

`package.json` raíz, campos que se agregan:

```json
{
  "workspaces": ["packages/*", "examples/*"],
  "scripts": {
    "build:packages": "bun run --filter '@opencarrito/*' build",
    "test:packages": "bun run --filter '@opencarrito/*' test",
    "lint:packages": "bun run --filter '@opencarrito/*' lint"
  }
}
```

`examples/` todavía no existe; el patrón queda listo para `f1a-10`.

### `packages/core`

- TypeScript estricto, sin `lib: dom`. Si un archivo de `core` usa `document` o
  `window`, `tsc` debe fallar: esa es la garantía de que es código puro.
- No tiene paso de empaquetado: el widget lo importa por código fuente
  (`"main": "src/index.ts"`). Scripts: `build` = `tsc --noEmit`, `test` =
  `vitest run`, `lint` = `tsc --noEmit`.

### `packages/widget`

- Vite en modo biblioteca: `build.lib = { entry: 'src/main.ts', formats: ['iife'], name: 'OpencarritoWidget', fileName: () => 'opencarrito.js' }`,
  `build.outDir = '../../static/widget'`, `build.emptyOutDir = true`,
  `build.cssCodeSplit = false`. Sin `rollupOptions.external`: todo va dentro.
- `emptyOutDir` borraría `.gitkeep`; el script `build` lo recrea al final.
- `src/main.ts`:

```ts
import { VERSION } from '@opencarrito/core'

declare global {
  interface Window { Opencarrito?: { version: string } }
}

if (!window.Opencarrito) {
  window.Opencarrito = { version: VERSION }
  document.dispatchEvent(new CustomEvent('opencarrito:ready'))
}
```

- Scripts: `build` = `vite build && node scripts/check-size.mjs`, `test` =
  `vitest run`, `lint` = `tsc --noEmit`.

### Comprobación de tamaño

`packages/widget/scripts/check-size.mjs [ruta] [límite]`: comprime el archivo
con `zlib.gzipSync` de Node, imprime `opencarrito.js: <n> bytes gzip (límite
<l>)` y sale con 1 si `n > l`. Valores por defecto:
`../../static/widget/opencarrito.js` y `25000`. Los argumentos existen para
poder probarlo con archivos de prueba.

### Servidor

`internal/platform/server/static.go`: junto a la regla existente de
`/build/assets/`, agregar:

```go
if strings.HasPrefix(r.URL.Path, "/widget/") {
	w.Header().Set("Cache-Control", "public, max-age=300")
}
```

El nombre del archivo no lleva hash, por eso la caché es de cinco minutos.

### `.gitignore`

```
/static/widget/*
!/static/widget/.gitkeep
/packages/*/node_modules/
/examples/*/node_modules/
/examples/*/dist/
```

### Dockerfile

En la etapa `web`, después de compilar el panel, una segunda compilación para
los paquetes. Copiar `package.json` y `bun.lock` de la raíz y `packages/`,
ejecutar `bun install --frozen-lockfile` y `bun run build:packages`, y en la
etapa `build` copiar también `static/widget` desde la etapa `web`, igual que ya
se hace con `static/build`.

### CI

En el job `test` de `.github/workflows/ci.yml`, antes de «Test» de Go:

```yaml
- name: Install packages dependencies
  run: bun install --frozen-lockfile
- name: Lint, test and build packages
  run: bun run lint:packages && bun run test:packages && bun run build:packages
```

El job `e2e` también ejecuta `bun install --frozen-lockfile && bun run build:packages`
antes de compilar el servidor.

`Makefile`: el objetivo `build` ejecuta además `bun run build:packages`.

### Archivos

- **Crea:** todo `packages/core`, `packages/widget`, `static/widget/.gitkeep`,
  `bun.lock` raíz, test en `internal/platform/server/static_test.go` (o el
  archivo de tests existente de ese paquete).
- **Modifica:** `package.json`, `.gitignore`, `internal/platform/server/static.go`,
  `Dockerfile`, `.github/workflows/ci.yml`, `Makefile`, `README.md` (sección «Desarrollo»).

## Risks / Trade-offs

- **Dos lockfiles** (raíz y `web/`). Se acepta para no tocar la compilación del
  panel, que funciona. Unificarlos es un change aparte si llega a molestar.
- **Caché de cinco minutos** sin hash: una versión nueva del widget tarda hasta
  cinco minutos en llegar a los compradores. Aceptable en F1.
