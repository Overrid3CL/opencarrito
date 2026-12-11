# Spec Delta

## Purpose

El catálogo acepta las opciones de un producto.

## ADDED Requirements

### Requirement: Opciones de un producto

`PUT /api/v1/catalog` MUST aceptar en cada producto un campo opcional `options` con hasta 5 opciones, cada una con `name` y de 1 a 50 `values` con `name` y `price_delta` entero (0 si falta), y `GET /api/v1/catalog` MUST devolverlo, como arreglo vacío cuando no hay. Un `options` que no cumple las reglas MUST responder 422 `validation_failed` con la ruta del campo y MUST NOT modificar el catálogo.

#### Scenario: Producto con opciones

- **WHEN** se sincroniza `poleron-gris` a 24990 con la opción `Talla` y los valores `S`, `M` y `XL` con `price_delta` 2000
- **THEN** la respuesta es 200 y `GET /api/v1/catalog` devuelve el producto con esas opciones en ese orden, con `price_delta` 0 en `S` y `M`

#### Scenario: Valor repetido

- **WHEN** la opción `Talla` trae dos veces el valor `M`
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].options[0].values[1].name`

#### Scenario: Precio que quedaría en cero

- **WHEN** un producto a 1000 trae un valor con `price_delta` −1000
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].options`

#### Scenario: Precio que superaría el máximo

- **WHEN** un producto a 999999999999 trae un valor con `price_delta` 1
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].options`

#### Scenario: Nombre inválido

- **WHEN** una opción o un valor tiene `name` vacío o de más de 50 caracteres, o dos opciones del producto tienen el mismo `name`
- **THEN** la respuesta es 422 y `error.fields` nombra ese `name`

#### Scenario: Demasiadas opciones

- **WHEN** un producto trae 6 opciones
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].options`

#### Scenario: Cambiar un modificador cuenta como actualización

- **WHEN** se sincroniza el mismo catálogo cambiando solo el `price_delta` de `XL` a 2500
- **THEN** la respuesta trae `updated` 1 y `unchanged` 0 para ese producto

#### Scenario: Sin cambios

- **WHEN** se sincroniza dos veces el mismo catálogo con opciones
- **THEN** la segunda respuesta trae `created`, `updated` y `archived` en 0

#### Scenario: Opciones en el panel

- **WHEN** el comerciante abre la página Catálogo
- **THEN** bajo `Polerón gris` se lee «Talla: S, M, XL (+$2.000)»
