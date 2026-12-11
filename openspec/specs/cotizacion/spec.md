# cotizacion Specification

## Purpose

Calcular el detalle y el total de un carrito sin crear un pedido, con las mismas reglas que la creación del pedido.

## Requirements

### Requirement: Cotización sin efectos

`POST /api/public/v1/quotes` MUST devolver las líneas y los totales que tendría un pedido con esos productos y ese método de entrega, con la forma del esquema `Quote` del contrato. La cotización MUST NOT crear un pedido, avanzar la numeración ni guardar dato alguno.

#### Scenario: Cotización con despacho

- **WHEN** se cotizan 2 unidades de `polera-negra` con `shipping.method` `delivery`
- **THEN** la respuesta es 200 con `subtotal` 25980, `discount_total` 0, `shipping_total` 3990, `total` 29970 y `tax_included` 4785
- **THEN** `items` trae una línea con `name` `Polera negra`, `unit_price` 12990, `quantity` 2 y `total` 25980

#### Scenario: Cotización con retiro

- **WHEN** la tienda ofrece retiro y se cotiza 1 `polera-blanca` con `pickup`
- **THEN** la respuesta es 200 con `shipping_total` 0 y `total` 11990

#### Scenario: No deja rastro

- **WHEN** se cotiza diez veces el mismo carrito y después se crea un pedido
- **THEN** el pedido recibe el número que seguía antes de las cotizaciones y no existe ningún pedido adicional

#### Scenario: Orden de las líneas

- **WHEN** se cotizan `polera-blanca` y `polera-negra`, en ese orden
- **THEN** `items` trae las líneas en ese mismo orden

### Requirement: Mismas validaciones que el pedido

La cotización MUST rechazar con los mismos códigos, los mismos cuerpos y el mismo orden de evaluación que la creación del pedido: 422 `validation_failed`, 422 `shipping_method_unavailable` y 422 `cart_invalid`. MUST rechazar con 422 `validation_failed` cualquier campo no definido en `QuoteRequest`.

#### Scenario: Producto inexistente

- **WHEN** se cotiza `polera-roja`, que no existe
- **THEN** la respuesta es 422 `cart_invalid` y `error.items` trae `polera-roja` con `code` `not_found`

#### Scenario: Método no habilitado

- **WHEN** se cotiza con `pickup` y la tienda no ofrece retiro
- **THEN** la respuesta es 422 `shipping_method_unavailable`

#### Scenario: Cantidad inválida

- **WHEN** se cotiza con `items[0].quantity` 0
- **THEN** la respuesta es 422 `validation_failed` con la clave `items[0].quantity`

#### Scenario: Campo de precio

- **WHEN** un ítem de la cotización trae `"price": 1`
- **THEN** la respuesta es 422 `validation_failed`

### Requirement: El pedido se crea con el total cotizado

El sistema MUST calcular la cotización y el pedido por el mismo camino, de modo que un pedido enviado con los mismos productos y el mismo método de entrega y con `expected_total` igual al `total` de la cotización se cree, mientras no cambien el catálogo ni la configuración de la tienda entre las dos peticiones.

#### Scenario: Cotizar y comprar

- **WHEN** se cotiza un carrito y se envía el pedido con `expected_total` igual al `total` cotizado
- **THEN** la respuesta es 201 y `subtotal`, `discount_total`, `shipping_total`, `total` y `tax_included` del pedido son iguales a los de la cotización

#### Scenario: El catálogo cambió entre medio

- **WHEN** se cotiza, luego el catálogo cambia el precio de un producto del carrito, y se envía el pedido con el total cotizado
- **THEN** la respuesta es 409 `total_changed` y no se crea el pedido

### Requirement: Acceso y límite de la cotización

La cotización MUST exigir la clave publicable y el origen permitido igual que el resto de la API pública, MUST calcular solo con el catálogo y la configuración de la tienda de esa clave, y MUST tener un límite propio de peticiones por IP y minuto, configurable con `PUBLIC_QUOTE_RATE_LIMIT_PER_MIN` y de 60 por defecto.

#### Scenario: Sin clave

- **WHEN** se cotiza sin clave publicable
- **THEN** la respuesta es 401

#### Scenario: Producto de otra tienda

- **WHEN** se cotiza con la clave de la tienda A un producto que solo existe en el catálogo de la tienda B
- **THEN** la respuesta es 422 `cart_invalid` con `code` `not_found`

#### Scenario: Límite superado

- **WHEN** una IP supera el límite de cotizaciones por minuto
- **THEN** la respuesta es 429 con `error.code` igual a `rate_limited` y la cabecera `Retry-After`
