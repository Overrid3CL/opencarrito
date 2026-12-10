# Spec Delta

## Purpose

El cupón se valida después del carrito y antes del total esperado.

## MODIFIED Requirements

### Requirement: Orden de las validaciones

El sistema MUST evaluar en este orden y responder con el primer error que encuentre: formato y campos, método de entrega, carrito contra catálogo, cupón, total esperado.

#### Scenario: Varios errores a la vez

- **WHEN** el cuerpo tiene un correo inválido y además un producto inexistente
- **THEN** la respuesta es 422 `validation_failed`, no `cart_invalid`

#### Scenario: Carrito inválido y cupón inválido

- **WHEN** el carrito trae un producto inexistente y además un cupón que no existe
- **THEN** la respuesta es 422 `cart_invalid`, no `coupon_invalid`

#### Scenario: Cupón inválido y total distinto

- **WHEN** el cupón no existe y `expected_total` no coincide con ningún total
- **THEN** la respuesta es 422 `coupon_invalid`, no `total_changed`
