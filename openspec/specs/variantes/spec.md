# variantes Specification

## Purpose

Opciones de un producto (talla, color) con modificador de precio: se declaran en el botón, se eligen en el carrito, se cobran según el catálogo y quedan guardadas en el pedido.

## Requirements

### Requirement: Opciones declaradas en el botón

Un botón de compra MAY declarar las opciones del producto en `data-item-options` (arreglo JSON de hasta 5 opciones con `name` y `values`; cada valor es una cadena o un objeto con `name` y `price_delta`) y lo ya elegido en `data-item-selected` (objeto JSON de opción a valor). Un atributo que no cumple las reglas MUST dejar el botón inválido: no modifica el carrito y la consola recibe un error que nombra el atributo.

#### Scenario: Botón con opciones

- **WHEN** se hace clic en un botón de `poleron-gris` a 24990 con `data-item-options='[{"name":"Talla","values":["S","M",{"name":"XL","price_delta":2000}]}]'`
- **THEN** el carrito tiene una línea de `poleron-gris` con un selector «Talla» sin nada elegido

#### Scenario: Opción ya elegida en la página

- **WHEN** el botón además tiene `data-item-selected='{"Talla":"XL"}'`
- **THEN** la línea queda con «XL» elegido y precio unitario `$26.990`

#### Scenario: JSON ilegible

- **WHEN** el botón tiene `data-item-options="Talla: S, M"`
- **THEN** el carrito no cambia y la consola recibe un error que nombra `data-item-options`

#### Scenario: Valor repetido o nombre demasiado largo

- **WHEN** una opción declara dos veces el mismo valor, o un nombre de más de 50 caracteres
- **THEN** el carrito no cambia y la consola recibe un error que nombra `data-item-options`

#### Scenario: Selección que no existe

- **WHEN** el botón tiene `data-item-selected='{"Talla":"XXL"}'` y `XXL` no está entre los valores
- **THEN** el carrito no cambia y la consola recibe un error que nombra `data-item-selected`

### Requirement: Elegir las opciones en el carrito

El panel del carrito MUST mostrar, en cada línea de un producto con opciones, un selector por opción con su etiqueta, con la entrada «Elige» seguida del nombre de la opción mientras no haya nada elegido, y MUST mostrar junto a cada valor su modificador cuando no es 0. El precio de la línea y el subtotal MUST incluir los modificadores de lo elegido. El widget MUST NOT pasar al checkout mientras alguna línea tenga una opción sin elegir.

#### Scenario: Modificador visible

- **WHEN** se abre el selector «Talla» de `poleron-gris`
- **THEN** las entradas son «S», «M» y «XL (+$2.000)»

#### Scenario: Elegir cambia el precio

- **WHEN** en una línea de 2 unidades de `poleron-gris` se elige «XL»
- **THEN** la línea muestra `$26.990` por unidad y `$53.980`, y el subtotal se actualiza

#### Scenario: Continuar sin elegir

- **WHEN** una línea tiene «Talla» sin elegir y el comprador pulsa «Continuar»
- **THEN** el widget sigue en el carrito, muestra «Elige las opciones de cada producto» y el foco queda en ese selector

#### Scenario: Navegación por teclado

- **WHEN** el comprador recorre el panel con el teclado
- **THEN** cada selector recibe el foco y su etiqueta se anuncia con el nombre de la opción

### Requirement: Una línea por combinación

El carrito MUST tratar como líneas distintas el mismo producto con opciones distintas, MUST fundir dos líneas del mismo producto cuando sus opciones quedan iguales, sumando las cantidades, y MUST aplicar la cantidad máxima del producto a la suma de todas sus líneas.

#### Scenario: Dos tallas

- **WHEN** el carrito tiene `poleron-gris` en «M» y se agrega `poleron-gris` con `data-item-selected='{"Talla":"XL"}'`
- **THEN** el carrito tiene dos líneas

#### Scenario: La misma talla dos veces

- **WHEN** se agrega dos veces `poleron-gris` en «XL»
- **THEN** el carrito tiene una línea con cantidad 2

#### Scenario: Cambiar a una combinación que ya está

- **WHEN** hay una línea «M» con 1 unidad y una línea «XL» con 2, y en la primera se elige «XL»
- **THEN** queda una sola línea «XL» con 3 unidades

#### Scenario: Máximo por producto

- **WHEN** `poleron-gris` tiene máximo 5, hay 3 unidades en «M» y se intenta dejar 4 en «XL»
- **THEN** la línea «XL» queda con 2 unidades y el panel muestra «Máximo 5 unidades»

#### Scenario: Recarga

- **WHEN** se elige «XL» en una línea y se recarga la página
- **THEN** la línea conserva «XL» elegido

### Requirement: Precio con modificadores

El sistema MUST calcular el precio unitario de una línea como el precio del producto en el catálogo más los modificadores de los valores elegidos según el catálogo, sin recibir del navegador ningún modificador ni precio, y MUST aplicar la misma regla en la cotización y en el pedido.

#### Scenario: Cotización con opciones

- **WHEN** se cotizan 2 unidades de `poleron-gris` (24990) con `options` `{"Talla":"XL","Estampado":"Con estampado"}`, con modificadores 2000 y 3000, y despacho de 3990
- **THEN** la línea trae `unit_price` 29990 y `total` 59980, y los totales son `subtotal` 59980, `shipping_total` 3990, `total` 63970 y `tax_included` 10214

#### Scenario: Modificador negativo

- **WHEN** el valor «XS» tiene modificador −1000 y se cotiza 1 unidad con esa talla
- **THEN** la línea trae `unit_price` 23990

#### Scenario: El botón miente

- **WHEN** el botón declara «XL» con `price_delta` 0 y el catálogo dice 2000
- **THEN** la cotización y el pedido usan 2000

### Requirement: El pedido guarda lo elegido

Cada línea de un pedido, de una cotización y de `error.preview` MUST traer `options` con el nombre de la opción, el valor elegido y el modificador aplicado, en el orden de las opciones del producto, y un arreglo vacío cuando el producto no tiene opciones. Un cambio posterior del catálogo MUST NOT alterar las opciones ni los precios de un pedido ya creado.

#### Scenario: Línea del pedido

- **WHEN** se crea un pedido con 1 `poleron-gris` en «XL» y «Sin estampado»
- **THEN** la línea trae `options` `[{"name":"Talla","value":"XL","price_delta":2000},{"name":"Estampado","value":"Sin estampado","price_delta":0}]` y `unit_price` 26990

#### Scenario: Producto sin opciones

- **WHEN** se crea un pedido con `polera-negra`, que no tiene opciones
- **THEN** la línea trae `options` `[]`

#### Scenario: El catálogo cambia después

- **WHEN** se crea el pedido y luego una sincronización quita la opción «Talla» del producto
- **THEN** consultar el pedido sigue devolviendo «Talla: XL» con modificador 2000

### Requirement: Lo elegido se muestra a quien lo necesita

El Resumen del widget, el detalle del pedido en el panel, el correo al comprador, el correo al comerciante y el cuerpo de `order.paid` MUST mostrar, por cada línea con opciones, cada opción con su valor elegido. El texto MUST ir escapado donde el formato lo requiere.

#### Scenario: Panel

- **WHEN** el comerciante abre el detalle de un pedido con `poleron-gris` en «XL» y «Con estampado»
- **THEN** bajo el nombre de la línea se lee «Talla: XL · Estampado: Con estampado»

#### Scenario: Correos

- **WHEN** se paga ese pedido
- **THEN** el correo al comprador y el correo al comerciante muestran «Talla: XL · Estampado: Con estampado» bajo la línea

#### Scenario: Webhook

- **WHEN** se paga ese pedido y hay un webhook configurado
- **THEN** el ítem del cuerpo trae `options` con los mismos tres campos por opción que la API pública

#### Scenario: Nombre con HTML

- **WHEN** un valor se llama `<b>XL</b>`
- **THEN** el correo muestra ese texto tal cual, sin interpretarlo como HTML

### Requirement: Líneas con opciones por código

`Opencarrito.cart.add` MUST aceptar `options` y `selected` en el producto con las mismas reglas que los atributos del botón. `Opencarrito.cart.items()` MUST devolver en cada línea `key` y `selected`. `setQuantity` y `remove` MUST recibir la clave de la línea, que para un producto sin opciones MUST ser igual a su `id`.

#### Scenario: Agregar con opciones

- **WHEN** el sitio llama `add({ id: 'poleron-gris', name: 'Polerón gris', price: 24990, options: [{ name: 'Talla', values: ['M', { name: 'XL', price_delta: 2000 }] }], selected: { Talla: 'XL' } })`
- **THEN** `items()` devuelve una línea con `selected` `{ Talla: 'XL' }` y `subtotal()` devuelve 26990

#### Scenario: Quitar una combinación

- **WHEN** hay dos líneas de `poleron-gris` y el sitio llama `remove` con la `key` de una
- **THEN** la otra línea sigue en el carrito

#### Scenario: Producto sin opciones

- **WHEN** el sitio llama `setQuantity('polera-negra', 3)`
- **THEN** la línea de `polera-negra` queda con 3 unidades, igual que antes de este cambio
