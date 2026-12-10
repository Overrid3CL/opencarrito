# Proposal

## Why

Con el carrito en el navegador y la API pública en el servidor, falta el
recorrido que los une: pedir los datos del comprador, mostrarle el total que
el servidor calculó, llevarlo a pagar y decirle cómo terminó.

## What Changes

- Pasos del checkout dentro del panel: **Datos**, **Resumen** y **Resultado**.
- Cliente HTTP de la API pública (`/api/public/v1`).
- Manejo de cada respuesta de error del contrato con un mensaje y una acción.
- Pantalla de resultado al volver de la pasarela, con consulta periódica.
- Eventos `order.created`, `order.paid` y `order.failed`.
- En `packages/core`: validación de RUT, lista de regiones, tipos de la API.

**Fuera de alcance:** cuentas de comprador, direcciones guardadas, cupones,
cálculo de despacho por comuna, autocompletado de direcciones, checkout en una
página propia.

**Depende de:** `f1a-08-widget-carrito`, `f1a-04-pagos`.

## Capabilities

### New Capabilities

- `widget-checkout`: recorrido de compra del widget contra la API pública.

### Modified Capabilities

Ninguna en `openspec/specs/`. Amplía `widget-api-js` (de `f1a-08`) con tres
eventos, descritos en `specs/widget-checkout/spec.md`.

## Impact

- Código: `packages/core/src/{rut,regions,api-types}.ts`,
  `packages/widget/src/{http,checkout}*.ts`, `packages/widget/src/ui/`.
- Dependencias nuevas: `@types/node` (MIT), solo de desarrollo en `packages/core`,
  para el test que lee el contrato.
- No toca Go ni el contrato.
- Contrato consumido: `docs/contracts/public-api.openapi.yaml`, completo.
- Decisiones: ADR-0005, ADR-0006, ADR-0009, ADR-0010.
