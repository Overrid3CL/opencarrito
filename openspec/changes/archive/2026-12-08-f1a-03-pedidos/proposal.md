# Proposal

## Why

El pedido es el registro de lo que el comprador aceptó pagar. Se crea en una
sola llamada desde el widget, con los precios del catálogo y los totales
calculados por el servidor (ADR-0005, ADR-0006). Todo lo que viene después
—pagos, correos, panel— parte de un pedido.

## What Changes

- Tablas `orders`, `order_items` y `order_counters`.
- `POST /api/public/v1/orders`: valida el carrito, calcula totales y crea el pedido.
- `GET /api/public/v1/orders/{token}`: estado del pedido para el widget.
- Paquete puro de cálculo de totales.
- Vencimiento de pedidos sin pagar a las 2 horas (tarea periódica).
- `order.Service.MarkPaid`, el único lugar que marca un pedido como pagado.
- El token del pedido no aparece en logs ni en métricas.

**Fuera de alcance:** pagos, correos, pantallas del panel, descuentos,
despacho por comuna, cancelar un pedido.

**Depende de:** `f1a-02-catalogo`.

## Capabilities

### New Capabilities

- `pedidos`: creación, consulta y vencimiento de pedidos.

### Modified Capabilities

Ninguna.

## Impact

- Código nuevo: `internal/feature/order/`, `internal/platform/redact/`.
- Modifica: `internal/platform/middleware/logger.go` y `metrics.go`.
- Archivos compartidos: `cmd/api/main.go`,
  `internal/platform/migrateall/catalog.go` y su golden.
- Migración: `320`.
- Dependencias nuevas: ninguna.
- Contrato: implementa `createOrder` y `getOrder` de
  `docs/contracts/public-api.openapi.yaml`, sin modificarlo.
- Decisiones: ADR-0003, ADR-0004, ADR-0005, ADR-0006.
