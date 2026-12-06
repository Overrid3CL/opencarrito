# Proposal

## Why

Cobrar es la parte donde un error cuesta dinero. El servidor se entera de un
pago por tres vías que llegan en cualquier orden, repetidas o nunca. Este change
construye el núcleo que las vuelve inofensivas (ADR-0007) y lo prueba completo
con una pasarela simulada, antes de conectar una pasarela real.

## What Changes

- Tablas `payments` y `payment_events`.
- Interfaz `payment.Gateway` y registro de pasarelas.
- `payment.Service.Reconcile`: la única operación que cambia el estado de un
  pago y la única que provoca que un pedido pase a `paid`.
- `POST /api/public/v1/orders/{token}/payments`.
- `GET|POST /api/public/v1/orders/{token}/payments/{payment_id}/return`.
- `POST /api/hooks/{gateway}/{payment_id}`.
- Tarea periódica `payment.reconcile`.
- Pasarela `fake`, solo fuera de producción y en modo de prueba.
- `GET /config` lista las pasarelas habilitadas; `GET /orders/{token}` informa
  `last_payment_status`.
- El vencimiento de pedidos espera a que no haya un pago abierto.

**Fuera de alcance:** pasarelas reales (`f1a-05-flow`), correos (`f1a-06`),
pantallas del panel (`f1a-07`), reembolsos, pagos parciales, guardar tarjetas.

**Depende de:** `f1a-03-pedidos`.

## Capabilities

### New Capabilities

- `pagos`: intentos de pago de un pedido, reconciliación y reglas de transición.
- `pasarela-simulada`: pasarela de mentira para desarrollo y pruebas.

### Modified Capabilities

Ninguna en `openspec/specs/` (los changes anteriores aún no están archivados).
Este change amplía el comportamiento de `pedidos` y `api-publica` en dos puntos,
descritos en `specs/pagos/spec.md`: el vencimiento de pedidos y dos campos de respuesta.

## Impact

- Código nuevo: `internal/feature/payment/` y `internal/feature/payment/gateway/fake/`.
- Modifica: `internal/feature/order/` (consulta de vencimiento, `last_payment_status`).
- Archivos compartidos: `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/catalog.go` y su golden.
- Migración: `330`.
- Dependencias nuevas: ninguna.
- Contrato: implementa `createPayment`, `paymentReturnGet`, `paymentReturnPost`
  y `gatewayWebhook`, sin modificar el archivo.
- Decisiones: ADR-0007, ADR-0008.
