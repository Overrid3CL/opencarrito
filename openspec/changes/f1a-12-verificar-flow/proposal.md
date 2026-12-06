# Proposal

## Why

`f1a-05-flow` se cerró sin una compra contra el ambiente de pruebas de Flow:
el adaptador solo se probó contra un servidor de prueba escrito a partir de la
documentación. Por eso Flow quedó bloqueado en modo real. Este change hace la
compra, corrige lo que difiera y quita el bloqueo.

Es el último paso antes de poder decir que F1a cobra de verdad (ver «F1a está
lista cuando» en `docs/PRD.md`).

## What Changes

- Una persona con una cuenta del ambiente de pruebas de Flow hace una compra
  completa en la tienda de ejemplo.
- `docs/pasarelas/flow.md` registra el resultado y se corrige donde la
  realidad difiera de lo escrito.
- Si la compra descubre un error del adaptador, se corrige con su test.
- Flow se puede habilitar en modo real.

**Fuera de alcance:** una compra con dinero real, reembolsos, otras pasarelas.

**Depende de:** `f1a-05-flow`, `f1a-10-astro` (la compra se hace en
`examples/astro-basic`).

**Necesita:** credenciales del ambiente de pruebas de Flow. Las crea el autor
del proyecto. Sin ellas este change no empieza.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

- `pasarela-flow`: se retira el bloqueo del modo real y se exige el registro
  de la compra de prueba.

## Impact

- Código: `internal/feature/payment/gateway/flow/flow.go` (se quita
  `LiveReady`), tests de `internal/feature/payment/handler_settings_test.go`.
- Documentación: `docs/pasarelas/flow.md`.
- Sin migraciones, sin archivos compartidos, sin dependencias nuevas.
- Decisiones: ADR-0007.
