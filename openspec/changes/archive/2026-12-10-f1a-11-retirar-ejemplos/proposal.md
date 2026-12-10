# Proposal

## Why

La base trae dos funciones de ejemplo que no pertenecen a un carrito: la
gestión de **clientes** (`client`) y el **asistente de IA** (`assistant`). Con
F1a terminada, el panel ya tiene pantallas propias (Pedidos, Catálogo, Tienda,
Pagos) y las de ejemplo solo confunden al comerciante y agrandan lo que hay
que mantener y auditar en un repositorio público.

Se hace al final de F1a, y no al importar la base, porque durante F1a esas
funciones sirvieron de modelo para escribir las nuevas.

## What Changes

- Se retiran del producto las pantallas, rutas, permisos, datos de ejemplo y
  pruebas de `client` y `assistant`.
- `/api/v1` deja de exponer `/clients`.
- La página de inicio del panel pasa a ser un acceso directo a Pedidos,
  Catálogo y Configuración → Tienda.
- **No** se borran tablas ni se toca el historial de migraciones.

No cambia ningún comportamiento descrito en `openspec/specs/`: por eso este
change no trae specs (`skip_specs: true`).

**Fuera de alcance:** retirar `industry`/`terminology`, enlaces públicos,
búsqueda global, administración de plataforma o cualquier otra pieza de la
base; borrar tablas; reescribir migraciones.

**Depende de:** `f1a-07-panel-pedidos`, `f1a-10-astro`.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

Ninguna.

## Impact

- Borra: casi todo `internal/feature/client/` y `internal/feature/assistant/`,
  `web/pages/Clients/`, `web/components/clients/`, `web/components/assistant/`,
  sus bibliotecas y pruebas, `web/e2e/clients.spec.ts`.
- Modifica: `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/catalog.go`, `internal/feature/apiv1/`,
  `internal/feature/home/`, `internal/platform/seed/`,
  `internal/platform/testutil/db/helpers.go`,
  `internal/platform/permission/legacy.go`, `web/lib/permissions.ts`, menú
  lateral, `docs/openapi.yaml`, `docs/api.md`.
- Migraciones: ninguna. El rango 340–344 queda sin usar.
- Dependencias: se quitan las que solo usaba `assistant`, si las hay.
- Decisiones: ADR-0001.
