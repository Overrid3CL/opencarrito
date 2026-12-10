# Proposal

## Why

Cuando un pago se confirma, el comprador espera un comprobante y el comerciante
necesita saber que tiene que preparar un pedido. Ambos avisos deben existir si
y solo si el pago se confirmó (ADR-0008).

## What Changes

- Correo de confirmación al comprador.
- Correo de aviso al comerciante, a la dirección configurada en la tienda.
- Ambos se encolan en el outbox dentro de la transacción que marca el pedido
  como pagado, mediante `payment.Service.OnPaid`.
- `outbox.EmailSender` envía como HTML los cuerpos que son HTML.

**Fuera de alcance:** correos de pedido vencido o pago rechazado, plantillas
editables por el comerciante, adjuntos, boleta o factura (F2), otros idiomas.

**Depende de:** `f1a-04-pagos`.

## Capabilities

### New Capabilities

- `correos-pedido`: correos transaccionales de un pedido pagado.

### Modified Capabilities

Ninguna.

## Impact

- Código nuevo: `internal/feature/ordermail/`.
- Modifica: `internal/feature/outbox/drivers.go` (HTML), `cmd/api/main.go`.
- Migraciones: ninguna.
- Dependencias nuevas: ninguna (`html/template` de la biblioteca estándar).
- Decisiones: ADR-0007, ADR-0008.
