# cupones Specification

## Purpose

Códigos de descuento que el comerciante crea en el panel y el comprador aplica en el checkout.

## Requirements

### Requirement: Permiso para administrar cupones

Solo los usuarios con el permiso `coupon.manage` MUST poder ver, crear, editar, habilitar y deshabilitar cupones. Los administradores MUST tenerlo por defecto.

#### Scenario: Sin permiso

- **WHEN** un miembro sin `coupon.manage` abre `/coupons`
- **THEN** la respuesta es 403 y la navegación no le muestra «Cupones»

#### Scenario: Administrador

- **WHEN** un administrador abre `/coupons`
- **THEN** ve la lista de cupones de su organización

### Requirement: Crear y editar cupones

El sistema MUST guardar un cupón con un código de 3 a 40 caracteres de `A-Z 0-9 _ -` (normalizado a mayúsculas y único en la organización), un tipo (`percent` con valor de 1 a 100, o `fixed` con un monto de 1 a 999999999999), y opcionalmente una compra mínima, un tope de usos y fechas de inicio y término. El código MUST NOT poder cambiarse después de creado. Un cupón MUST NOT poder borrarse; se deshabilita.

#### Scenario: Crear un cupón porcentual

- **WHEN** se crea el cupón `verano10` de tipo porcentaje con valor 10
- **THEN** queda guardado con el código `VERANO10` y aparece en la lista como «10 %» y «Activo»

#### Scenario: Código repetido

- **WHEN** se crea otro cupón con el código `VERANO10`
- **THEN** la respuesta marca el campo con «Ya existe un cupón con ese código» y no se guarda nada

#### Scenario: Porcentaje fuera de rango

- **WHEN** se crea un cupón de porcentaje con valor 0 o 101
- **THEN** la respuesta marca el campo como inválido

#### Scenario: Fechas invertidas

- **WHEN** la fecha de término es anterior a la de inicio
- **THEN** la respuesta marca el campo como inválido

#### Scenario: Código con caracteres no permitidos

- **WHEN** se crea un cupón con el código `10% off`
- **THEN** la respuesta marca el campo como inválido

#### Scenario: Deshabilitar

- **WHEN** se deshabilita `VERANO10`
- **THEN** la lista lo muestra «Deshabilitado» y una cotización con ese código no lo aplica

#### Scenario: Editar no altera pedidos

- **WHEN** existe un pedido con `VERANO10` y descuento 2598, y el cupón se cambia a 20 %
- **THEN** el pedido sigue mostrando un descuento de 2598

### Requirement: Estado y usos en la lista

La lista MUST mostrar por cada cupón su descuento, su vigencia, sus usos en modo real (con el tope si lo hay) y su estado: «Activo», «Deshabilitado», «Programado», «Vencido» o «Agotado».

#### Scenario: Usos con tope

- **WHEN** un cupón con tope 100 tiene 3 pedidos pagados en modo real
- **THEN** la lista muestra «3 de 100»

#### Scenario: Agotado

- **WHEN** un cupón con tope 1 tiene un pedido pagado en modo real
- **THEN** la lista lo muestra «Agotado»

#### Scenario: Programado

- **WHEN** la fecha de inicio de un cupón es mañana
- **THEN** la lista lo muestra «Programado»

### Requirement: Descuento del cupón

El descuento MUST aplicarse solo al subtotal: un cupón porcentual descuenta `subtotal × porcentaje / 100` redondeado hacia abajo y uno de monto fijo descuenta su monto, sin superar el subtotal. El despacho MUST NOT descontarse. `total` MUST ser `subtotal` − `discount_total` + `shipping_total`.

#### Scenario: Diez por ciento

- **WHEN** se cotizan 2 `polera-negra` (25980) con despacho de 3990 y el cupón `VERANO10` de 10 %
- **THEN** la respuesta trae `discount_total` 2598, `total` 27372, `tax_included` 4370 y `coupon` `{"code":"VERANO10","applied":true}`

#### Scenario: Redondeo hacia abajo

- **WHEN** se cotiza 1 `polera-negra` (12990) con retiro y un cupón de 15 %
- **THEN** `discount_total` es 1948 y `total` es 11042

#### Scenario: Monto fijo

- **WHEN** se cotizan 2 `polera-negra` con despacho de 3990 y un cupón de $5.000
- **THEN** `discount_total` es 5000 y `total` es 24970

#### Scenario: Monto fijo mayor que el subtotal

- **WHEN** se cotizan 2 `polera-negra` con despacho de 3990 y un cupón de $50.000
- **THEN** `discount_total` es 25980 y `total` es 3990

#### Scenario: Código en minúsculas y con espacios

- **WHEN** se cotiza con `coupon` ` verano10 `
- **THEN** el cupón `VERANO10` se aplica

### Requirement: Cupón que no se aplica

Un cupón que no existe, está deshabilitado, aún no empieza, ya terminó, agotó sus usos o dejaría el total en 0 MUST informarse con `reason` `invalid`, sin distinguir la causa; uno cuyo subtotal mínimo no se alcanza, con `reason` `min_subtotal` y el monto mínimo. La cotización MUST responder 200 con los totales sin descuento. La creación del pedido MUST responder 422 `coupon_invalid` con `error.reason` y MUST NOT crear el pedido.

#### Scenario: Código inexistente al cotizar

- **WHEN** se cotiza con `coupon` `NOEXISTE`
- **THEN** la respuesta es 200 con `discount_total` 0 y `coupon` `{"code":"NOEXISTE","applied":false,"reason":"invalid"}`

#### Scenario: Compra mínima

- **WHEN** el cupón exige una compra mínima de 30000 y el subtotal es 25980
- **THEN** `coupon` es `{"code":"VERANO10","applied":false,"reason":"min_subtotal","min_subtotal":30000}`

#### Scenario: Cupón vencido

- **WHEN** la fecha de término del cupón ya pasó
- **THEN** `coupon.reason` es `invalid`

#### Scenario: Total en cero

- **WHEN** se cotiza con retiro y un cupón de 100 %
- **THEN** el cupón no se aplica, `reason` es `invalid` y el total es el subtotal

#### Scenario: Pedido con un cupón inválido

- **WHEN** se envía un pedido con `coupon` `NOEXISTE`
- **THEN** la respuesta es 422 `coupon_invalid` con `error.reason` `invalid` y no se crea ningún pedido

#### Scenario: Forma inválida

- **WHEN** `coupon` es un número o una cadena de más de 40 caracteres
- **THEN** la respuesta es 422 `validation_failed` con la clave `coupon`

### Requirement: Tope de usos

Un uso MUST contarse por cada pedido del cupón, en el mismo modo, que está pagado o que está pendiente de pago y no ha vencido. Un pedido vencido o cancelado MUST dejar de contar. El sistema MUST garantizar que los usos no superen el tope aunque lleguen pedidos al mismo tiempo. Los pedidos de prueba MUST NOT consumir usos del modo real.

#### Scenario: Último uso

- **WHEN** un cupón con tope 1 tiene un pedido pendiente de pago y llega otro pedido con el mismo cupón
- **THEN** la respuesta es 422 `coupon_invalid`

#### Scenario: Dos pedidos simultáneos

- **WHEN** un cupón con tope 1 no tiene usos y llegan dos pedidos válidos al mismo tiempo
- **THEN** uno se crea y el otro recibe 422 `coupon_invalid`

#### Scenario: El pedido vence

- **WHEN** el único pedido de un cupón con tope 1 vence sin pagarse
- **THEN** el cupón se puede usar otra vez

#### Scenario: Pedido cancelado

- **WHEN** el comerciante cancela el único pedido de un cupón con tope 1
- **THEN** el cupón se puede usar otra vez

#### Scenario: Modo de prueba

- **WHEN** un cupón con tope 1 tiene un pedido pagado con la clave de prueba
- **THEN** un pedido con la clave real y ese cupón se crea

### Requirement: El pedido guarda el cupón

Un pedido creado con un cupón MUST guardar el código y el descuento, y MUST informarlos en `coupon` y `discount_total`. Un pedido sin cupón MUST informar `coupon` `null`.

#### Scenario: Pedido con cupón

- **WHEN** se crea un pedido de 2 `polera-negra` con despacho, `coupon` `VERANO10` y `expected_total` 27372
- **THEN** la respuesta es 201 con `discount_total` 2598, `total` 27372 y `coupon` `{"code":"VERANO10"}`

#### Scenario: Total esperado sin el descuento

- **WHEN** se envía ese pedido con `expected_total` 29970
- **THEN** la respuesta es 409 `total_changed` y `error.preview` trae `discount_total` 2598 y `total` 27372

#### Scenario: Pedido sin cupón

- **WHEN** se crea un pedido sin `coupon`
- **THEN** la respuesta trae `coupon` `null` y `discount_total` 0

### Requirement: Cupón en el Resumen del widget

El Resumen MUST ofrecer «¿Tienes un cupón?», que muestra el campo «Código de cupón» y el botón «Aplicar». Al aplicar, el widget MUST cotizar de nuevo con el código y mostrar el resultado: con el cupón aplicado, una fila «Descuento» con el código y el monto, y la opción «Quitar»; sin aplicar, un mensaje bajo el campo. El widget MUST enviar el código aplicado al crear el pedido.

#### Scenario: Aplicar

- **WHEN** el comprador escribe `verano10` y pulsa «Aplicar»
- **THEN** el Resumen muestra «Descuento (VERANO10)» con `−$2.598`, el total `$27.372` y el botón «Pagar $27.372»

#### Scenario: Código inválido

- **WHEN** el comprador aplica un código que no existe
- **THEN** bajo el campo se lee «El cupón no es válido o ya no está disponible» y los totales no cambian

#### Scenario: Compra mínima

- **WHEN** el cupón exige una compra mínima de 30000
- **THEN** bajo el campo se lee «Este cupón requiere una compra mínima de $30.000»

#### Scenario: Quitar

- **WHEN** el comprador pulsa «Quitar»
- **THEN** la fila «Descuento» desaparece y el total vuelve a `$29.970`

#### Scenario: Pagar con cupón

- **WHEN** el comprador pulsa «Pagar $27.372»
- **THEN** `POST /orders` lleva `coupon` `VERANO10` y `expected_total` 27372

#### Scenario: El cupón se agotó entre medio

- **WHEN** la creación del pedido responde 422 `coupon_invalid`
- **THEN** el widget vuelve al Resumen sin el cupón, muestra «El cupón no es válido o ya no está disponible» y el total sin descuento

### Requirement: El descuento se muestra a quien lo necesita

El detalle del pedido en el panel, el correo al comprador y el correo al comerciante MUST mostrar una fila «Descuento» con el código y el monto cuando el pedido tiene descuento, y MUST NOT mostrarla cuando no lo tiene. El cuerpo de `order.paid` MUST traer `coupon` con el código, o `null`.

#### Scenario: Detalle en el panel

- **WHEN** el comerciante abre un pedido con `VERANO10`
- **THEN** entre el subtotal y el envío se lee «Descuento (VERANO10)» y `−$2.598`

#### Scenario: Pedido sin descuento

- **WHEN** el comerciante abre un pedido sin cupón
- **THEN** no hay fila «Descuento»

#### Scenario: Correos

- **WHEN** se paga un pedido con `VERANO10`
- **THEN** los dos correos muestran la fila «Descuento (VERANO10)» y el total con el descuento

#### Scenario: Webhook

- **WHEN** se paga un pedido con `VERANO10` y hay un webhook configurado
- **THEN** el cuerpo trae `discount_total` 2598 y `coupon` `{"code":"VERANO10"}`

### Requirement: Auditoría y aislamiento de cupones

Crear, editar, habilitar y deshabilitar un cupón MUST quedar en la auditoría en la misma transacción que el cambio. Un cupón MUST existir solo para su organización: ni el panel ni la API pública de otra organización lo ven o lo aplican.

#### Scenario: Auditoría

- **WHEN** un administrador crea `VERANO10`
- **THEN** la auditoría registra `coupon.created` con el código y el usuario

#### Scenario: Cupón de otra tienda

- **WHEN** se cotiza con la clave de la tienda B el código `VERANO10`, que existe solo en la tienda A
- **THEN** `coupon.reason` es `invalid`

#### Scenario: Editar el cupón de otra organización

- **WHEN** un administrador de la organización B envía `POST /coupons/{id}` con el id de un cupón de A
- **THEN** la respuesta es 404 y el cupón no cambia
