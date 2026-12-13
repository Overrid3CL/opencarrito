# despacho-por-zona Specification

## Purpose

Cobrar el despacho según la región o la comuna de destino y el peso del carrito, con zonas y tarifas que el comerciante define en el panel.

## Requirements

### Requirement: Peso de los productos

`PUT /api/v1/catalog` MUST aceptar en cada producto un `weight_grams` opcional, entero entre 0 y 1000000, que vale 0 si falta, y `GET /api/v1/catalog` MUST devolverlo. El botón de compra MAY declararlo en `data-item-weight`, y la integración de Astro MUST extraerlo, sincronizarlo y detener la compilación si dos botones del mismo producto declaran pesos distintos.

#### Scenario: Producto con peso

- **WHEN** se sincroniza `polera-negra` con `weight_grams` 250
- **THEN** `GET /api/v1/catalog` devuelve ese producto con `weight_grams` 250

#### Scenario: Producto sin peso

- **WHEN** se sincroniza un producto sin `weight_grams`
- **THEN** queda con `weight_grams` 0

#### Scenario: Peso inválido

- **WHEN** un producto trae `weight_grams` −1, 1000001 o `"250"`
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].weight_grams`

#### Scenario: Cambiar el peso cuenta como actualización

- **WHEN** se sincroniza el mismo catálogo cambiando solo un peso
- **THEN** ese producto cuenta como `updated`

#### Scenario: Astro

- **WHEN** una página tiene el botón de `polera-negra` con `data-item-weight="250"`
- **THEN** el catálogo generado trae `weight_grams` 250

#### Scenario: Pesos contradictorios

- **WHEN** dos botones de `polera-negra` declaran 250 y 300
- **THEN** la compilación falla y el mensaje nombra el producto, `weight` y los dos archivos

### Requirement: Permiso para configurar el despacho

Solo los usuarios con el permiso `store.manage` MUST poder ver y cambiar el modo de despacho, las zonas y las tarifas.

#### Scenario: Sin permiso

- **WHEN** un miembro sin `store.manage` abre `/settings/shipping`
- **THEN** la respuesta es 403

### Requirement: Zonas de despacho

El sistema MUST permitir crear, editar y eliminar zonas, cada una con un nombre único en la organización, al menos un área (una región completa o una comuna) y al menos una tarifa. Una región completa o una comuna MUST pertenecer a lo más a una zona de la organización.

#### Scenario: Zona con una región completa

- **WHEN** se crea la zona `Santiago` con toda la región `RM` y las tarifas «hasta 1000 g, $2.990» y «hasta 5000 g, $4.990»
- **THEN** la zona aparece en la lista con «Metropolitana de Santiago (toda la región)» y sus dos tarifas

#### Scenario: Comuna ya usada

- **WHEN** la zona `Providencia` tiene la comuna Providencia y se intenta agregar esa comuna a otra zona
- **THEN** la respuesta marca el campo con el nombre de la zona que ya la tiene y no se guarda nada

#### Scenario: Región completa y comuna de esa región en zonas distintas

- **WHEN** la zona `Santiago` tiene toda la `RM` y se crea la zona `Providencia` con la comuna Providencia
- **THEN** ambas zonas quedan guardadas

#### Scenario: Zona sin áreas o sin tarifas

- **WHEN** se guarda una zona sin áreas o sin tarifas
- **THEN** la respuesta marca el problema y no se guarda nada

#### Scenario: Dos tarifas con el mismo límite

- **WHEN** una zona trae dos tarifas «hasta 1000 g»
- **THEN** la respuesta marca el campo y no se guarda nada

#### Scenario: Eliminar una zona

- **WHEN** se elimina una zona que usaron pedidos anteriores
- **THEN** la zona desaparece y esos pedidos siguen mostrando su nombre y su costo de envío

### Requirement: Modo de despacho de la tienda

La tienda MUST tener un modo de despacho, `flat` (costo fijo, el valor inicial) o `zones`. El sistema MUST rechazar el cambio a `zones` si no existe ninguna zona, y MUST rechazar eliminar la última zona mientras el modo es `zones`.

#### Scenario: Tienda existente

- **WHEN** se consulta una tienda creada antes de este cambio
- **THEN** su modo es `flat` y sus pedidos cuestan lo mismo que antes

#### Scenario: Activar sin zonas

- **WHEN** se guarda el modo «Por zonas» sin ninguna zona creada
- **THEN** la respuesta muestra «Crea al menos una zona antes de activar el despacho por zonas» y el modo no cambia

#### Scenario: Eliminar la última zona

- **WHEN** el modo es «Por zonas» y se intenta eliminar la única zona
- **THEN** la respuesta lo impide y la zona sigue existiendo

### Requirement: Zona de un destino

En modo `zones`, el sistema MUST resolver el destino a la zona que contiene su comuna; si ninguna, a la zona que contiene su región completa; si ninguna, el destino no tiene despacho.

#### Scenario: La comuna manda sobre la región

- **WHEN** `Santiago` tiene toda la `RM`, `Providencia` tiene la comuna Providencia, y el destino es Providencia
- **THEN** se usa la zona `Providencia`

#### Scenario: Resto de la región

- **WHEN** con esas zonas el destino es Maipú
- **THEN** se usa la zona `Santiago`

#### Scenario: Sin zona

- **WHEN** con esas zonas el destino es Arica
- **THEN** la cotización y el pedido responden 422 `shipping_destination_unavailable` con `error.reason` `no_zone`, y no se crea ningún pedido

### Requirement: Tarifa por peso

El peso de un carrito MUST ser la suma del peso de cada producto por su cantidad. En modo `zones` el costo de envío MUST ser el precio de la tarifa de menor límite que alcanza para ese peso, o el de la tarifa sin límite si ninguna alcanza; si no hay tarifa, el destino no tiene despacho para ese peso.

#### Scenario: Primer tramo

- **WHEN** `polera-negra` pesa 250 g, la zona `Santiago` cobra $2.990 hasta 1000 g y $4.990 hasta 5000 g, y se cotizan 2 unidades a Maipú
- **THEN** la respuesta trae `shipping_total` 2990, `total` 28970 y `tax_included` 4625

#### Scenario: Justo en el límite

- **WHEN** se cotizan 4 unidades (1000 g) a Maipú
- **THEN** `shipping_total` es 2990

#### Scenario: Segundo tramo

- **WHEN** se cotizan 5 unidades (1250 g) a Maipú
- **THEN** `shipping_total` es 4990

#### Scenario: Demasiado pesado

- **WHEN** se cotiza a Maipú un producto de 10000 g
- **THEN** la respuesta es 422 `shipping_destination_unavailable` con `error.reason` `too_heavy`

#### Scenario: Tarifa sin límite

- **WHEN** la zona `Regiones` cobra $4.990 hasta 1000 g y $9.990 sin límite, y se cotiza un producto de 10000 g a una comuna de esa zona
- **THEN** `shipping_total` es 9990

#### Scenario: Producto sin peso

- **WHEN** se cotiza a Maipú un producto con `weight_grams` 0
- **THEN** `shipping_total` es 2990

#### Scenario: Tarifa gratis

- **WHEN** la tarifa del tramo tiene precio 0
- **THEN** `shipping_total` es 0 y el envío se muestra «Gratis»

#### Scenario: Retiro

- **WHEN** la tienda está en modo `zones` y se cotiza con `pickup`
- **THEN** `shipping_total` es 0 y no se evalúa ninguna zona

### Requirement: El pedido guarda la zona y el peso

Un pedido con despacho MUST guardar el peso con que se calculó y, en modo `zones`, el nombre de la zona. Cambiar o eliminar la zona después MUST NOT alterar el pedido. El detalle del pedido en el panel, el correo al comerciante y el cuerpo de `order.paid` MUST informar la zona y el peso.

#### Scenario: Detalle en el panel

- **WHEN** el comerciante abre un pedido de 2 `polera-negra` despachado a Maipú
- **THEN** junto al envío se lee «Zona Santiago · 500 g»

#### Scenario: La tarifa cambia después

- **WHEN** se crea el pedido con envío 2990 y luego la tarifa sube a 3990
- **THEN** el pedido sigue mostrando 2990

#### Scenario: Webhook

- **WHEN** se paga ese pedido y hay un webhook configurado
- **THEN** el cuerpo trae `shipping_zone` `Santiago`, `shipping_weight_grams` 500 y el código de la comuna en `shipping_address.comuna_code`

#### Scenario: Costo fijo

- **WHEN** la tienda está en modo `flat` y se crea un pedido con despacho
- **THEN** el pedido guarda el peso y deja la zona vacía

### Requirement: Despacho por zona en el widget

En modo `zones` el paso Datos MUST mostrar la opción de despacho sin un monto, con el texto «se calcula según tu comuna», y la cotización MUST enviar la región y la comuna. Ante `shipping_destination_unavailable` el widget MUST quedar en el paso Datos y mostrar el motivo bajo la comuna.

#### Scenario: Etiqueta del método

- **WHEN** la tienda despacha por zonas y ofrece retiro
- **THEN** el paso Datos ofrece «Despacho a domicilio (se calcula según tu comuna)» y «Retiro en tienda (gratis)»

#### Scenario: Costo en el Resumen

- **WHEN** el comprador elige Maipú y continúa
- **THEN** la cotización lleva `shipping.address` `{"region":"RM","comuna":"Maipú"}` y el Resumen muestra envío `$2.990`

#### Scenario: Comuna sin despacho

- **WHEN** la cotización responde `shipping_destination_unavailable` con `reason` `no_zone`
- **THEN** el widget sigue en Datos y bajo la comuna se lee «No hacemos despacho a esta comuna»

#### Scenario: Demasiado pesado

- **WHEN** la cotización responde con `reason` `too_heavy`
- **THEN** bajo la comuna se lee «Tu pedido supera el peso máximo para despacho a esta comuna»

#### Scenario: Cambiar de comuna

- **WHEN** el comprador vuelve a Datos, cambia la comuna y continúa
- **THEN** el widget cotiza de nuevo

### Requirement: Auditoría y aislamiento del despacho

Cambiar el modo y crear, editar o eliminar una zona MUST quedar en la auditoría en la misma transacción que el cambio. Las zonas de una organización MUST NOT verse, editarse ni aplicarse desde otra.

#### Scenario: Auditoría

- **WHEN** un administrador crea la zona `Santiago`
- **THEN** la auditoría registra `shipping.zone_created` con el nombre de la zona

#### Scenario: Zona de otra organización

- **WHEN** un administrador de la organización B envía la edición de una zona de A
- **THEN** la respuesta es 404 y la zona no cambia

#### Scenario: Tarifas de otra tienda

- **WHEN** la tienda A cobra $2.990 a Maipú y la tienda B, también por zonas, no tiene zona para Maipú
- **THEN** una cotización con la clave de B responde `shipping_destination_unavailable`
