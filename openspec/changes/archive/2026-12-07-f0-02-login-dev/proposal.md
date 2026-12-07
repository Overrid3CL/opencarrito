# Proposal

## Why

Sin credenciales de WorkOS, `/login` responde 503 y nadie puede entrar al
panel. Los agentes que implementan los changes y CI no tienen cuenta de WorkOS.
Las cinco pruebas de punta a punta de la base rellenan un formulario de correo
y contraseña que ya no existe. Además, el job `e2e` de CI ni siquiera llega a
ejecutarlas: no puede instalar el navegador en el runner actual.

## What Changes

- Variable `AUTH_DRIVER` con valores `workos` (por defecto) y `dev`.
- Con `AUTH_DRIVER=dev`, `/login` muestra un formulario que pide solo el correo,
  crea el usuario si no existe y abre sesión.
- `AUTH_DRIVER=dev` con `APP_ENV=production` impide arrancar.
- Las pruebas de punta a punta y el job `e2e` de CI usan `AUTH_DRIVER=dev`.

**Fuera de alcance:** cambiar el flujo de WorkOS; contraseñas; roles.

**Depende de:** `f0-01-importar-base`.

## Capabilities

### New Capabilities

- `panel-auth`: cómo se autentican los usuarios del panel y con qué driver.

### Modified Capabilities

Ninguna.

## Impact

- `internal/platform/config`, `internal/feature/auth`, `web/pages/Auth/`,
  `web/e2e/helpers/auth.ts`, `.github/workflows/ci.yml`, `.env.example`,
  `docs/base/AGENTS.md`.
- Decisión: ADR-0002.
