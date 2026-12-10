# Spec Delta

## Purpose

La validación del carrito reconoce líneas con opciones.

## MODIFIED Requirements

### Requirement: Validación del carrito contra el catálogo

El sistema MUST rechazar con 422 `cart_invalid` un carrito con productos inexistentes o archivados (`not_found`), líneas cuyas opciones no corresponden a las del catálogo (`options_invalid`), la misma combinación de producto y opciones repetida (`duplicated`) o productos cuya cantidad sumada entre sus líneas supera el máximo (`max_quantity_exceeded`). MUST informar todos los problemas en `error.items`, cada uno con `index` (posición de la primera línea afectada) y ordenados por `index`.

#### Scenario: Producto inexistente y cantidad excedida

- **WHEN** se envían `polera-roja` (no existe) y 6 unidades de `polera-negra`
- **THEN** la respuesta es 422 `cart_invalid` con `error.items` igual a `[{"id":"polera-roja","code":"not_found","index":0},{"id":"polera-negra","code":"max_quantity_exceeded","max_quantity":5,"index":1}]`

#### Scenario: Producto repetido

- **WHEN** el carrito trae dos veces `polera-negra`, que no tiene opciones
- **THEN** la respuesta es 422 `cart_invalid` con un solo elemento `{"id":"polera-negra","code":"duplicated","index":0}`

#### Scenario: Producto archivado

- **WHEN** el carrito trae un producto que una sincronización archivó
- **THEN** la respuesta es 422 `cart_invalid` con `code` `not_found` para ese producto

#### Scenario: Mismo producto con opciones distintas

- **WHEN** el carrito trae `poleron-gris` con `{"Talla":"M","Estampado":"Sin estampado"}` y `poleron-gris` con `{"Talla":"XL","Estampado":"Sin estampado"}`
- **THEN** el pedido se crea con dos líneas

#### Scenario: Misma combinación dos veces

- **WHEN** el carrito trae dos líneas de `poleron-gris` con las mismas opciones
- **THEN** la respuesta es 422 `cart_invalid` con un solo elemento de `code` `duplicated`

#### Scenario: Falta elegir una opción

- **WHEN** el carrito trae `poleron-gris` con `options` `{"Talla":"M"}` y el producto también tiene la opción `Estampado`
- **THEN** la respuesta es 422 `cart_invalid` con `{"id":"poleron-gris","code":"options_invalid","index":0}`

#### Scenario: Valor que no existe

- **WHEN** el carrito trae `poleron-gris` con `"Talla":"XXL"`
- **THEN** la respuesta es 422 `cart_invalid` con `code` `options_invalid`

#### Scenario: Opciones en un producto que no las tiene

- **WHEN** el carrito trae `polera-negra` con `options` `{"Talla":"M"}`
- **THEN** la respuesta es 422 `cart_invalid` con `code` `options_invalid`

#### Scenario: Máximo sumado entre líneas

- **WHEN** `poleron-gris` tiene máximo 5 y el carrito trae 3 unidades en «M» y 3 en «XL»
- **THEN** la respuesta es 422 `cart_invalid` con un solo elemento `max_quantity_exceeded` con `max_quantity` 5

#### Scenario: Forma inválida de las opciones

- **WHEN** `items[0].options` es un arreglo o trae un valor que no es una cadena
- **THEN** la respuesta es 422 `validation_failed` con la clave `items[0].options`
