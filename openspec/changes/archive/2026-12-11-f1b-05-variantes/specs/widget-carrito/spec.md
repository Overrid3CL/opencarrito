# Spec Delta

## Purpose

Las operaciones del carrito trabajan por línea: un producto con opciones distintas ocupa líneas distintas.

## MODIFIED Requirements

### Requirement: Operaciones del carrito

Agregar un producto que ya está en el carrito con las mismas opciones elegidas MUST sumar las cantidades en una sola línea y actualizar nombre, precio, URL, imagen y opciones con los valores más recientes; con opciones distintas MUST crear otra línea. La cantidad de una línea MUST quedar entre 1 y el menor entre 999 y lo que queda de la cantidad máxima del producto descontando sus otras líneas. Fijar la cantidad en 0 MUST quitar la línea. El carrito MUST aceptar como máximo 100 líneas.

#### Scenario: Mismo producto dos veces

- **WHEN** se agrega dos veces `polera-negra`
- **THEN** el carrito tiene una línea con cantidad 2

#### Scenario: Tope por producto

- **WHEN** un producto con `data-item-max-quantity="5"` ya tiene 4 unidades y se agregan 3 más
- **THEN** la línea queda con 5 unidades y el panel muestra «Máximo 5 unidades»

#### Scenario: Cantidad en cero

- **WHEN** se fija en 0 la cantidad de una línea
- **THEN** la línea desaparece del carrito

#### Scenario: Carrito lleno

- **WHEN** el carrito tiene 100 líneas y se intenta agregar otra
- **THEN** el carrito no cambia y el panel muestra que no caben más productos

#### Scenario: Subtotal

- **WHEN** el carrito tiene 2 unidades a 12990 y 1 unidad a 11990
- **THEN** el subtotal es 37970 y la cantidad total es 3

#### Scenario: Subtotal con modificadores

- **WHEN** el carrito tiene 1 `poleron-gris` a 24990 con «XL» (+2000) elegido
- **THEN** el subtotal es 26990

#### Scenario: Carrito guardado antes de las opciones

- **WHEN** `localStorage` tiene un carrito guardado por una versión anterior del widget, con líneas sin opciones
- **THEN** el carrito se restaura con las mismas líneas y cantidades
