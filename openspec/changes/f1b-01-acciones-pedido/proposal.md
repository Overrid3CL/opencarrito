# Proposal

## Why

El comerciante ya ve sus pedidos, pero no puede hacer nada con ellos: no puede
anotar que despachó uno ni cancelar uno que no va a entregar. El comprador paga
y no vuelve a saber del pedido hasta que llega.

## What Changes

- **Cancelar un pedido** desde su detalle, con un motivo opcional.
- **Marcar un pedido pagado como despachado** (o **entregado**, si es retiro en
  tienda), con transportista, número y enlace de seguimiento opcionales.
- **Editar el seguimiento** de un pedido ya despachado.
- **Correos al comprador** cuando su pedido se despacha y cuando se cancela.
- Filtro «Por despachar» y columna «Entrega» en el listado.
- Permiso `order.manage` y registro de auditoría de cada acción.

**BREAKING** para la capacidad `panel-pedidos`: se retira el requisito «Solo
lectura».

**Fuera de alcance:** reembolsos (F2: cancelar un pedido pagado **no** devuelve
el dinero), despachos parciales, deshacer una cancelación o un despacho,
resolver una revisión desde el panel, exponer el seguimiento en la API pública.

**Depende de:** `f1a-06-correos`, `f1a-07-panel-pedidos`.

## Capabilities

### New Capabilities

- `acciones-pedido`: cancelar, marcar la entrega y avisar al comprador.

### Modified Capabilities

- `panel-pedidos`: se retira «Solo lectura»; el listado y el detalle muestran la entrega.

## Impact

- Código nuevo: `internal/feature/order/{actions.go,actions_test.go,handler_actions.go,handler_actions_test.go}`,
  `internal/feature/order/migrations/340_order_fulfillment.sql`,
  `internal/feature/ordermail/templates/{buyer_fulfilled.html,buyer_cancelled.html}`,
  `web/pages/Orders/{CancelDialog.tsx,FulfillDialog.tsx}`.
- Modifica: `internal/feature/order/` (modelo, repositorio, listado, DTO, rutas,
  permisos), `internal/feature/ordermail/`, `internal/platform/audit/actions.go`,
  `web/pages/Orders/{Index.tsx,Show.tsx}`, `web/lib/orders.ts`.
- Archivos compartidos: `cmd/api/main.go`, `internal/platform/migrateall/`
  (catálogo y golden), `internal/platform/permission/legacy.go`,
  `web/lib/permissions.ts`.
- Migraciones: 340.
- Dependencias nuevas: ninguna.
- Contrato público: sin cambios.
- Decisiones: ADR-0007 (un pago que llega a un pedido cancelado ya queda
  marcado para revisión), ADR-0008.
