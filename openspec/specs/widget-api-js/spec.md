# widget-api-js Specification

## Purpose

Define la API JavaScript que el widget expone en `window.Opencarrito` para que el sitio del comerciante pueda leer y modificar el carrito y reaccionar a lo que pasa en él.

## Requirements

### Requirement: Lectura del carrito

`Opencarrito.cart.items()` MUST devolver una copia de las líneas del carrito; `Opencarrito.cart.count()`, la cantidad total de unidades; y `Opencarrito.cart.subtotal()`, el subtotal como entero en pesos.

#### Scenario: La copia no altera el carrito

- **WHEN** el sitio modifica el arreglo devuelto por `items()`
- **THEN** el carrito no cambia

#### Scenario: Valores

- **WHEN** el carrito tiene 2 unidades a 12990
- **THEN** `count()` devuelve 2 y `subtotal()` devuelve 25980

### Requirement: Modificación del carrito

`Opencarrito.cart.add(producto, cantidad)`, `setQuantity(id, cantidad)`, `remove(id)` y `clear()` MUST aplicar las mismas reglas y validaciones que los botones de compra. `add` con un producto inválido MUST lanzar un `Error` cuyo mensaje nombra los campos con problema y MUST NOT modificar el carrito.

#### Scenario: Agregar por código

- **WHEN** el sitio llama `Opencarrito.cart.add({ id: 'polera-negra', name: 'Polera negra', price: 12990 }, 2)`
- **THEN** el carrito tiene 2 unidades y el panel no se abre

#### Scenario: Producto inválido

- **WHEN** el sitio llama `add({ id: 'x', name: '', price: 12.5 })`
- **THEN** se lanza un `Error` que nombra `name` y `price`, y el carrito no cambia

#### Scenario: Vaciar

- **WHEN** el sitio llama `clear()`
- **THEN** el carrito queda vacío

### Requirement: Abrir y cerrar el panel

`Opencarrito.cart.open()` y `Opencarrito.cart.close()` MUST abrir y cerrar el panel del carrito.

#### Scenario: Abrir por código

- **WHEN** el sitio llama `Opencarrito.cart.open()`
- **THEN** el panel se abre

### Requirement: Eventos

`Opencarrito.events.on(nombre, función)` MUST registrar una función que se llama cada vez que ocurre el evento y MUST devolver una función que cancela el registro. Los eventos de este change son `item.added`, `item.updated`, `item.removed`, `cart.changed`, `cart.opened`, `cart.closed` y `checkout.started`. Una excepción lanzada por una función del sitio MUST NOT interrumpir al widget ni a las demás funciones registradas.

#### Scenario: Producto agregado

- **WHEN** hay una función registrada en `item.added` y se agregan 2 unidades de `polera-negra`
- **THEN** la función recibe `{ item: { id: 'polera-negra', … }, quantity: 2 }`

#### Scenario: Cualquier cambio

- **WHEN** hay una función registrada en `cart.changed` y el carrito cambia por un botón, por la API o desde otra pestaña
- **THEN** la función recibe `{ items, count, subtotal }` con el estado nuevo

#### Scenario: Cancelar el registro

- **WHEN** se llama la función devuelta por `on` y luego ocurre el evento
- **THEN** la función registrada no se llama

#### Scenario: Una función del sitio falla

- **WHEN** dos funciones están registradas en `item.added` y la primera lanza una excepción
- **THEN** la segunda se llama igual y el producto queda en el carrito

#### Scenario: Continuar al checkout

- **WHEN** el comprador pulsa «Continuar» en el panel
- **THEN** se emite `checkout.started` con `{ items, count, subtotal }`

#### Scenario: Nombre de evento desconocido

- **WHEN** el sitio llama `on('no.existe', f)`
- **THEN** se lanza un `Error` que lista los nombres válidos

### Requirement: API estable ante cargas repetidas

Cargar el script más de una vez MUST conservar el mismo objeto `window.Opencarrito`, sus funciones registradas y un solo conjunto de manejadores de clic.

#### Scenario: Doble carga

- **WHEN** el script se carga dos veces y se hace un clic en un botón de compra
- **THEN** el producto se agrega una sola vez
