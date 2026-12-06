# Proposal

## Why

F1a necesita cobrar de verdad. Flow es la primera pasarela porque es la más
usada por tiendas chilenas pequeñas y tiene ambiente de pruebas. Además, este
change crea el almacén cifrado de credenciales que usará cualquier pasarela
posterior.

## What Changes

- Tabla `gateway_configs`: credenciales por tienda, pasarela y modo, cifradas.
- Página **Configuración → Pagos** para ingresar credenciales y habilitar pasarelas.
- Adaptador `flow` que implementa `payment.Gateway`.
- `docs/pasarelas/flow.md`: lo que la documentación oficial de Flow dice, con enlaces.
- `OPENCARRITO_SECRETS_KEY` pasa a ser obligatoria en producción.
- Flow queda disponible **solo en modo de prueba**. El modo real se bloquea
  hasta que exista una compra hecha contra el ambiente de pruebas de Flow.

**Fuera de alcance:** reembolsos, suscripciones de Flow, otras pasarelas,
botón «probar conexión», la compra contra el ambiente de pruebas de Flow y el
desbloqueo del modo real (`f1a-12-verificar-flow`).

**Depende de:** `f1a-04-pagos`.

## Capabilities

### New Capabilities

- `credenciales-pasarela`: almacenamiento cifrado y administración de credenciales de pasarelas.
- `pasarela-flow`: cobro con Flow.

### Modified Capabilities

Ninguna en `openspec/specs/`. Endurece `cifrado-secretos` (de `f0-04`): la
clave maestra es obligatoria en producción. Descrito en
`specs/credenciales-pasarela/spec.md`.

## Impact

- Código nuevo: `internal/feature/payment/credentials*.go`,
  `internal/feature/payment/gateway/flow/`, `web/pages/Settings/Payments.tsx`,
  `docs/pasarelas/flow.md`.
- Archivos compartidos: `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/catalog.go` y su golden,
  `internal/platform/permission/legacy.go`, `web/lib/permissions.ts`,
  `web/lib/settings-nav.ts`, `internal/platform/config/validate.go`.
- Migración: `335`.
- Dependencias nuevas: ninguna (biblioteca estándar y `internal/platform/httpclient`).
- Decisiones: ADR-0007, ADR-0011.

## Advertencia

Los datos de la API de Flow escritos en `design.md` **no están verificados**
contra la documentación oficial. La primera tarea es verificarlos. Regla 6 de
`AGENTS.md`: si la documentación no confirma algo, no se asume.
