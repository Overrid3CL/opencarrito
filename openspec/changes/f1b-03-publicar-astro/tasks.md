# Tasks

Este change no toca `packages/astro/src/`. Si algo de la compilación obliga a
cambiar el código fuente, detente y avisa en el PR.

## 1. Compilar y empaquetar

- [x] 1.1 `packages/astro/vite.config.ts` y `tsconfig.build.json` como en
      `design.md`; `vite` como dependencia de desarrollo; `bun.lock` actualizado.
- [x] 1.2 `packages/astro/package.json` como en `design.md` (conserva las
      dependencias de desarrollo que ya tiene).
- [x] 1.3 `packages/astro/LICENSE` (copia del de la raíz) y `packages/astro/README.md`.
- [x] 1.4 `dist/` de `packages/astro` en `.gitignore` si no lo está ya.
- [x] 1.5 Comprueba desde cero (sin `dist/` ni `node_modules/`) que
      `bun install --frozen-lockfile && bun run build:packages && bun run test:packages && bun run lint:packages`
      pasa, y que el ejemplo sigue compilando y pasando sus pruebas de punta a punta.

## 2. Prueba del paquete

- [x] 2.1 `packages/astro/fixtures/pack-site/` y `scripts/pack-smoke.mjs`, con
      los seis pasos de `design.md`. Cada comprobación que falle MUST terminar
      el script con código distinto de 0 y un mensaje que diga cuál fue.
- [x] 2.2 Demuestra que la prueba detecta un paquete roto: en una copia local,
      vuelve a poner `@opencarrito/core` en `dependencies` y comprueba que
      `pack:smoke` falla; luego cambia `files` por `["dist"]` y comprueba que
      también falla. Deshaz ambos cambios y pega las dos salidas en el PR.
- [x] 2.3 Paso «Paquete de Astro instalable» en el job `test` de `ci.yml`.

## 3. Publicación

- [x] 3.1 `.github/workflows/publish-astro.yml` como en `design.md`.
- [x] 3.2 El paso que compara la etiqueta con la versión es un script aparte
      (`packages/astro/scripts/check-tag.mjs`) con su test: «Etiqueta que no
      coincide» y una que sí coincide.
- [x] 3.3 `CONTRIBUTING.md`: cómo publicar una versión.

## 4. Del dueño del repositorio (no las hace el agente)

- [ ] 4.1 Crear la organización `opencarrito` en npmjs.com. Si el nombre no
      está libre, avisar al arquitecto antes de seguir: hay que cambiar el
      nombre del paquete.
- [ ] 4.2 Crear un token granular de npm con permiso de escritura solo sobre
      esa organización, con vencimiento, y guardarlo como secreto `NPM_TOKEN`
      del repositorio.
- [ ] 4.3 Con este change ya en `main`: empujar la etiqueta `astro-v0.1.0` y
      ver el flujo terminar en verde.
- [ ] 4.4 Avisar al arquitecto para que cambie el paso 4 de la guía.

## 5. Documentación

- [x] 5.1 `README.md` de la raíz: la nota de `build:packages`.
- [x] 5.2 `docs/PRD.md`: decisión 4 resuelta (solo se publica la integración
      de Astro).
- [x] 5.3 `docs/guia-astro.md`: **no** cambies todavía el paso 4. Deja en el PR,
      como comentario en la descripción, el texto nuevo propuesto.

## 6. Listo

- [x] 6.1 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [x] 6.2 `bun run --filter '@opencarrito/astro' pack:smoke`.
- [x] 6.3 `make lint && make test` (por el `Dockerfile` y el workspace).
- [x] 6.4 `openspec validate f1b-03-publicar-astro --strict`.
- [x] 6.5 CI en verde, incluidos `docker` y `e2e-shop`.

Las tareas de la sección 4 no bloquean el PR: se marcan cuando el dueño las haga.
