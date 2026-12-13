# Spec Delta

## Purpose

El costo de envío de un pedido puede salir de una zona, y el destino se valida después del carrito.

## MODIFIED Requirements

### Requirement: Método de entrega disponible

El sistema MUST rechazar con 422 `shipping_method_unavailable` un pedido cuyo método de entrega no está habilitado en la tienda. El costo de envío MUST ser 0 para `pickup`; para `delivery`, el costo fijo de la tienda si su modo de despacho es `flat`, o la tarifa de la zona del destino para el peso del carrito si es `zones`.

#### Scenario: Retiro deshabilitado

- **WHEN** se envía `shipping.method` `pickup` y la tienda no ofrece retiro
- **THEN** la respuesta es 422 con `error.code` `shipping_method_unavailable`

#### Scenario: Retiro habilitado

- **WHEN** la tienda habilita el retiro y se envía 1 `polera-blanca` con `pickup` y `expected_total` 11990
- **THEN** la respuesta es 201 con `shipping_total` 0 y `total` 11990

#### Scenario: Costo fijo

- **WHEN** la tienda está en modo `flat` con costo 3990 y se envían 2 `polera-negra` con despacho a cualquier comuna
- **THEN** la respuesta trae `shipping_total` 3990

#### Scenario: Por zona

- **WHEN** la tienda está en modo `zones`, la zona del destino cobra 2990 para ese peso, y se envían 2 `polera-negra` con `expected_total` 28970
- **THEN** la respuesta es 201 con `shipping_total` 2990 y `total` 28970

### Requirement: Orden de las validaciones

El sistema MUST evaluar en este orden y responder con el primer error que encuentre: formato y campos, método de entrega, carrito contra catálogo, destino del despacho, cupón, total esperado.

#### Scenario: Varios errores a la vez

- **WHEN** el cuerpo tiene un correo inválido y además un producto inexistente
- **THEN** la respuesta es 422 `validation_failed`, no `cart_invalid`

#### Scenario: Carrito inválido y cupón inválido

- **WHEN** el carrito trae un producto inexistente y además un cupón que no existe
- **THEN** la respuesta es 422 `cart_invalid`, no `coupon_invalid`

#### Scenario: Cupón inválido y total distinto

- **WHEN** el cupón no existe y `expected_total` no coincide con ningún total
- **THEN** la respuesta es 422 `coupon_invalid`, no `total_changed`

#### Scenario: Carrito inválido y destino sin despacho

- **WHEN** el carrito trae un producto inexistente y el destino no tiene zona
- **THEN** la respuesta es 422 `cart_invalid`, no `shipping_destination_unavailable`

#### Scenario: Destino sin despacho y cupón inválido

- **WHEN** el destino no tiene zona y el cupón no existe
- **THEN** la respuesta es 422 `shipping_destination_unavailable`, no `coupon_invalid`
