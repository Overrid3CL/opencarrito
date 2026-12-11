# Spec Delta

## Purpose

El Resumen del checkout muestra los montos que calcula el servidor.

## ADDED Requirements

### Requirement: Los montos del Resumen vienen del servidor

Al pasar del paso Datos al Resumen el widget MUST pedir `POST /api/public/v1/quotes` con los identificadores y las cantidades del carrito y el método de entrega, sin enviar precios, y MUST mostrar las líneas, el subtotal, el envío y el total de la respuesta. MUST enviar como `expected_total` el `total` de la cotización que está mostrando.

#### Scenario: Cotización al llegar al Resumen

- **WHEN** el comprador completa el paso Datos con despacho y continúa
- **THEN** el widget envía `POST /quotes` con `items` `[{"id":"polera-negra","quantity":2}]` y `shipping.method` `delivery`
- **THEN** el Resumen muestra subtotal `$25.980`, envío `$3.990`, total `$29.970` y el botón «Pagar $29.970»

#### Scenario: Precio local distinto del catálogo

- **WHEN** el botón del sitio dice `$1` y el catálogo dice `$12.990`
- **THEN** el Resumen muestra `$12.990` por unidad y el total del servidor, sin pasar antes por el aviso «Los precios cambiaron»

#### Scenario: El carrito no se puede vender

- **WHEN** la cotización responde 422 `cart_invalid`
- **THEN** el widget marca las líneas afectadas y ofrece «Actualizar carrito», igual que cuando el error llega al crear el pedido

### Requirement: Cuándo se vuelve a cotizar

El widget MUST volver a cotizar cuando cambien los productos, las cantidades o el método de entrega, y MUST NOT repetir la petición si nada de eso cambió.

#### Scenario: Ir y volver sin cambios

- **WHEN** el comprador vuelve del Resumen a Datos y continúa otra vez sin cambiar el carrito ni el método de entrega
- **THEN** el widget no envía otra cotización

#### Scenario: Cambia el método de entrega

- **WHEN** el comprador vuelve a Datos, cambia de despacho a retiro y continúa
- **THEN** el widget envía una cotización nueva y el Resumen muestra el envío «Gratis»

### Requirement: Sin cotización no se paga

El widget MUST NOT permitir pagar mientras no tenga una cotización vigente, y ante un fallo de red, un 429 o un 5xx MUST ofrecer reintentar.

#### Scenario: Mientras se calcula

- **WHEN** la cotización todavía no responde
- **THEN** el Resumen muestra «Calculando el total…» y el botón de pagar está deshabilitado

#### Scenario: La cotización falla por red

- **WHEN** la cotización no responde o responde 429 o 5xx
- **THEN** el Resumen muestra «No pudimos calcular el total. Revisa tu conexión.» y el botón «Reintentar», y no se puede pagar
