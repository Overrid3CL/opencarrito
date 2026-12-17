# datos-factura Specification

## Purpose

Pedir en el checkout los datos que el comerciante necesita para emitir una factura, guardarlos en el pedido y mostrárselos.

## Requirements

### Requirement: La tienda decide si ofrece factura

La tienda MUST tener una opción «Ofrecer factura en el checkout», desactivada al crearla, que se cambia con el permiso `store.manage`. La página MUST decir que Opencarrito no emite documentos tributarios.

#### Scenario: Tienda existente

- **WHEN** se consulta una tienda creada antes de este cambio
- **THEN** no ofrece factura

#### Scenario: Activar

- **WHEN** un administrador marca «Ofrecer factura en el checkout» y guarda
- **THEN** `GET /api/public/v1/config` devuelve `invoice.enabled` `true`

#### Scenario: Sin permiso

- **WHEN** un miembro sin `store.manage` envía el formulario de la tienda
- **THEN** la respuesta es 403 y la opción no cambia

### Requirement: Datos de factura en el pedido

`POST /api/public/v1/orders` MUST aceptar un objeto opcional `invoice` con razón social, RUT, giro y dirección (dirección, región y comuna), todos obligatorios, y MUST guardarlo en el pedido con el RUT normalizado y la comuna con su nombre oficial y su código. Los datos de factura MUST NOT cambiar ningún total.

#### Scenario: Pedido con factura

- **WHEN** la tienda ofrece factura y se crea un pedido con `invoice` de razón social `Comercial Los Aromos SpA`, el RUT `77.777.777-7`, giro `Venta al por menor de prendas de vestir` y dirección en `providencia`, `RM`
- **THEN** la respuesta es 201 y el pedido guarda la razón social, el RUT `77777777-7`, el giro y la comuna `Providencia` con su código

#### Scenario: Pedido sin factura

- **WHEN** se crea un pedido sin `invoice`
- **THEN** el pedido no tiene datos de factura

#### Scenario: Mismo total

- **WHEN** se crea el mismo carrito con y sin `invoice`
- **THEN** los totales de los dos pedidos son iguales

#### Scenario: La respuesta pública no expone los datos

- **WHEN** se consulta el pedido con su token
- **THEN** la respuesta no trae la razón social, el RUT ni la dirección de factura

### Requirement: Validación de los datos de factura

El sistema MUST rechazar con 422 `validation_failed`, con la ruta de cada campo en `error.fields`, un `invoice` con razón social vacía o de más de 200 caracteres, RUT inválido, giro vacío o de más de 100 caracteres, dirección vacía o de más de 200 caracteres, región inexistente o comuna que no pertenece a la región. MUST rechazar con la clave `invoice` un pedido que trae `invoice` cuando la tienda no ofrece factura.

#### Scenario: RUT inválido

- **WHEN** `invoice.rut` es `77.777.777-8`, cuyo dígito verificador no corresponde
- **THEN** la respuesta es 422 `validation_failed` con la clave `invoice.rut` y no se crea el pedido

#### Scenario: Campos vacíos

- **WHEN** `invoice` trae `business_name` y `activity` vacíos
- **THEN** `error.fields` tiene las claves `invoice.business_name` e `invoice.activity`

#### Scenario: Comuna de otra región

- **WHEN** `invoice.address` trae región `RM` y comuna `Arica`
- **THEN** `error.fields` tiene la clave `invoice.address.comuna`

#### Scenario: Campo desconocido

- **WHEN** `invoice` trae un campo que el contrato no define
- **THEN** la respuesta es 422 `validation_failed`

#### Scenario: La tienda no ofrece factura

- **WHEN** la tienda no ofrece factura y el pedido trae `invoice`
- **THEN** la respuesta es 422 `validation_failed` con la clave `invoice` y no se crea el pedido

### Requirement: El comerciante ve los datos de factura

El detalle del pedido en el panel MUST mostrar los datos de factura cuando el pedido los tiene. La lista de pedidos MUST marcar esos pedidos con «Factura» y MUST ofrecer un filtro «Con factura» que se combina con los demás filtros. El correo al comerciante y el cuerpo de `order.paid` MUST incluir los datos; el correo al comprador MUST confirmar a nombre de quién pidió la factura.

#### Scenario: Detalle

- **WHEN** el comerciante abre un pedido con factura
- **THEN** ve la tarjeta «Datos de factura» con razón social, RUT con puntos y guion, giro y dirección con comuna y región

#### Scenario: Pedido sin factura

- **WHEN** el comerciante abre un pedido sin factura
- **THEN** no hay tarjeta «Datos de factura»

#### Scenario: Filtro

- **WHEN** hay tres pedidos y uno pidió factura, y el comerciante activa «Con factura»
- **THEN** la lista muestra solo ese pedido, con la etiqueta «Factura»

#### Scenario: Correo al comerciante

- **WHEN** se paga un pedido con factura
- **THEN** el correo al comerciante trae el bloque «Datos de factura» con todos los campos

#### Scenario: Correo al comprador

- **WHEN** se paga un pedido con factura
- **THEN** el correo al comprador dice a nombre de qué razón social y RUT pidió la factura

#### Scenario: Webhook

- **WHEN** se paga un pedido con factura y hay un webhook configurado
- **THEN** el cuerpo trae `invoice` con razón social, RUT, giro y dirección; y `invoice` `null` en un pedido sin factura

#### Scenario: Texto con HTML

- **WHEN** la razón social es `<script>alert(1)</script>`
- **THEN** los correos y el panel la muestran como texto

### Requirement: Privacidad y aislamiento de los datos de factura

Los datos de factura MUST NOT escribirse en los registros de la aplicación ni entregarse por la API pública, y MUST verse solo en el panel de la organización dueña del pedido.

#### Scenario: Registros

- **WHEN** se crea un pedido con factura y luego falla su validación o su pago
- **THEN** ningún registro contiene la razón social, el RUT ni la dirección de factura

#### Scenario: Otra organización

- **WHEN** un usuario de la organización B abre el detalle de un pedido de A
- **THEN** la respuesta es 404

### Requirement: Boleta o factura en el checkout del widget

Cuando la tienda ofrece factura, el paso Datos MUST mostrar el grupo «Tipo de documento» con dos opciones excluyentes, «Boleta» y «Factura», con «Boleta» elegida al entrar. Con «Factura» elegida MUST mostrar los campos de razón social, RUT de la empresa, giro, dirección, región y comuna, validados antes de avanzar con el error junto a cada campo. El widget MUST enviar `invoice` solo con «Factura» elegida. Cuando la tienda no ofrece factura, MUST NOT mostrar el grupo.

#### Scenario: Tienda sin factura

- **WHEN** `config.invoice.enabled` es `false`
- **THEN** el paso Datos no muestra «Tipo de documento», «Boleta» ni «Factura»

#### Scenario: Boleta por defecto

- **WHEN** la tienda ofrece factura y el comprador llega al paso Datos por primera vez
- **THEN** el grupo «Tipo de documento» tiene «Boleta» elegida y no se ven los campos de factura

#### Scenario: Grupo con nombre

- **WHEN** una tecnología de asistencia llega al selector
- **THEN** lo encuentra como un grupo llamado «Tipo de documento» con dos botones de opción, «Boleta» y «Factura», de los que uno solo está elegido

#### Scenario: Elegir Factura

- **WHEN** el comprador elige «Factura»
- **THEN** aparecen los seis campos, cada uno con su etiqueta

#### Scenario: Campos incompletos

- **WHEN** el comprador elige «Factura», deja el giro vacío, escribe un RUT inválido y pulsa «Continuar»
- **THEN** no se avanza, «Giro» y «RUT de la empresa» muestran su error y el foco va al primero

#### Scenario: Enviar con factura

- **WHEN** el comprador elige «Factura», completa los datos y paga
- **THEN** `POST /orders` lleva `invoice` con los seis datos

#### Scenario: Enviar con boleta

- **WHEN** el comprador deja «Boleta» elegida y paga
- **THEN** `POST /orders` no lleva `invoice`

#### Scenario: Volver a Boleta

- **WHEN** el comprador completa los datos de factura, elige «Boleta» y paga
- **THEN** `POST /orders` no lleva `invoice`

#### Scenario: Volver a Factura conserva lo escrito

- **WHEN** el comprador completa los datos de factura, elige «Boleta» y vuelve a elegir «Factura»
- **THEN** los seis campos muestran lo que había escrito

#### Scenario: Con retiro en tienda

- **WHEN** el comprador eligió retiro y elige «Factura»
- **THEN** el widget carga la lista de comunas y el selector de comuna de la factura funciona

#### Scenario: No quedan en el navegador

- **WHEN** el comprador cierra la pestaña
- **THEN** los datos de factura no quedan guardados en `localStorage`
