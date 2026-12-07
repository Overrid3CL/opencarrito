# Tasks

Ejecuta los comandos desde la raíz de este repositorio salvo que se indique otra
cosa. `$TMP` es un directorio temporal **fuera** del repositorio.

## 1. Preparar la base renombrada

- [x] 1.1 Clonar la base en un directorio temporal:
      `git clone https://github.com/Overrid3CL/boilerplate-saas-workos "$TMP/base"`.
      Anotar el SHA completo: `git -C "$TMP/base" rev-parse HEAD`.
- [x] 1.2 Comprobar que el clon incluye la limpieza previa de la base (ver
      «Limpieza previa de la base» en `design.md`):
      `grep -c 'boilerplate-static-v1' "$TMP/base/static/sw.js"` debe imprimir `1`.
      Si imprime `0`, **detente** y avisa en el issue. No corrijas la base aquí.
- [x] 1.3 Copiar la línea de copyright del `LICENSE` de la base **antes** de
      renombrar: `grep -m1 '^Copyright' "$TMP/base/LICENSE"`. Guardarla para la tarea 2.4.
- [x] 1.4 Renombrar dentro del clon temporal:
      `cd "$TMP/base" && scripts/rename.sh github.com/Overrid3CL/opencarrito Opencarrito`.
      Debe terminar con «Listo: N archivos modificados».
- [x] 1.5 Comprobar que no queda el nombre viejo:
      `grep -rIil boilerplate --exclude-dir=.git "$TMP/base"` debe listar **solo**
      `scripts/rename.sh`.

## 2. Copiar al repositorio

- [x] 2.1 Crear `docs/base/` y mover ahí los archivos que chocan, desde el clon:
      `AGENTS.md` → `docs/base/AGENTS.md`, `README.md` → `docs/base/README.md`.
- [x] 2.2 En el clon, borrar `LICENSE`, `CLAUDE.md`, `scripts/rename.sh` y el
      directorio `.git`.
- [x] 2.3 Copiar todo lo que queda del clon a la raíz del repositorio, incluidos
      los archivos ocultos (`.github/`, `.env.example`, `.gitignore`, `.golangci.yml`,
      `.editorconfig`, `.air.toml`, `.dockerignore`, `.claude/`, `.cursor/`, `.agents/`,
      `.vscode/`). Comprobar con `git status` que `AGENTS.md`, `LICENSE`, `README.md`,
      `docs/PRD.md`, `docs/adr/`, `docs/contracts/`, `docs/ejecucion.md` y `openspec/`
      **no** aparecen como modificados.
- [x] 2.4 Crear `NOTICE`, `CLAUDE.md` y `docs/base/ORIGEN.md` con el contenido
      exacto de `design.md`, usando el SHA de 1.1 y la línea de copyright de 1.3.
- [x] 2.5 En `docs/base/AGENTS.md` y `docs/base/README.md`, corregir los enlaces
      relativos que ahora apuntan mal por estar un nivel más abajo
      (`README.md`, `CONTRIBUTING.md`, `docs/…`).

## 3. Documentar el arranque

- [ ] 3.1 Agregar a `README.md` una sección «Desarrollo» con: requisitos (Go de
      `go.mod`, bun de `package.json`, PostgreSQL 16), y los comandos
      `cp .env.example .env`, `make migrate`, `go run ./cmd/api`, `make dev-web`.
      Cambiar la línea de estado a «en construcción». No tocar el resto del archivo.

## 4. Listo

- [ ] 4.1 `go build ./... && go vet ./...` sin errores.
- [ ] 4.2 `cd web && bun install --frozen-lockfile && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 4.3 Con PostgreSQL local y las bases `opencarrito` y `opencarrito_test`
      creadas: `make test` pasa completo.
- [ ] 4.4 `make lint` sin errores.
- [ ] 4.5 `grep -rIil 'boilerplate' --exclude-dir=.git --exclude-dir=node_modules .`
      lista solo: `AGENTS.md`, `NOTICE`, `docs/adr/0001-base-y-estructura.md`,
      `docs/adr/0002-autenticacion-del-panel.md`, `docs/adr/0011-procedencia-del-codigo.md`,
      `docs/base/ORIGEN.md`, `docs/ejecucion.md` si aplica, y archivos bajo `openspec/`.
- [ ] 4.6 `openspec validate f0-01-importar-base --strict`.
- [ ] 4.7 En el pull request, los jobs `test` y `lint` de CI pasan. El job `e2e`
      **fallará**: es esperado y se corrige en `f0-02-login-dev`. Decirlo en el PR.
