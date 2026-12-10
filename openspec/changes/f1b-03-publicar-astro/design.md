# Design

## Context

- `packages/astro/package.json` es privado y apunta a `src/index.ts`. Depende
  de `@opencarrito/core` con `workspace:*`, que tampoco está publicado.
- `examples/astro-basic` lo consume desde el workspace. El job `e2e-shop` de CI
  ya ejecuta `bun run build:packages` antes de compilar el ejemplo.
- Todo lo de abajo se probó a mano sobre `main` antes de escribirlo: compilar,
  empaquetar con `npm pack`, instalar el `.tgz` con npm en un sitio fuera del
  repositorio, chequear tipos y ejecutar `astro build` con Node. Resultado: el
  sitio compila, el HTML lleva el fragmento del widget y se escribe
  `.opencarrito/catalog.json`. El paquete pesa 6,4 kB.

## Goals / Non-Goals

**Goals:**
- `npm install @opencarrito/astro` funciona en un proyecto Astro cualquiera.
- Publicar es empujar una etiqueta; nadie publica desde su máquina.
- CI detecta un paquete roto antes de publicarlo.

**Non-Goals:**
- Publicar más de un paquete.
- Compatibilidad con CommonJS: Astro carga las integraciones como módulos ES.

## Decisions

### Un solo paquete, con `core` dentro

`@opencarrito/core` se **incluye** en el archivo compilado en vez de publicarse
aparte. Un paquete es una sola cosa que versionar y que puede fallar.
`node-html-parser` y `astro` quedan fuera del archivo: son dependencia y
dependencia par.

### Compilación

`packages/astro/vite.config.ts`:

```ts
import { defineConfig } from 'vite'

export default defineConfig({
  build: {
    lib: { entry: 'src/index.ts', formats: ['es'], fileName: () => 'index.js' },
    outDir: 'dist',
    emptyOutDir: true,
    minify: false,
    target: 'node20',
    rollupOptions: { external: [/^node:/, 'astro', 'node-html-parser'] },
  },
})
```

`packages/astro/tsconfig.build.json`:

```json
{
  "extends": "./tsconfig.json",
  "compilerOptions": {
    "noEmit": false,
    "declaration": true,
    "emitDeclarationOnly": true,
    "outDir": "dist/types",
    "rootDir": "src"
  },
  "include": ["src/index.ts"],
  "exclude": ["src/**/*.test.ts"]
}
```

Sin minificar: quien depure un fallo de compilación de su sitio lee este código.

### `package.json`

```json
{
  "name": "@opencarrito/astro",
  "version": "0.1.0",
  "description": "Integración de Astro para Opencarrito: inserta el widget y sincroniza el catálogo al compilar.",
  "license": "MIT",
  "type": "module",
  "main": "./dist/index.js",
  "types": "./dist/types/index.d.ts",
  "exports": {
    ".": { "types": "./dist/types/index.d.ts", "import": "./dist/index.js" }
  },
  "files": ["dist/index.js", "dist/types/index.d.ts", "dist/types/options.d.ts"],
  "repository": { "type": "git", "url": "git+https://github.com/Overrid3CL/opencarrito.git", "directory": "packages/astro" },
  "keywords": ["astro-integration", "withastro", "ecommerce", "chile"],
  "engines": { "node": ">=20" },
  "publishConfig": { "access": "public", "provenance": true },
  "scripts": {
    "build": "vite build && tsc -p tsconfig.build.json",
    "test": "vitest run",
    "lint": "tsc --noEmit",
    "pack:smoke": "node scripts/pack-smoke.mjs"
  },
  "peerDependencies": { "astro": "^7.0.0" },
  "dependencies": { "node-html-parser": "^7.0.1" },
  "devDependencies": { "@opencarrito/core": "workspace:*", "vite": "^8.0.0", "…": "las que ya tiene" }
}
```

- Se quita `"private": true`.
- `@opencarrito/core` pasa a `devDependencies`: se necesita para compilar, no
  para instalar. npm no instala las dependencias de desarrollo de un paquete.
- **`files` lista archivos, no la carpeta.** `tsc` también escribe
  `scan.d.ts`, que importa tipos de `@opencarrito/core`; con la lista, ese
  archivo no entra al paquete y ningún archivo publicado nombra un paquete que
  no existe en npm. `index.d.ts` solo importa `options.d.ts`.
- `LICENSE`: copia del de la raíz en `packages/astro/` (npm lo incluye solo).
- `README.md` del paquete: qué es, instalación, el bloque de configuración
  mínimo y un enlace a `docs/guia-astro.md`. Es lo que se ve en npmjs.com.

### Consecuencia en el workspace

`examples/astro-basic` resuelve ahora `dist/index.js`: hay que ejecutar
`bun run build:packages` antes de `astro dev` o `astro build`. CI y el
`Dockerfile` ya lo hacen. Se documenta en el README de la raíz. Los tests de `packages/astro` siguen importando desde `src/`.

### Prueba del paquete: `scripts/pack-smoke.mjs`

Con Node, sin dependencias nuevas:

1. `npm pack` en `packages/astro` (después de `build`).
2. Comprueba la lista de archivos del `.tgz`: exactamente `package.json`,
   `README.md`, `LICENSE`, `dist/index.js`, `dist/types/index.d.ts`,
   `dist/types/options.d.ts`. Ningún archivo de `dist/` contiene el texto
   `@opencarrito/core`.
3. Copia `fixtures/pack-site/` a un directorio temporal **fuera del
   repositorio** (`os.tmpdir()`), y ahí `npm install <ruta al .tgz> astro@^7
   typescript @types/node`.
4. `npx tsc --noEmit` sobre el `astro.config.ts` del sitio (con
   `skipLibCheck: true`, como la plantilla de Astro) → sin errores.
5. `npx astro build` → código de salida 0; `dist/index.html` contiene
   `OpencarritoSettings`; `.opencarrito/catalog.json` tiene el producto del sitio.
6. Borra el directorio temporal.

`fixtures/pack-site/`: `package.json` mínimo, `astro.config.ts` con
`publicKey: 'pk_test_abc'`, `apiUrl: 'http://127.0.0.1:9'`, `sync: 'off'` y
`site`, `tsconfig.json`, y una página con un botón `opencarrito-add-item`.

En el chequeo de tipos, `skipLibCheck` va en `true` porque los tipos del propio
Astro 7 no pasan con `false` (les falta `@astrojs/markdown-remark`); no es algo
de este paquete.

### CI

En `.github/workflows/ci.yml`, job `test`, después de construir los paquetes:
un paso «Paquete de Astro instalable» que ejecuta
`bun run --filter '@opencarrito/astro' pack:smoke`. Usa `npm`, que ya viene con
Node en el runner.

### Publicación: `.github/workflows/publish-astro.yml`

- Se dispara con una etiqueta `astro-v*`.
- `permissions: contents: read, id-token: write` (para la procedencia).
- Pasos: checkout, bun, Node 22 con `registry-url: https://registry.npmjs.org`,
  `bun install --frozen-lockfile`, tests y build de los paquetes, `pack:smoke`,
  comprobar que la etiqueta sin el prefijo `astro-v` es igual a `version` de
  `packages/astro/package.json` (si no, falla sin publicar), y
  `npm publish` en `packages/astro` con `NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}`.
- Las acciones van fijadas por el SHA de su commit, con la versión en un
  comentario. `ci.yml` las fija por etiqueta; aquí hay un token de publicación
  y una etiqueta ajena que se mueve podría robarlo.
- El flujo no corre en pull requests ni puede dispararlo un fork.

### Documentación

- `README.md` de la raíz: la nota de `build:packages` para quien trabaja dentro
  del repositorio.
- `docs/PRD.md`, decisión 4: resuelta, con una línea que diga qué se publica.
- `CONTRIBUTING.md`: cómo publicar una versión (subir `version`, mezclar,
  etiquetar `astro-vX.Y.Z`).
- `docs/guia-astro.md` **no se cambia en este change**: no debe decir que el
  paquete está en npm hasta que lo esté. El agente deja el texto nuevo del
  paso 4 (`npm install @opencarrito/astro` y sus equivalentes con pnpm y bun,
  sin el bloque de `workspace:*`) en la descripción del PR; el arquitecto lo
  aplica después de la primera publicación.

### Archivos

- **Crea y modifica:** los de `proposal.md`. No se toca `packages/astro/src/`.

## Risks / Trade-offs

- **El nombre depende de que la organización `opencarrito` esté libre en npm.**
  No se pudo comprobar desde aquí. Si no lo está, hay que elegir otro nombre
  (por ejemplo `opencarrito-astro`, sin organización) y cambiarlo en
  `package.json`, la guía y el ejemplo antes de publicar.
- **Un token de npm guardado como secreto del repositorio.** Debe ser un token
  granular, limitado a esa organización y con vencimiento. La alternativa sin
  token (publicación de confianza por OIDC) se configura por paquete en
  npmjs.com y, hasta donde sé, exige que el paquete ya exista; se puede
  cambiar a eso después de la primera versión.
- **`core` duplicado** si algún día se publica también el widget por npm. Hoy
  no hay ese caso.
- **Paso extra dentro del repositorio** (`build:packages` antes del ejemplo).
