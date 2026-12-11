# Proposal

## Why

Para emitir la boleta, descontar stock o avisar a bodega, el sistema del
comerciante necesita saber que un pedido se pagó. Hoy solo se entera una
persona, por correo.

## What Changes

- **Evento `order.paid`**: cuando un pedido queda pagado, Opencarrito envía un
  `POST` firmado, con el pedido completo, a la dirección que configuró el
  comerciante.
- **Configuración → Webhooks**: dirección, habilitar o deshabilitar, secreto
  (se muestra una vez; se puede regenerar) y «Enviar evento de prueba», por
  separado para el modo de prueba y el modo real.
- **Entregas recientes** en la misma página, con su estado y un botón
  «Reenviar» para las que fallaron.
- Documentación para quien recibe: `docs/webhooks.md`.

**Fuera de alcance:** otros tipos de evento, varios destinos por tienda,
filtrar por tipo de evento, una política de reintentos propia de los webhooks,
webhooks entrantes.

**Depende de:** `f1a-04-pagos`.

## Capabilities

### New Capabilities

- `webhooks-salientes`: configurar el destino, firmar y entregar eventos.

### Modified Capabilities

Ninguna.

## Impact

- Código nuevo: `internal/feature/webhook/` y `web/pages/Settings/Webhooks.tsx`,
  `web/lib/webhooks.ts`, `docs/webhooks.md`.
- Modifica: `internal/feature/outbox/` (dos lecturas por organización; no
  cambia el trabajador), `internal/platform/audit/actions.go`,
  `internal/platform/config/` (una variable), `.env.example`, `web/lib/audit.ts`.
- Archivos compartidos: `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/` (catálogo y golden),
  `internal/platform/permission/legacy.go`, `web/lib/permissions.ts`,
  `web/lib/settings-nav.ts`.
- Migraciones: 345.
- Dependencias nuevas: ninguna (HMAC, HTTP y la comprobación de IP son de la
  biblioteca estándar de Go).
- Contrato público de la API: sin cambios. Contrato nuevo: el cuerpo del
  evento, en `docs/webhooks.md`.
- Decisiones: ADR-0012 (nueva), ADR-0007, ADR-0008.
