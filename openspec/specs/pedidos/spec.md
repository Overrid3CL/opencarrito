# pedidos Specification

## Purpose

Define cómo se crea un pedido a partir del carrito del comprador, cómo se calculan sus totales, cómo se consulta con su token y cuándo vence.

Los ejemplos usan una tienda con despacho habilitado a 3990, retiro deshabilitado, y un catálogo con `polera-negra` a 12990 (`max_quantity` 5) y `polera-blanca` a 11990.

## Requirements

### Requirement: Los precios salen del catálogo

El sistema MUST calcular cada línea del pedido con el nombre y el precio del catálogo de la tienda al momento de crear el pedido, y MUST guardar esos valores en el pedido. El sistema MUST rechazar con 422 `validation_failed` cualquier cuerpo que traiga campos no definidos en el contrato, incluidos precios.

#### Scenario: Pedido válido

- **WHEN** se envían 2 unidades de `polera-negra` con despacho y `expected_total` 29970
- **THEN** la respuesta es 201 con `subtotal` 25980, `shipping_total` 3990, `total` 29970, `tax_included` 4785, `status` `pending_payment` y `number` 1
- **THEN** la línea trae `name` `Polera negra`, `unit_price` 12990, `quantity` 2 y `total` 25980

#### Scenario: El cliente intenta enviar un precio

- **WHEN** un ítem del cuerpo trae `"price": 1`
- **THEN** la respuesta es 422 `validation_failed` y no se crea ningún pedido

#### Scenario: El precio cambia después de crear el pedido

- **WHEN** se crea un pedido y luego el catálogo cambia el precio de `polera-negra` a 15990
- **THEN** consultar el pedido sigue devolviendo `unit_price` 12990 y `total` 29970

### Requirement: Validación de los datos del comprador

El sistema MUST validar el cuerpo según el esquema `CreateOrderRequest` del contrato y responder 422 `validation_failed` con un mensaje por campo en `error.fields`, usando como clave la ruta del campo.

#### Scenario: Campos inválidos

- **WHEN** se envía `customer.email` `ana@`, `customer.name` vacío e `items[0].quantity` 0
- **THEN** la respuesta es 422 `validation_failed` y `error.fields` tiene las claves `customer.email`, `customer.name` e `items[0].quantity`

#### Scenario: Despacho sin dirección

- **WHEN** `shipping.method` es `delivery` y no viene `shipping.address`
- **THEN** la respuesta es 422 `validation_failed` con la clave `shipping.address`

#### Scenario: Región inexistente

- **WHEN** `shipping.address.region` es `XX`
- **THEN** la respuesta es 422 `validation_failed` con la clave `shipping.address.region`

#### Scenario: RUT inválido

- **WHEN** `customer.rut` es `12.345.678-9`
- **THEN** la respuesta es 422 `validation_failed` con la clave `customer.rut`

#### Scenario: Datos normalizados

- **WHEN** se crea un pedido con `customer.email` ` Ana@Example.COM ` y `customer.rut` `12.345.678-5`
- **THEN** el pedido guarda el correo `ana@example.com` y el RUT `12345678-5`

#### Scenario: Cuerpo que no es JSON

- **WHEN** el cuerpo no es JSON válido o supera 64 KiB
- **THEN** la respuesta es 422 `validation_failed`

### Requirement: Método de entrega disponible

El sistema MUST rechazar con 422 `shipping_method_unavailable` un pedido cuyo método de entrega no está habilitado en la tienda. El costo de envío MUST ser 0 para `pickup`; para `delivery`, el costo fijo de la tienda si su modo de despacho es `flat`, o la tarifa de la zona del destino para el peso del carrito si es `zones`.

#### Scenario: Retiro deshabilitado

- **WHEN** se envía `shipping.method` `pickup` y la tienda no ofrece retiro
- **THEN** la respuesta es 422 con `error.code` `shipping_method_unavailable`

#### Scenario: Retiro habilitado

- **WHEN** la tienda habilita el retiro y se envía 1 `polera-blanca` con `pickup` y `expected_total` 11990
- **THEN** la respuesta es 201 con `shipping_total` 0 y `total` 11990

#### Scenario: Costo fijo

- **WHEN** la tienda está en modo `flat` con costo 3990 y se envían 2 `polera-negra` con despacho a cualquier comuna
- **THEN** la respuesta trae `shipping_total` 3990

#### Scenario: Por zona

- **WHEN** la tienda está en modo `zones`, la zona del destino cobra 2990 para ese peso, y se envían 2 `polera-negra` con `expected_total` 28970
- **THEN** la respuesta es 201 con `shipping_total` 2990 y `total` 28970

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

### Requirement: Confirmación del total

El sistema MUST comparar `expected_total` con el total calculado. Si difieren, MUST responder 409 `total_changed` con el detalle calculado en `error.preview` y MUST NOT crear el pedido.

#### Scenario: Total distinto

- **WHEN** se envían 2 `polera-negra` con despacho y `expected_total` 25980
- **THEN** la respuesta es 409 `total_changed` y `error.preview` trae `subtotal` 25980, `shipping_total` 3990, `total` 29970, `tax_included` 4785 y las líneas
- **THEN** no existe ningún pedido nuevo y el contador de pedidos no avanzó

### Requirement: Orden de las validaciones

El sistema MUST evaluar en este orden y responder con el primer error que encuentre: formato y campos, método de entrega, carrito contra catálogo, destino del despacho, cupón, total esperado.

#### Scenario: Varios errores a la vez

- **WHEN** el cuerpo tiene un correo inválido y además un producto inexistente
- **THEN** la respuesta es 422 `validation_failed`, no `cart_invalid`

#### Scenario: Carrito inválido y cupón inválido

- **WHEN** el carrito trae un producto inexistente y además un cupón que no existe
- **THEN** la respuesta es 422 `cart_invalid`, no `coupon_invalid`

#### Scenario: Cupón inválido y total distinto

- **WHEN** el cupón no existe y `expected_total` no coincide con ningún total
- **THEN** la respuesta es 422 `coupon_invalid`, no `total_changed`

#### Scenario: Carrito inválido y destino sin despacho

- **WHEN** el carrito trae un producto inexistente y el destino no tiene zona
- **THEN** la respuesta es 422 `cart_invalid`, no `shipping_destination_unavailable`

#### Scenario: Destino sin despacho y cupón inválido

- **WHEN** el destino no tiene zona y el cupón no existe
- **THEN** la respuesta es 422 `shipping_destination_unavailable`, no `coupon_invalid`

### Requirement: Numeración correlativa por tienda y modo

El sistema MUST numerar los pedidos de cada tienda desde 1, sin repetir, con una secuencia independiente para el modo de prueba y el modo real.

#### Scenario: Secuencias separadas

- **WHEN** una tienda crea dos pedidos con la clave de prueba y uno con la clave real
- **THEN** los de prueba tienen los números 1 y 2 y el real tiene el número 1

#### Scenario: Creación concurrente

- **WHEN** 20 pedidos de la misma tienda y modo se crean al mismo tiempo
- **THEN** sus números son exactamente los enteros del 1 al 20

### Requirement: Token del pedido

El sistema MUST generar para cada pedido un token aleatorio de 32 bytes codificado en base64url sin relleno (43 caracteres), MUST entregarlo solo en la respuesta de creación, MUST guardar solo su SHA-256 y MUST NOT escribirlo en logs ni en métricas.

#### Scenario: Solo el hash en la base

- **WHEN** se crea un pedido
- **THEN** ninguna columna de la base contiene el token y `orders.token_hash` es el SHA-256 del token en hexadecimal

#### Scenario: El token no llega a los logs

- **WHEN** se pide `GET /api/public/v1/orders/{token}`
- **THEN** la línea de log de esa petición contiene `/api/public/v1/orders/[token]` y no contiene el token

### Requirement: Consulta del pedido por token

`GET /api/public/v1/orders/{token}` MUST devolver el pedido con la forma del esquema `Order` solo si el token corresponde a un pedido de la misma tienda y modo que la clave publicable. En cualquier otro caso MUST responder el mismo 404 `not_found`.

#### Scenario: Consulta correcta

- **WHEN** se consulta con el token y la clave de prueba con que se creó el pedido
- **THEN** la respuesta es 200 con el pedido y no incluye el campo `token`

#### Scenario: Token de otra tienda, de otro modo, desconocido o mal formado

- **WHEN** se consulta el token con la clave de otra tienda, con la clave real de la misma tienda, con un token inexistente de 43 caracteres o con `abc`
- **THEN** las cuatro respuestas son 404 con el mismo cuerpo salvo `request_id`

### Requirement: Vencimiento

El sistema MUST fijar el vencimiento de un pedido 2 horas después de su creación, y MUST pasar a `expired` los pedidos en `pending_payment` cuyo vencimiento ya pasó.

#### Scenario: Pedido vencido

- **WHEN** pasan más de 2 horas desde la creación de un pedido sin pagar y corre la tarea de vencimiento
- **THEN** el pedido queda en `expired`

#### Scenario: Pedido pagado no vence

- **WHEN** corre la tarea de vencimiento sobre un pedido `paid` creado hace 3 horas
- **THEN** el pedido sigue en `paid`

### Requirement: Marcar como pagado en un solo lugar

El sistema MUST cambiar un pedido a `paid` únicamente mediante `order.Service.MarkPaid`, que MUST aceptar el cambio solo desde `pending_payment` o `expired` y MUST registrar la fecha de pago.

#### Scenario: Desde pendiente y desde vencido

- **WHEN** se llama a `MarkPaid` sobre un pedido `pending_payment` y sobre otro `expired`
- **THEN** ambos quedan `paid` con `paid_at`

#### Scenario: Pedido ya pagado

- **WHEN** se llama a `MarkPaid` sobre un pedido `paid`
- **THEN** devuelve `ErrNotPayable` y el pedido conserva su `paid_at` original

### Requirement: Marca de revisión

El sistema MUST poder marcar un pedido para revisión con un motivo sin cambiar su estado, y MUST NOT incluir esa marca en las respuestas de la API pública.

#### Scenario: Marcar para revisión

- **WHEN** se marca un pedido `pending_payment` con el motivo `amount_mismatch`
- **THEN** el pedido sigue `pending_payment`, queda marcado y guarda el motivo
- **THEN** `GET /api/public/v1/orders/{token}` no contiene `needs_review` ni `review_reason`

### Requirement: Límite de creación de pedidos

El sistema MUST limitar `POST /api/public/v1/orders` por IP a la cantidad por minuto de `PUBLIC_ORDER_RATE_LIMIT_PER_MIN` (20 por defecto), además del límite general de la API pública.

#### Scenario: Demasiados pedidos

- **WHEN** una IP crea más pedidos por minuto que el límite
- **THEN** la respuesta es 429 `rate_limited`

### Requirement: Aislamiento entre organizaciones y modos

Toda lectura y escritura de pedidos MUST filtrar por organización y por modo.

#### Scenario: Catálogo de otra tienda

- **WHEN** la tienda A crea un pedido con un `id` de producto que solo existe en el catálogo de la tienda B
- **THEN** la respuesta es 422 `cart_invalid` con `not_found`

### Requirement: Descuento en los totales

Todo pedido MUST informar `discount_total` junto a los demás totales, con valor 0 cuando no hay descuento, y MUST cumplir `total` = `subtotal` − `discount_total` + `shipping_total`, con `discount_total` entre 0 y `subtotal` y `total` mayor o igual a 1. La misma forma MUST usarse en `error.preview` de `total_changed`.

#### Scenario: Pedido sin descuento

- **WHEN** se crea un pedido de 2 `polera-negra` con despacho
- **THEN** la respuesta trae `subtotal` 25980, `discount_total` 0, `shipping_total` 3990 y `total` 29970

#### Scenario: Pedidos anteriores

- **WHEN** se consulta un pedido creado antes de este cambio
- **THEN** la respuesta trae `discount_total` 0 y los demás totales sin cambios

#### Scenario: Detalle del total cambiado

- **WHEN** la creación responde 409 `total_changed`
- **THEN** `error.preview` trae `discount_total`
