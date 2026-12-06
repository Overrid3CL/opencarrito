# Proposal

## Why

El comerciante necesita ver qué le compraron para poder despacharlo. Sin esta
pantalla solo se entera por correo, y los pedidos marcados para revisión no se
ven en ninguna parte.

## What Changes

- Página **Pedidos**: listado con filtros y búsqueda.
- Página de detalle del pedido, con sus líneas, sus datos de entrega, sus
  intentos de pago y la bitácora de cada intento.
- Permiso `order.view`.

Solo lectura: este change no agrega ninguna acción sobre pedidos.

**Fuera de alcance:** marcar como despachado, cancelar, reembolsar, exportar,
notas internas, resolver una revisión desde el panel.

**Depende de:** `f1a-04-pagos`.

## Capabilities

### New Capabilities

- `panel-pedidos`: consulta de pedidos y pagos desde el panel.

### Modified Capabilities

Ninguna.

## Impact

- Código nuevo: `internal/feature/order/{handler_panel.go,list.go}`,
  `web/pages/Orders/{Index.tsx,Show.tsx}`.
- Modifica: `internal/feature/payment/` (lecturas para el panel).
- Archivos compartidos: `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/permission/legacy.go`, `web/lib/permissions.ts`, menú lateral.
- Migraciones: ninguna.
- Dependencias nuevas: ninguna.
- Decisiones: ADR-0003.
