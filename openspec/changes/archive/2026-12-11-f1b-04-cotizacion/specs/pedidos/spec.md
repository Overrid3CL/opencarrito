# Spec Delta

## Purpose

Los totales de un pedido incluyen el descuento.

## ADDED Requirements

### Requirement: Descuento en los totales

Todo pedido MUST informar `discount_total` junto a los demás totales, con valor 0 cuando no hay descuento, y MUST cumplir `total` = `subtotal` − `discount_total` + `shipping_total`, con `discount_total` entre 0 y `subtotal` y `total` mayor o igual a 1. La misma forma MUST usarse en `error.preview` de `total_changed`.

#### Scenario: Pedido sin descuento

- **WHEN** se crea un pedido de 2 `polera-negra` con despacho
- **THEN** la respuesta trae `subtotal` 25980, `discount_total` 0, `shipping_total` 3990 y `total` 29970

#### Scenario: Pedidos anteriores

- **WHEN** se consulta un pedido creado antes de este cambio
- **THEN** la respuesta trae `discount_total` 0 y los demás totales sin cambios

#### Scenario: Detalle del total cambiado

- **WHEN** la creación responde 409 `total_changed`
- **THEN** `error.preview` trae `discount_total`
