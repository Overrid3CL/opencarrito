# pagos Specification

## Purpose

Define cómo se inicia el pago de un pedido, cómo el servidor averigua su resultado y qué reglas garantizan que un pedido se marque como pagado una sola vez y solo cuando la pasarela lo confirma.

En los escenarios, «la pasarela dice X» significa el resultado de consultar el estado del cobro a la pasarela (`Gateway.Fetch`), nunca el contenido de una notificación.

## Requirements

### Requirement: Iniciar un pago

`POST /api/public/v1/orders/{token}/payments` MUST crear un intento de pago por el total del pedido, crear el cobro en la pasarela elegida y devolver `payment_id` y `redirect_url`. El intento MUST quedar en estado `pending` y vencer 30 minutos después.

#### Scenario: Pago creado

- **WHEN** se inicia el pago de un pedido `pending_payment` de total 29970 con la pasarela `fake` y `return_url` `http://localhost:4321/gracias`
- **THEN** la respuesta es 201 con un `payment_id` y un `redirect_url`
- **THEN** existe un pago `pending` de monto 29970, intento 1, con vencimiento 30 minutos después de su creación

### Requirement: Condiciones para iniciar un pago

El sistema MUST rechazar el inicio de un pago cuando el cuerpo es inválido (422 `validation_failed`), la pasarela no existe o no está habilitada para la tienda en ese modo (422 `gateway_unavailable`), el host de `return_url` no está permitido para la tienda (422 `return_url_not_allowed`), o el pedido no está `pending_payment` o ya venció (409 `order_not_payable`).

#### Scenario: Pasarela no habilitada

- **WHEN** se pide pagar con la pasarela `noexiste`
- **THEN** la respuesta es 422 con `error.code` `gateway_unavailable`

#### Scenario: URL de retorno de otro sitio

- **WHEN** `return_url` es `https://sitio-ajeno.cl/gracias` y ese host no es un dominio permitido de la tienda
- **THEN** la respuesta es 422 con `error.code` `return_url_not_allowed` y no se crea ningún pago

#### Scenario: URL de retorno inválida

- **WHEN** `return_url` es `javascript:alert(1)` o `/gracias`
- **THEN** la respuesta es 422 `validation_failed` con la clave `return_url`

#### Scenario: Pedido ya pagado o vencido

- **WHEN** se pide pagar un pedido `paid`, o uno `pending_payment` cuyo vencimiento ya pasó
- **THEN** la respuesta es 409 con `error.code` `order_not_payable`

### Requirement: Un solo pago abierto por pedido

El sistema MUST mantener como máximo un pago en estado `created` o `pending` por pedido. Repetir la petición con la misma pasarela mientras ese pago sigue abierto MUST devolver 200 con el mismo `payment_id` y `redirect_url`. Pedir otra pasarela MUST responder 409 `payment_in_progress`.

#### Scenario: Repetición con la misma pasarela

- **WHEN** se inicia dos veces el pago del mismo pedido con `fake`
- **THEN** la segunda respuesta es 200 con el mismo `payment_id` y `redirect_url` que la primera, y existe un solo pago

#### Scenario: Peticiones simultáneas

- **WHEN** diez peticiones de inicio de pago del mismo pedido con `fake` llegan al mismo tiempo
- **THEN** existe exactamente un pago para ese pedido y la pasarela recibió una sola creación de cobro
- **THEN** una respuesta es 201 y las demás son 200 con el mismo `payment_id` o 409 `payment_in_progress`

#### Scenario: Otra pasarela con un pago abierto

- **WHEN** hay un pago `pending` con `fake` y se pide pagar el mismo pedido con otra pasarela habilitada
- **THEN** la respuesta es 409 con `error.code` `payment_in_progress`

#### Scenario: Nuevo intento después de un rechazo

- **WHEN** el primer pago terminó en `failed` y se inicia otro pago del mismo pedido
- **THEN** la respuesta es 201 con un `payment_id` distinto y el nuevo pago tiene intento 2

### Requirement: Fallo de la pasarela al crear el cobro

Si la pasarela rechaza o no responde la creación del cobro, el sistema MUST dejar el pago en `failed`, responder 502 `gateway_error` y permitir un nuevo intento.

#### Scenario: La pasarela no responde

- **WHEN** la pasarela devuelve un error al crear el cobro
- **THEN** la respuesta es 502 con `error.code` `gateway_error`, el pago queda `failed` y el pedido sigue `pending_payment`

### Requirement: Reconciliación como única vía de cambio

Un pago MUST salir de `created` solo al crear el cobro (hacia `pending` o `failed`). Todo otro cambio de estado MUST ocurrir únicamente dentro de `Reconcile`, después de consultar a la pasarela, y solo así: de `pending` a `paid`, `failed`, `cancelled` o `expired`; de `failed`, `cancelled` o `expired` a `paid`; desde `paid` a ningún otro.

#### Scenario: Pago aprobado

- **WHEN** la pasarela dice `paid` con monto 29970 y se reconcilia un pago `pending` de 29970
- **THEN** el pago queda `paid`, el pedido queda `paid` con `paid_at`, y hay un evento de `pending` a `paid`

#### Scenario: Pago rechazado

- **WHEN** la pasarela dice `failed` y se reconcilia un pago `pending`
- **THEN** el pago queda `failed` y el pedido sigue `pending_payment`

#### Scenario: La pasarela aún no sabe

- **WHEN** la pasarela dice `pending` y el pago no ha vencido
- **THEN** nada cambia salvo la fecha de última revisión

#### Scenario: Transición no permitida

- **WHEN** la pasarela dice `failed` y se reconcilia un pago que ya está `paid`
- **THEN** el pago sigue `paid` y el pedido sigue `paid`

### Requirement: Un cobro confirmado siempre se registra

Si la pasarela dice `paid`, el sistema MUST dejar el pago en `paid` aunque estuviera `failed`, `cancelled` o `expired`, y MUST marcar el pedido como pagado aunque estuviera `expired`.

#### Scenario: Pago que llega después de vencer

- **WHEN** un pago quedó `expired`, su pedido quedó `expired`, y luego la pasarela dice `paid` con el monto correcto
- **THEN** el pago queda `paid` y el pedido queda `paid`

### Requirement: Cobros que no calzan requieren revisión

Si la pasarela dice `paid` pero el monto o la moneda informados difieren de los del pago, o el pedido ya estaba pagado por otro intento, o el pedido está `cancelled`, el sistema MUST dejar el pago en `paid`, MUST NOT cambiar el estado del pedido, MUST marcar el pedido para revisión con un motivo, y MUST NOT ejecutar las acciones posteriores al pago.

#### Scenario: Monto distinto

- **WHEN** la pasarela dice `paid` con monto 1000 para un pago de 29970
- **THEN** el pago queda `paid`, el pedido sigue `pending_payment` y queda marcado para revisión con motivo `amount_mismatch`

#### Scenario: Segundo cobro del mismo pedido

- **WHEN** el pedido ya está `paid` por el intento 2 y la pasarela dice `paid` para el intento 1
- **THEN** el intento 1 queda `paid` y el pedido queda marcado para revisión con motivo `duplicate_payment`, sin cambiar su `paid_at`

### Requirement: Reconciliación idempotente y segura ante concurrencia

Ejecutar `Reconcile` varias veces o en paralelo para el mismo pago MUST producir una sola transición y una sola ejecución de las acciones posteriores al pago.

#### Scenario: Veinte reconciliaciones simultáneas

- **WHEN** la pasarela dice `paid` y veinte reconciliaciones del mismo pago corren al mismo tiempo
- **THEN** hay exactamente un evento hacia `paid`, el pedido se marcó pagado una vez y las acciones posteriores al pago se ejecutaron una vez

### Requirement: Ninguna llamada a la pasarela dentro de una transacción

El sistema MUST consultar a la pasarela sin mantener ninguna transacción ni bloqueo de fila abiertos.

#### Scenario: La fila no está bloqueada durante la consulta

- **WHEN** una reconciliación está esperando la respuesta de la pasarela
- **THEN** otra conexión puede bloquear la fila del pago con `SELECT … FOR UPDATE NOWAIT` sin error

### Requirement: Acciones posteriores al pago en la misma transacción

El sistema MUST ejecutar las acciones registradas para «pedido pagado» dentro de la misma transacción que marca el pedido. Si una acción falla, la transacción completa MUST revertirse y el pago MUST seguir en su estado anterior.

#### Scenario: Una acción falla

- **WHEN** la pasarela dice `paid` y una acción registrada devuelve un error
- **THEN** el pago sigue `pending`, el pedido sigue `pending_payment` y una reconciliación posterior, con la acción ya sana, completa el pago

### Requirement: Notificación de la pasarela

`POST /api/hooks/{gateway}/{payment_id}` MUST ejecutar la reconciliación del pago indicado y responder 200 `{"received": true}`. El sistema MUST ignorar el contenido del cuerpo. Un pago inexistente o de otra pasarela MUST responder 404.

#### Scenario: El cuerpo miente

- **WHEN** llega una notificación con cuerpo `status=paid` para un pago `pending` y la pasarela dice `pending`
- **THEN** la respuesta es 200 `{"received": true}` y el pago sigue `pending`

#### Scenario: Notificación repetida

- **WHEN** llega tres veces la notificación de un pago que la pasarela dice `paid`
- **THEN** las tres respuestas son 200 y el pedido se marcó pagado una sola vez

#### Scenario: Pago desconocido

- **WHEN** llega una notificación a `/api/hooks/fake/` seguido de un id inexistente, o a `/api/hooks/flow/` seguido del id de un pago de `fake`
- **THEN** la respuesta es 404 `not_found`

#### Scenario: La pasarela no responde durante la notificación

- **WHEN** llega una notificación y la consulta a la pasarela falla
- **THEN** la respuesta es 200 `{"received": true}` y el pago queda para la revisión periódica

### Requirement: Retorno del navegador

La ruta de retorno MUST reconciliar el pago y redirigir con 303 a la `return_url` guardada en el pago, agregando el parámetro `opencarrito_order` con el token del pedido y conservando los parámetros que la URL ya tuviera. MUST redirigir aunque la reconciliación falle. Un token o pago inexistente, o un pago que no pertenece a ese pedido, MUST responder 404.

#### Scenario: Retorno después de pagar

- **WHEN** el navegador llega por GET o por POST a la ruta de retorno de un pago con `return_url` `http://localhost:4321/gracias?ref=1` y la pasarela dice `paid`
- **THEN** la respuesta es 303 con `Location` igual a `http://localhost:4321/gracias?ref=1&opencarrito_order=` seguido del token
- **THEN** el pedido está `paid`

#### Scenario: Pago de otro pedido

- **WHEN** se usa el token de un pedido con el `payment_id` de otro pedido
- **THEN** la respuesta es 404 `not_found`

### Requirement: Revisión periódica

Una tarea periódica MUST reconciliar los pagos `pending` que no se han revisado en los últimos 2 minutos, y MUST pasar a `expired` los pagos `pending` vencidos que la pasarela no reporta como pagados.

#### Scenario: Notificación perdida

- **WHEN** el comprador paga, cierra la pestaña antes de volver y ninguna notificación llega
- **THEN** después de correr la tarea el pago y el pedido están `paid`

#### Scenario: Pago abandonado

- **WHEN** pasan más de 30 minutos, la pasarela sigue diciendo `pending` y corre la tarea
- **THEN** el pago queda `expired`

#### Scenario: Cobro que nunca se creó

- **WHEN** un pago quedó `created` por una caída del proceso y pasó su vencimiento
- **THEN** la tarea lo deja `failed` con motivo `create_abandoned`

### Requirement: El pedido no vence con un pago abierto

El sistema MUST NOT pasar a `expired` un pedido que tiene un pago `created` o `pending`.

#### Scenario: Pedido vencido con pago en curso

- **WHEN** el vencimiento del pedido ya pasó, hay un pago `pending` y corre la tarea de vencimiento de pedidos
- **THEN** el pedido sigue `pending_payment`

#### Scenario: Pedido vencido sin pago en curso

- **WHEN** ese pago pasa a `expired` y vuelve a correr la tarea
- **THEN** el pedido queda `expired`

### Requirement: Bitácora de pagos

El sistema MUST registrar un evento por cada creación, cada transición y cada marca de revisión de un pago, con el origen (`create`, `webhook`, `return`, `job`), el estado anterior, el nuevo y lo que informó la pasarela. Los eventos MUST NOT contener credenciales.

#### Scenario: Historia de un pago aprobado

- **WHEN** un pago se crea, y luego se aprueba por el retorno del navegador
- **THEN** sus eventos son, en orden: creación (`created`), de `created` a `pending` con origen `create`, y de `pending` a `paid` con origen `return`

### Requirement: Estado del último pago en la consulta del pedido

`GET /api/public/v1/orders/{token}` MUST incluir `last_payment_status` con el estado del intento más reciente cuando el pedido tiene al menos un pago, y omitirlo cuando no tiene ninguno.

#### Scenario: Pedido con un pago rechazado

- **WHEN** se consulta un pedido cuyo único pago está `failed`
- **THEN** la respuesta trae `status` `pending_payment` y `last_payment_status` `failed`

### Requirement: Pasarelas habilitadas en la configuración pública

`GET /api/public/v1/config` MUST listar en `gateways` las pasarelas con las que la tienda puede cobrar en el modo de la clave, en el orden de registro.

#### Scenario: Modo de prueba fuera de producción

- **WHEN** se pide la configuración con una clave de prueba en un entorno que no es producción
- **THEN** `gateways` contiene `{"id":"fake","label":"Pago de prueba"}`

#### Scenario: Modo real

- **WHEN** se pide la configuración con la clave real
- **THEN** `gateways` no contiene `fake`

### Requirement: Aislamiento entre organizaciones y modos

Toda lectura de pagos hecha en nombre de una tienda MUST filtrar por organización, y un pago MUST heredar la organización y el modo de su pedido.

#### Scenario: Pagar el pedido de otra tienda

- **WHEN** se llama a iniciar pago con el token de un pedido de la tienda A y la clave publicable de la tienda B
- **THEN** la respuesta es 404 `not_found`
