# Spec Delta

## Purpose

Dos reglas del Resumen que la revisión de `f1b-04-cotizacion` encontró sin cubrir: qué pasa si el carrito cambia mientras el comprador está en el Resumen y qué se muestra cuando no hay cotización.

## MODIFIED Requirements

### Requirement: Cuándo se vuelve a cotizar

El widget MUST volver a cotizar cuando cambien los productos, las cantidades, las opciones elegidas o el método de entrega, también si el cambio ocurre mientras el comprador está en el Resumen, y MUST NOT repetir la petición si nada de eso cambió. MUST ignorar la respuesta de una cotización pedida para un carrito que ya no es el actual.

#### Scenario: Ir y volver sin cambios

- **WHEN** el comprador vuelve del Resumen a Datos y continúa otra vez sin cambiar el carrito ni el método de entrega
- **THEN** el widget no envía otra cotización

#### Scenario: Cambia el método de entrega

- **WHEN** el comprador vuelve a Datos, cambia de despacho a retiro y continúa
- **THEN** el widget envía una cotización nueva y el Resumen muestra el envío «Gratis»

#### Scenario: El carrito cambia estando en el Resumen

- **WHEN** el comprador está en el Resumen y el sitio agrega un producto con `Opencarrito.cart.add()`
- **THEN** el widget descarta la cotización, envía una nueva y el Resumen muestra el total nuevo sin pasar por «Los precios cambiaron»

#### Scenario: El carrito queda incompleto o vacío estando en el Resumen

- **WHEN** el comprador está en el Resumen y el carrito queda vacío o con una opción sin elegir
- **THEN** el widget vuelve al paso Carrito

### Requirement: Sin cotización no se paga

El widget MUST NOT permitir pagar mientras no tenga una cotización vigente, y ante un fallo de red, un 429 o un 5xx MUST ofrecer reintentar. Mientras no hay cotización el Resumen MUST NOT mostrar precios, subtotal ni envío calculados con datos del navegador: lista cada producto con lo elegido y su cantidad.

#### Scenario: Mientras se calcula

- **WHEN** la cotización todavía no responde
- **THEN** el Resumen muestra «Calculando el total…» y el botón de pagar está deshabilitado

#### Scenario: La cotización falla por red

- **WHEN** la cotización no responde o responde 429 o 5xx
- **THEN** el Resumen muestra «No pudimos calcular el total. Revisa tu conexión.» y el botón «Reintentar», y no se puede pagar
- **THEN** cada línea muestra «Cantidad: 1» en vez de un precio, y no hay subtotal ni envío

#### Scenario: Carrito inválido sin montos

- **WHEN** la cotización responde 422 `cart_invalid`
- **THEN** el Resumen marca las líneas afectadas y no muestra precios, subtotal ni envío
