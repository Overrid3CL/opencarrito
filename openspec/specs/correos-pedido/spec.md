# correos-pedido Specification

## Purpose

Define los correos que Opencarrito envía cuando un pedido queda pagado: a quién, con qué contenido y con qué garantías de entrega.

## Requirements

### Requirement: Confirmación al comprador

Cuando un pedido pasa a `paid`, el sistema MUST encolar un correo al correo del comprador con el nombre de la tienda, el número de pedido, cada línea con su cantidad y total, el subtotal, el envío, el total, el IVA incluido y los datos de entrega.

#### Scenario: Pedido con despacho

- **WHEN** queda pagado el pedido 12 de `Poleras Ñuñoa`, con 2 `Polera negra`, despacho a `Av. Siempre Viva 742, Ñuñoa`, región `RM`, y total 29970
- **THEN** hay un mensaje encolado para el correo del comprador con asunto `Recibimos tu pago - Pedido 12 de Poleras Ñuñoa`
- **THEN** el cuerpo contiene `Polera negra`, `2`, `$25.980`, `$3.990`, `$29.970`, `IVA incluido: $4.785`, la dirección y `Metropolitana de Santiago`

#### Scenario: Pedido con retiro

- **WHEN** queda pagado un pedido con retiro en tienda y la tienda tiene las instrucciones `Lunes a viernes de 10 a 18`
- **THEN** el cuerpo contiene `Retiro en tienda` y esas instrucciones, y no contiene una dirección de despacho

### Requirement: Aviso al comerciante

Cuando un pedido pasa a `paid` y la tienda tiene un correo de avisos, el sistema MUST encolar un correo a esa dirección con el número de pedido, el total, los datos del comprador, las líneas, los datos de entrega y un enlace al pedido en el panel. Sin correo de avisos MUST NOT encolar ese mensaje.

#### Scenario: Tienda con correo de avisos

- **WHEN** queda pagado el pedido 12 de una tienda con correo de avisos `ventas@polerasnunoa.cl`
- **THEN** hay un mensaje encolado para `ventas@polerasnunoa.cl` con asunto `Nuevo pedido pagado - 12 ($29.970)`
- **THEN** el cuerpo contiene el nombre, el correo y el teléfono del comprador, y un enlace que termina en `/orders/` seguido del id del pedido

#### Scenario: Tienda sin correo de avisos

- **WHEN** queda pagado un pedido de una tienda sin correo de avisos
- **THEN** solo existe el mensaje del comprador

### Requirement: Encolado atómico con el pago

Los correos MUST encolarse dentro de la misma transacción que marca el pedido como pagado, de modo que existan si y solo si el pedido quedó `paid`.

#### Scenario: La transacción se revierte

- **WHEN** la transacción de pago se revierte después de encolar los correos
- **THEN** no queda ningún mensaje encolado para ese pedido

#### Scenario: Pedido marcado para revisión

- **WHEN** un cobro llega con monto distinto y el pedido queda marcado para revisión
- **THEN** no se encola ningún correo

### Requirement: Un correo por pedido y destinatario

El sistema MUST usar las claves de idempotencia `order:<id del pedido>:paid:buyer` y `order:<id del pedido>:paid:merchant`, de modo que encolar dos veces no duplique el mensaje.

#### Scenario: Encolado repetido

- **WHEN** el encolado de los correos de un mismo pedido se ejecuta dos veces
- **THEN** existe un solo mensaje para el comprador y uno solo para el comerciante

### Requirement: Modo de prueba identificado

Los correos de pedidos en modo de prueba MUST llevar el prefijo `[PRUEBA] ` en el asunto y un aviso visible en el cuerpo.

#### Scenario: Pedido de prueba

- **WHEN** queda pagado un pedido creado con una clave de prueba
- **THEN** el asunto empieza con `[PRUEBA] ` y el cuerpo contiene `Este es un pedido de prueba`

### Requirement: Contenido seguro

El sistema MUST escapar todo dato ingresado por el comprador o el comerciante antes de ponerlo en el HTML del correo, MUST NOT cargar imágenes ni recursos externos, y MUST NOT incluir el token del pedido.

#### Scenario: Nombre con HTML

- **WHEN** el nombre del comprador es `<script>alert(1)</script>`
- **THEN** el cuerpo contiene `&lt;script&gt;` y no contiene `<script>`

#### Scenario: Sin recursos externos ni token

- **WHEN** se genera cualquiera de los dos correos
- **THEN** el cuerpo no contiene `<img`, `<link`, `<script` ni el token del pedido

### Requirement: Cuerpos HTML enviados como HTML

El envío de correos del outbox MUST entregar al proveedor de correo como HTML los cuerpos que empiezan con `<!doctype html>`, y MUST seguir enviando como texto los demás.

#### Scenario: Cuerpo HTML

- **WHEN** el outbox envía un mensaje cuyo cuerpo empieza con `<!doctype html>`
- **THEN** el proveedor de correo recibe ese cuerpo en el campo HTML y una versión de texto derivada

#### Scenario: Cuerpo de texto

- **WHEN** el outbox envía un mensaje cuyo cuerpo es texto plano
- **THEN** el comportamiento es el mismo que antes de este change
