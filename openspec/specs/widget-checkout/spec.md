# widget-checkout Specification

## Purpose

Define el recorrido de compra dentro del widget: qué pide al comprador, qué le muestra antes de pagar, cómo reacciona a cada respuesta del servidor y qué le informa al volver de la pasarela.

Los ejemplos usan una tienda con despacho a 3990 y retiro habilitado, la pasarela `fake`, y un carrito con 2 `Polera negra` a 12990.

## Requirements

### Requirement: Configuración de la tienda

Al pasar del carrito al checkout el widget MUST pedir `GET /api/public/v1/config` y usar su respuesta para decidir qué métodos de entrega y qué pasarelas ofrecer. MUST conservar la respuesta durante la visita y volver a pedirla cuando el servidor responda `shipping_method_unavailable` o `gateway_unavailable`.

#### Scenario: Solo despacho

- **WHEN** la tienda solo tiene despacho habilitado
- **THEN** el paso Datos no ofrece elegir método y muestra los campos de dirección

#### Scenario: Despacho y retiro

- **WHEN** la tienda tiene ambos métodos
- **THEN** el paso Datos ofrece «Despacho a domicilio ($3.990)» y «Retiro en tienda (gratis)»

#### Scenario: Sin medios de pago

- **WHEN** la configuración trae `gateways` vacío
- **THEN** el paso Resumen muestra «Esta tienda aún no tiene medios de pago habilitados» y el botón de pagar está deshabilitado

#### Scenario: Dominio no autorizado

- **WHEN** la configuración responde 403 `origin_not_allowed`
- **THEN** el panel muestra «Esta tienda no está disponible en este momento» y la consola recibe un error con `[opencarrito] origin_not_allowed` y el mensaje del servidor

### Requirement: Datos del comprador

El paso Datos MUST pedir correo y nombre (obligatorios), teléfono y RUT (opcionales) y, con despacho, dirección, comuna y región (obligatorios) y un complemento de dirección (opcional). La región MUST elegirse de la lista de las 16 regiones. El widget MUST validar antes de avanzar y mostrar el error junto a cada campo.

#### Scenario: Campos obligatorios vacíos

- **WHEN** se pulsa «Continuar» con el correo y el nombre vacíos
- **THEN** no se avanza, cada campo muestra su error y el foco va al primer campo con error

#### Scenario: Correo mal escrito

- **WHEN** se escribe el correo `ana@` y se pulsa «Continuar»
- **THEN** no se avanza y el campo muestra «El correo no es válido», no el aviso propio del navegador

#### Scenario: RUT inválido

- **WHEN** se escribe el RUT `12.345.678-9`
- **THEN** el campo muestra «El RUT no es válido»

#### Scenario: Retiro en tienda

- **WHEN** se elige «Retiro en tienda»
- **THEN** los campos de dirección desaparecen y se muestran las instrucciones de retiro de la tienda

#### Scenario: Los datos sobreviven a la ida y vuelta

- **WHEN** el comprador completa los datos, va a la pasarela, el pago falla y vuelve al sitio en la misma pestaña
- **THEN** el paso Datos conserva lo que escribió

#### Scenario: Los datos no quedan en el navegador

- **WHEN** el comprador cierra la pestaña
- **THEN** sus datos personales no quedan guardados en `localStorage`

### Requirement: Resumen antes de pagar

El paso Resumen MUST mostrar las líneas, el subtotal, el costo de envío según el método elegido, el total, y la pasarela con la que se pagará (con un selector si hay más de una). El botón principal MUST decir «Pagar» seguido del total.

#### Scenario: Total con despacho

- **WHEN** se llega al Resumen con despacho
- **THEN** se ve subtotal `$25.980`, envío `$3.990`, total `$29.970` y el botón «Pagar $29.970»

#### Scenario: Total con retiro

- **WHEN** se llega al Resumen con retiro
- **THEN** se ve envío «Gratis» y el botón «Pagar $25.980»

### Requirement: Crear el pedido e iniciar el pago

Al pulsar «Pagar» el widget MUST enviar `POST /orders` con los identificadores y cantidades del carrito, los datos del comprador, la entrega y `expected_total` igual al total mostrado, sin enviar precios. Con el pedido creado MUST enviar `POST /orders/{token}/payments` con la pasarela elegida y como `return_url` la dirección de la página actual sin el parámetro `opencarrito_order`, y MUST llevar el navegador a `redirect_url`.

#### Scenario: Compra normal

- **WHEN** se pulsa «Pagar $29.970»
- **THEN** el cuerpo de `POST /orders` trae `items` `[{"id":"polera-negra","quantity":2}]`, `expected_total` 29970 y ningún campo de precio
- **THEN** se emite `order.created` con el número y el total del pedido
- **THEN** el navegador navega al `redirect_url` que devolvió el servidor

#### Scenario: Doble clic

- **WHEN** se pulsa «Pagar» dos veces seguidas
- **THEN** se envía un solo `POST /orders` y el botón queda deshabilitado con el texto «Procesando…»

#### Scenario: Reintento sin duplicar el pedido

- **WHEN** el inicio del pago falla con `gateway_error` y el comprador pulsa «Intentar de nuevo» sin cambiar el carrito ni sus datos
- **THEN** el widget repite `POST /orders/{token}/payments` con el mismo token y no crea otro pedido

#### Scenario: El carrito cambió

- **WHEN** después de crear un pedido el comprador vuelve al carrito, cambia una cantidad y pulsa «Pagar»
- **THEN** el widget crea un pedido nuevo

### Requirement: El total cambió

Ante `409 total_changed` el widget MUST mostrar que los precios cambiaron, MUST mostrar las líneas y los totales de `error.preview`, MUST actualizar los precios y nombres del carrito con esos valores y MUST pedir una confirmación explícita antes de volver a enviar el pedido con el total nuevo.

#### Scenario: Precio manipulado o desactualizado

- **WHEN** el carrito local dice 2 × `$1` y el servidor responde `total_changed` con un total de 29970
- **THEN** el panel muestra «Los precios cambiaron», las líneas a `$12.990` y el botón «Confirmar y pagar $29.970»
- **THEN** no se navega a ninguna pasarela hasta que el comprador pulsa ese botón

#### Scenario: Confirmación

- **WHEN** el comprador pulsa «Confirmar y pagar $29.970»
- **THEN** se envía `POST /orders` con `expected_total` 29970

### Requirement: El carrito no se puede vender

Ante `422 cart_invalid` el widget MUST indicar en cada línea afectada el problema («Ya no está disponible» o «Máximo N unidades»), MUST ofrecer «Actualizar carrito», que quita los productos no disponibles y ajusta las cantidades, y MUST volver al paso del carrito.

#### Scenario: Producto retirado y cantidad excedida

- **WHEN** el servidor responde `cart_invalid` con `not_found` para un producto y `max_quantity_exceeded` con máximo 5 para otro
- **THEN** el panel marca ambas líneas con su mensaje
- **THEN** al pulsar «Actualizar carrito» la primera línea desaparece y la segunda queda con 5 unidades

### Requirement: Datos rechazados por el servidor

Ante `422 validation_failed` el widget MUST volver al paso Datos y mostrar cada mensaje de `error.fields` junto al campo correspondiente. Ante `422 shipping_method_unavailable` MUST volver a pedir la configuración y volver al paso Datos con un aviso.

#### Scenario: Correo rechazado

- **WHEN** el servidor responde `validation_failed` con `fields` `{"customer.email": "El correo no es válido."}`
- **THEN** el panel muestra el paso Datos con ese mensaje bajo el campo de correo

### Requirement: Errores al iniciar el pago

El widget MUST reaccionar a cada error de `POST /orders/{token}/payments` así: `order_not_payable`, descartar el pedido guardado y volver al Resumen para crear otro; `payment_in_progress`, reintentar una vez después de 1,5 segundos y, si persiste, pedir al comprador que espere unos minutos; `gateway_unavailable`, volver a pedir la configuración; `gateway_error`, mostrar «El medio de pago no respondió» con «Intentar de nuevo».

#### Scenario: Pedido vencido

- **WHEN** el servidor responde 409 `order_not_payable`
- **THEN** el widget olvida ese pedido y el siguiente «Pagar» crea uno nuevo

#### Scenario: La pasarela no responde

- **WHEN** el servidor responde 502 `gateway_error`
- **THEN** el panel muestra «El medio de pago no respondió» y el botón «Intentar de nuevo»

### Requirement: Errores de red y de límite

Ante un fallo de red o una respuesta que no llega en 20 segundos el widget MUST mostrar «No pudimos conectar. Revisa tu conexión e intenta de nuevo.» y permitir reintentar. Ante 429 MUST mostrar «Demasiados intentos. Espera un momento.». Ante cualquier otro error MUST mostrar un mensaje genérico y escribir el código en la consola. En ningún caso MUST perder el carrito ni los datos escritos.

#### Scenario: Sin conexión

- **WHEN** `fetch` falla al crear el pedido
- **THEN** el panel muestra el mensaje de conexión, el carrito y los datos siguen intactos y hay un botón para reintentar

#### Scenario: Error inesperado

- **WHEN** el servidor responde 500
- **THEN** el panel muestra «Algo salió mal. Intenta de nuevo en unos minutos.» y la consola recibe `[opencarrito]` con el estado HTTP

### Requirement: Resultado al volver de la pasarela

Cuando la página carga con el parámetro `opencarrito_order`, el widget MUST quitar ese parámetro de la barra de direcciones sin recargar, abrir el panel en el paso Resultado y consultar `GET /orders/{token}`. Un valor que no tiene la forma de un token MUST ignorarse.

#### Scenario: Pago aprobado

- **WHEN** la página carga con `?opencarrito_order=` seguido de un token y el pedido está `paid`
- **THEN** el panel muestra «¡Gracias por tu compra!», el número de pedido y que se envió un correo de confirmación
- **THEN** el carrito queda vacío, el pedido guardado se olvida y se emite `order.paid` con el número y el total
- **THEN** la barra de direcciones ya no contiene `opencarrito_order`

#### Scenario: Pago rechazado o anulado

- **WHEN** el pedido está `pending_payment` con `last_payment_status` `failed` o `cancelled`
- **THEN** el panel muestra «El pago no se completó», conserva el carrito y ofrece «Intentar de nuevo»
- **THEN** se emite `order.failed` con el número y el motivo

#### Scenario: Reintento tras un pago rechazado

- **WHEN** el panel muestra «El pago no se completó» después de volver de la pasarela y el comprador pulsa «Intentar de nuevo»
- **THEN** el panel muestra el Resumen con las líneas, el total y el botón «Pagar»
- **WHEN** pulsa «Pagar» sin haber cambiado el carrito ni sus datos
- **THEN** se inicia un pago nuevo para el mismo pedido y no se crea otro pedido

#### Scenario: Script cargado en el encabezado

- **WHEN** el script del widget se carga de forma síncrona dentro de `<head>` y la URL trae `opencarrito_order`
- **THEN** el parámetro se quita de la URL de inmediato
- **THEN** cuando el documento termina de cargar, el panel se abre en el paso Resultado y se emite `opencarrito:ready`

#### Scenario: Pago aún sin confirmar

- **WHEN** el pedido está `pending_payment` con `last_payment_status` `pending`
- **THEN** el panel muestra «Estamos confirmando tu pago…» y vuelve a consultar cada 3 segundos
- **THEN** si pasa a `paid` muestra el resultado aprobado
- **THEN** si después de 20 consultas sigue pendiente, muestra «Aún no recibimos la confirmación. Te avisaremos por correo cuando se confirme.» y deja de consultar

#### Scenario: Pedido vencido

- **WHEN** el pedido está `expired`
- **THEN** el panel muestra «Este pedido venció» y ofrece volver al carrito

#### Scenario: Token desconocido o mal formado

- **WHEN** la página carga con `?opencarrito_order=abc`, o con un token bien formado que el servidor no reconoce
- **THEN** el parámetro se quita de la barra de direcciones y el panel no se abre

#### Scenario: Recarga de la página de resultado

- **WHEN** después de ver el resultado aprobado el comprador recarga la página
- **THEN** el panel no se abre y `order.paid` no se emite otra vez

### Requirement: Navegación entre pasos

El panel MUST mostrar en qué paso está el comprador, MUST permitir volver al paso anterior sin perder lo escrito, y MUST mover el foco al título del paso al cambiar de paso.

#### Scenario: Volver desde el Resumen

- **WHEN** en el Resumen se pulsa «Volver»
- **THEN** se muestra el paso Datos con los valores escritos

#### Scenario: Anuncio del paso

- **WHEN** se pasa de Datos a Resumen
- **THEN** el foco está en el título «Resumen» y un lector de pantalla lo anuncia

### Requirement: Tamaño total del widget

Con el checkout incluido, `opencarrito.js` MUST cumplir el presupuesto de 25 000 bytes comprimido con gzip.

#### Scenario: Dentro del presupuesto

- **WHEN** se compila el widget con el checkout
- **THEN** la comprobación de tamaño termina con código 0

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

### Requirement: Continuar mientras el checkout carga

Al continuar desde el Carrito el widget MUST pasar a Datos sin espera visible si el checkout ya está cargado. Si todavía se descarga, el botón MUST quedar deshabilitado con el texto «Cargando…» y el widget MUST pasar a Datos cuando termine. Si la descarga falla MUST mostrar «No pudimos cargar el pago. Revisa tu conexión.» y el botón «Reintentar», y el paso Carrito MUST seguir funcionando.

#### Scenario: Ya estaba cargado

- **WHEN** el checkout terminó de cargar y el comprador pulsa «Continuar»
- **THEN** el panel muestra el paso Datos

#### Scenario: Todavía carga

- **WHEN** el comprador pulsa «Continuar» antes de que el checkout termine de cargar
- **THEN** el botón queda deshabilitado con el texto «Cargando…»
- **THEN** al terminar la carga el panel muestra el paso Datos sin otro clic

#### Scenario: No se pudo cargar

- **WHEN** la descarga del checkout falla y el comprador pulsa «Continuar»
- **THEN** el panel muestra «No pudimos cargar el pago. Revisa tu conexión.» y el botón «Reintentar»
- **THEN** el comprador puede seguir cambiando cantidades en el Carrito

#### Scenario: Reintentar

- **WHEN** el comprador pulsa «Reintentar» y la descarga ahora funciona
- **THEN** el panel muestra el paso Datos

### Requirement: Vuelta de la pasarela con el checkout por cargar

Al volver de la pasarela el widget MUST abrir el panel con el texto «Cargando…» hasta que el checkout cargue y MUST mostrar entonces el Resultado. Si la descarga falla MUST mostrar «No pudimos cargar el pago. Revisa tu conexión.» y «Reintentar».

#### Scenario: Vuelta con pago aprobado

- **WHEN** el comprador vuelve de la pasarela con un pago aprobado
- **THEN** el panel se abre, muestra «Cargando…» y luego «¡Gracias por tu compra!»

#### Scenario: Vuelta sin red

- **WHEN** el comprador vuelve de la pasarela y la descarga del checkout falla
- **THEN** el panel muestra «No pudimos cargar el pago. Revisa tu conexión.» y «Reintentar»
