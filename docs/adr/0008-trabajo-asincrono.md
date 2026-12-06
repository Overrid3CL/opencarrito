# ADR-0008: Trabajo asíncrono con el outbox y el planificador de la base

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

Opencarrito necesita enviar correos después de un pago, revisar pagos
pendientes y vencer pedidos. La base ya trae dos mecanismos sobre PostgreSQL:
un planificador de tareas periódicas (`internal/platform/jobs`) y un outbox
transaccional con reintentos (`internal/feature/outbox`).

## Decisión

1. **No se agrega ninguna cola ni servicio externo.**
2. **Mensajes salientes** (correos y, más adelante, webhooks hacia el
   comerciante): se encolan con `outbox.Enqueue(ctx, tx, …)` dentro de la
   transacción de negocio, con una clave de idempotencia determinista. Formato
   de la clave: `<entidad>:<id>:<evento>:<destinatario>`, por ejemplo
   `order:9f3c…:paid:buyer`.
3. **Tareas periódicas** (revisar pagos, vencer pedidos): un `jobs.Job` por
   tarea, definido en la feature dueña y registrado en `cmd/api/main.go`.
4. El outbox entrega **al menos una vez**. Todo consumidor debe tolerar
   duplicados.

## Consecuencias

- Un correo de confirmación existe si y solo si el pago se confirmó: ambos van
  en la misma transacción.
- El proceso sigue siendo uno solo, con un PostgreSQL.
- Las tareas periódicas tienen granularidad de minutos, no de segundos. Para
  F1a alcanza.

## Alternativas descartadas

- **Una biblioteca de colas sobre PostgreSQL:** duplica lo que la base ya hace
  y agrega una dependencia.
- **Enviar el correo directamente al confirmar el pago:** si el proveedor de
  correo falla, o se pierde el correo o se revierte el pago.
