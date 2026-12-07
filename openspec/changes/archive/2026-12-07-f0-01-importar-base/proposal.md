# Proposal

## Why

El repositorio solo tiene documentación. Antes de construir comercio hace falta
la base: usuarios del panel, organizaciones, permisos, migraciones, correo,
tareas en segundo plano, CI y despliegue. Todo eso existe en
`boilerplate-saas-workos` (MIT) y se decidió copiarlo (ADR-0001).

## What Changes

- Se copia el árbol de `boilerplate-saas-workos` a la raíz de este repositorio.
- Se renombra el módulo Go a `github.com/Overrid3CL/opencarrito`, el nombre
  técnico a `opencarrito` y el nombre visible a `Opencarrito`, con el script
  `scripts/rename.sh` que trae la propia base.
- Los archivos de la base que chocan con los de este repositorio se guardan en
  `docs/base/`.
- Se agrega `NOTICE` con el aviso de copyright de la base y `docs/base/ORIGEN.md`
  con el commit importado.
- CI corre en este repositorio.

**Fuera de alcance:** cualquier cambio de comportamiento. No se elimina ni se
agrega ninguna función. El inicio de sesión sin WorkOS es `f0-02-login-dev`.

**Depende de:** nada.

## Capabilities

### New Capabilities

Ninguna. Este change no cambia comportamiento: `skip_specs: true`.

### Modified Capabilities

Ninguna.

## Impact

- Aparece todo el código de la base: `cmd/`, `internal/`, `web/`, `static/`,
  `scripts/`, `Dockerfile`, `docker-compose.yml`, `Makefile`, `.github/workflows/ci.yml`.
- El repositorio pasa a publicar el código de la base bajo MIT. La base debe
  ser pública, o su autor debe haber autorizado publicarla, **antes** de mezclar
  este change.
