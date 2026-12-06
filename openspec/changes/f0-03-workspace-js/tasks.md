# Tasks

## 1. Workspace

- [ ] 1.1 `package.json` raíz: agregar `workspaces` y los scripts `build:packages`,
      `test:packages` y `lint:packages` de `design.md`. No tocar los scripts existentes.
- [ ] 1.2 `.gitignore`: agregar las líneas de `design.md`. Crear `static/widget/.gitkeep`.

## 2. `packages/core`

- [ ] 2.1 Crear `packages/core/` con `package.json`, `tsconfig.json` (estricto, sin
      `dom` en `lib`), `vitest.config.ts`, `src/index.ts` y `src/index.test.ts` (un
      test: `VERSION` es un texto no vacío).

## 3. `packages/widget`

- [ ] 3.1 Crear `packages/widget/` con `package.json`, `tsconfig.json`,
      `vite.config.ts` y `vitest.config.ts` según `design.md`.
- [ ] 3.2 `src/main.ts` según `design.md`. `src/main.test.ts` con jsdom: escenarios
      «Carga en una página» y «El script se carga dos veces».
- [ ] 3.3 `scripts/check-size.mjs`. Test con vitest que lo ejecute como proceso
      sobre dos archivos temporales: escenarios «Dentro del presupuesto» y «Fuera
      del presupuesto».
- [ ] 3.4 `bun install` en la raíz para generar `bun.lock`. Confirmar que
      `cd web && bun install --frozen-lockfile` sigue sin cambios en `web/bun.lock`.
- [ ] 3.5 `bun run build:packages` genera `static/widget/opencarrito.js` y nada
      más con extensión `.js` o `.css` en ese directorio. Test para el escenario
      «Archivo único» (puede ser un paso del script `build` que falle si hay más archivos).

## 4. Servidor

- [ ] 4.1 `internal/platform/server/static.go`: cabecera `Cache-Control` para
      `/widget/`. Test del escenario «Descarga del widget» con un archivo temporal
      servido por `staticHandler`.

## 5. Compilación y CI

- [ ] 5.1 `Makefile`: `build` ejecuta también `bun run build:packages`.
- [ ] 5.2 `Dockerfile`: compilar los paquetes y copiar `static/widget` a la imagen
      final. Verificar con `docker build .` si Docker está disponible; si no,
      decirlo en el PR.
- [ ] 5.3 `.github/workflows/ci.yml`: pasos de `design.md` en los jobs `test` y `e2e`.
- [ ] 5.4 `README.md`, sección «Desarrollo»: cómo compilar el widget.

## 6. Listo

- [ ] 6.1 `bun install --frozen-lockfile && bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 6.2 `make lint && make test`.
- [ ] 6.3 `cd web && bun install --frozen-lockfile && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 6.4 Con el servidor corriendo: `curl -sI localhost:8080/static/widget/opencarrito.js`
      muestra `200` y `Cache-Control: public, max-age=300`. Pegar la salida en el PR.
- [ ] 6.5 `openspec validate f0-03-workspace-js --strict`.
- [ ] 6.6 CI en verde.
