# Design

## Context

La base trae `scripts/rename.sh`, que reemplaza en todos los archivos con
seguimiento de git el módulo Go, el nombre técnico (`boilerplate`) y el nombre
visible (`Boilerplate`). El procedimiento de este change se probó completo el
2026-12-06 sobre el commit `26a3ad3` de la base: después del renombrado
compilan y pasan `go build`, `go vet`, los 45 paquetes de `go test`, y en `web/`
los 317 tests, el lint y el build.

## Goals / Non-Goals

**Goals:**
- Dejar el repositorio compilando y con CI en verde, sin cambiar comportamiento.
- Que quede registrado de qué commit de la base salió el código.

**Non-Goals:**
- Corregir, limpiar o mejorar la base.
- Arreglar las pruebas de punta a punta, que hoy fallan porque rellenan un
  formulario de contraseña que ya no existe. Eso es `f0-02-login-dev`.

## Decisions

### El renombrado se hace en una copia temporal, antes de copiar

`scripts/rename.sh` reemplaza la palabra `boilerplate` en **todos** los archivos
con seguimiento de git. Si se ejecutara dentro de este repositorio también
reescribiría `AGENTS.md`, los ADR y este change, que nombran
`boilerplate-saas-workos` a propósito. Por eso se ejecuta en un clon temporal
de la base y después se copia el resultado.

### Limpieza previa de la base

La base arrastraba nombres de proyectos anteriores en comentarios, en
documentación y en archivos estáticos (favicon, caché del service worker,
`web/bun.lock`, `static/manifest.json`). Se quitan **en la base**, no aquí, en
[Overrid3CL/boilerplate-saas-workos#13](https://github.com/Overrid3CL/boilerplate-saas-workos/pull/13),
para que la base y Opencarrito queden iguales y este repositorio público nunca
reciba esos nombres. El mismo pull request borra cuatro funciones sin uso que
hacían fallar `make lint` en la base.

Este change no limpia nada: la tarea 1.2 comprueba que el clon ya trae esa
limpieza (la caché del service worker se llama `boilerplate-static-v1`). Si no
la trae, ese pull request aún no está mezclado y el import no continúa.

### Archivos que chocan

Este repositorio ya tiene `AGENTS.md`, `README.md` y `LICENSE`. Los de este
repositorio se conservan.

| Archivo de la base (ya renombrado) | Destino |
|---|---|
| `AGENTS.md` | `docs/base/AGENTS.md` |
| `README.md` | `docs/base/README.md` |
| `LICENSE` | No se copia. Su línea de copyright va a `NOTICE` |
| `CLAUDE.md` | Se reemplaza por el contenido indicado abajo |
| `scripts/rename.sh` | No se copia |
| Todo lo demás | Misma ruta |

`docs/` no choca: la base tiene `docs/*.md`, `docs/openapi.yaml` y
`docs/embed.go`; este repositorio tiene `docs/PRD.md`, `docs/ejecucion.md`,
`docs/adr/` y `docs/contracts/`.

### Contenido de `CLAUDE.md`

```markdown
# CLAUDE.md

Las reglas del proyecto están en [AGENTS.md](AGENTS.md).
Las convenciones del código base están en [docs/base/AGENTS.md](docs/base/AGENTS.md)
y en [CONTRIBUTING.md](CONTRIBUTING.md).
```

### Contenido de `NOTICE`

```
Opencarrito
Copyright (c) 2026 Overrid3CL and Opencarrito contributors

Este producto incluye código de boilerplate-saas-workos, distribuido bajo la
licencia MIT:

    Copyright (c) 2026 Boilerplate contributors

Este producto incluye la skill «emil-design-eng» (en .claude/skills/ y
.agents/skills/), tomada de https://github.com/emilkowalski/skill y
distribuida bajo la licencia MIT:

    Copyright (c) 2026 Emil Kowalski
```

La línea de copyright se copia **literal** del `LICENSE` de la base antes de
renombrar. Si difiere de la de arriba, manda la del archivo.

El segundo bloque se agregó al revisar el import: la base trae una skill de un
tercero (`skills-lock.json` nombra su origen) y la licencia MIT exige conservar
su aviso de copyright.

### Contenido de `docs/base/ORIGEN.md`

```markdown
# Origen del código base

- Repositorio: https://github.com/Overrid3CL/boilerplate-saas-workos
- Commit importado: <SHA completo>
- Fecha del import: <AAAA-MM-DD>
- Licencia: MIT
- Renombrado con: `scripts/rename.sh github.com/Overrid3CL/opencarrito Opencarrito`
```

### Archivos que se crean y se modifican

- **Crea:** todo el árbol de la base, `NOTICE`, `CLAUDE.md`, `docs/base/AGENTS.md`,
  `docs/base/README.md`, `docs/base/ORIGEN.md`.
- **Modifica:** `README.md` de este repositorio, solo para agregar la sección
  «Desarrollo» con los comandos de arranque (tarea 3.1).
- **No toca:** `AGENTS.md`, `LICENSE`, `docs/PRD.md`, `docs/adr/`,
  `docs/contracts/`, `docs/ejecucion.md`, `openspec/`.

## Risks / Trade-offs

- **La base cambia mientras se trabaja.** Se importa el commit al que apunta
  `main` en el momento del import y se registra. No se vuelve a sincronizar.
  Ese commit será posterior a `26a3ad3`, porque incluye la limpieza previa.
- **El script de renombrado toca cientos de archivos.** Se acepta porque es el
  mecanismo que la base ofrece y porque el resultado se comprobó con la batería
  completa de tests.
- **Publicación.** Este repositorio es público; al mezclar, el código de la
  base queda publicado. Ver «Impact» en la propuesta.
