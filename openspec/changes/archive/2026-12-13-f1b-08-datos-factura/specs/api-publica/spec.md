# Spec Delta

## Purpose

La configuración pública informa si la tienda ofrece factura.

## ADDED Requirements

### Requirement: La configuración informa si hay factura

`GET /api/public/v1/config` MUST incluir `invoice.enabled`, verdadero solo si la tienda ofrece factura en el checkout.

#### Scenario: Tienda que no factura

- **WHEN** se pide la configuración de una tienda que no ofrece factura
- **THEN** la respuesta trae `invoice` `{"enabled": false}`

#### Scenario: Tienda que factura

- **WHEN** la tienda activa la opción
- **THEN** la respuesta trae `invoice` `{"enabled": true}`
