# acciones-pedido Specification

## Purpose

Define las acciones que el comerciante puede hacer sobre un pedido desde el
panel —cancelarlo y marcar su entrega— y los avisos que recibe el comprador.

## Requirements

### Requirement: Permiso para gestionar pedidos

El sistema MUST exigir el permiso `order.manage` para cancelar un pedido, marcar su entrega o editar su seguimiento. Los roles `owner` y `admin` lo tienen; el rol `member` no.

#### Scenario: Usuario que solo puede ver

- **WHEN** un usuario con `order.view` y sin `order.manage` envía `POST /orders/{id}/cancel`
- **THEN** la respuesta es 403 y el pedido no cambia

#### Scenario: Sin botones para quien no puede

- **WHEN** ese usuario abre el detalle de un pedido pagado
- **THEN** la página no muestra los botones de cancelar ni de marcar la entrega

### Requirement: Cancelar un pedido

El sistema MUST permitir cancelar un pedido cuyo estado es `pending_payment` o `paid` y cuya entrega aún no se ha marcado. Al cancelar, el pedido MUST quedar en estado `cancelled`, con la fecha de cancelación y el motivo escrito, si lo hubo. El motivo es opcional y MUST tener como máximo 500 caracteres.

#### Scenario: Pedido sin pagar

- **WHEN** se cancela un pedido `pending_payment` con el motivo «Sin stock»
- **THEN** el pedido queda `cancelled`, con fecha de cancelación y ese motivo

#### Scenario: Pedido pagado sin entregar

- **WHEN** se cancela un pedido `paid` cuya entrega no se ha marcado
- **THEN** el pedido queda `cancelled`

#### Scenario: Pedido ya entregado

- **WHEN** se intenta cancelar un pedido `paid` cuya entrega ya se marcó
- **THEN** el pedido no cambia y el panel avisa que esa acción ya no se puede hacer

#### Scenario: Pedido vencido o ya cancelado

- **WHEN** se intenta cancelar un pedido `expired` o `cancelled`
- **THEN** el pedido no cambia y no se registra una segunda cancelación

#### Scenario: Motivo demasiado largo

- **WHEN** se envía un motivo de 501 caracteres
- **THEN** el pedido no cambia y el formulario muestra el error en el campo del motivo

### Requirement: La cancelación no mueve dinero

Cancelar un pedido pagado MUST NOT iniciar ningún reembolso ni cambiar el estado de sus pagos. Antes de confirmar, el panel MUST advertir que cancelar no devuelve el dinero.

#### Scenario: Pagos intactos

- **WHEN** se cancela un pedido `paid`
- **THEN** su pago sigue en estado `paid` y no se hace ninguna llamada a la pasarela

#### Scenario: Advertencia visible

- **WHEN** se abre el diálogo de cancelación de un pedido pagado
- **THEN** el diálogo dice que cancelar no devuelve el dinero y que el reembolso se hace desde la pasarela de pago

### Requirement: Cancelar exige haber visto el estado actual

La petición de cancelación MUST indicar el estado del pedido que el comerciante estaba viendo. Si el estado real es otro, el sistema MUST NOT cancelar y MUST pedirle que revise el pedido de nuevo.

#### Scenario: El pago llegó mientras el diálogo estaba abierto

- **WHEN** el comerciante envía la cancelación con `expected_status=pending_payment` y el pedido ya está `paid`
- **THEN** el pedido sigue `paid` y el panel avisa que el pedido cambió mientras lo veía

### Requirement: Pago que llega a un pedido cancelado

Cuando una pasarela confirma un pago de un pedido ya cancelado, el pedido MUST seguir `cancelled` y MUST quedar marcado para revisión con el motivo `order_not_payable`.

#### Scenario: Cancelación y pago casi a la vez

- **WHEN** se cancela un pedido `pending_payment` con un pago en curso y luego la pasarela confirma ese pago
- **THEN** el pedido sigue `cancelled`, queda marcado para revisión con `order_not_payable` y no se envía el correo de pedido pagado

#### Scenario: Pedido cancelado no admite pagos nuevos

- **WHEN** el comprador intenta iniciar un pago de un pedido cancelado
- **THEN** la API responde que el pedido no se puede pagar y no se crea ningún pago

### Requirement: Marcar la entrega

El sistema MUST permitir marcar como entregado un pedido `paid` cuya entrega aún no se ha marcado, y MUST guardar la fecha. Un pedido en cualquier otro estado MUST NOT poder marcarse. El panel MUST llamar a esta acción «Marcar como despachado» en pedidos con despacho y «Marcar como entregado» en pedidos con retiro en tienda.

#### Scenario: Pedido pagado con despacho

- **WHEN** se marca como despachado un pedido `paid` con despacho
- **THEN** su entrega queda `fulfilled` con fecha, su estado sigue `paid` y el detalle dice «Despachado»

#### Scenario: Pedido pagado con retiro

- **WHEN** se marca como entregado un pedido `paid` con retiro en tienda
- **THEN** su entrega queda `fulfilled` y el detalle dice «Entregado»

#### Scenario: Pedido sin pagar

- **WHEN** se intenta marcar la entrega de un pedido `pending_payment`, `expired` o `cancelled`
- **THEN** el pedido no cambia

#### Scenario: Dos veces

- **WHEN** se marca la entrega de un pedido que ya la tiene marcada
- **THEN** la fecha de entrega no cambia y no se envía un segundo correo

### Requirement: Datos de seguimiento

Al marcar como despachado un pedido con despacho, el sistema MUST aceptar transportista, número de seguimiento y enlace de seguimiento, los tres opcionales. Transportista y número MUST tener como máximo 80 caracteres. El enlace, si se indica, MUST ser una URL absoluta `http` o `https` de hasta 500 caracteres. En un pedido con retiro en tienda el sistema MUST ignorar estos datos.

#### Scenario: Con seguimiento

- **WHEN** se marca como despachado con transportista «Starken», número «123456» y enlace `https://www.starken.cl/seguimiento?codigo=123456`
- **THEN** el detalle del pedido muestra los tres datos y el enlace se abre en otra pestaña

#### Scenario: Sin seguimiento

- **WHEN** se marca como despachado sin indicar ningún dato
- **THEN** la entrega queda marcada y el detalle no muestra seguimiento

#### Scenario: Enlace que no es web

- **WHEN** se indica el enlace `javascript:alert(1)` o `starken.cl/123`
- **THEN** la entrega no se marca y el formulario muestra el error en el campo del enlace

### Requirement: Corregir el seguimiento

El sistema MUST permitir reemplazar los datos de seguimiento de un pedido con despacho ya marcado como despachado, con las mismas reglas de validación, y MUST NOT enviar un correo por ello.

#### Scenario: Número mal escrito

- **WHEN** se edita el seguimiento de un pedido despachado y se cambia el número
- **THEN** el detalle muestra el número nuevo y no se encola ningún correo

#### Scenario: Pedido no despachado

- **WHEN** se envía la edición de seguimiento de un pedido cuya entrega no se ha marcado
- **THEN** el pedido no cambia

### Requirement: Correo de pedido despachado

Al marcar como despachado un pedido con despacho, con la casilla de aviso marcada, el sistema MUST encolar, en la misma transacción, un correo al comprador con el número del pedido, sus líneas y los datos de seguimiento que existan. El sistema MUST NOT encolarlo si la casilla no está marcada ni si el pedido es con retiro en tienda.

#### Scenario: Aviso con seguimiento

- **WHEN** se marca como despachado el pedido 12 de «Tienda Demo» con número de seguimiento «123456» y la casilla marcada
- **THEN** se encola un correo al comprador con asunto «Tu pedido 12 de Tienda Demo va en camino» que contiene «123456»

#### Scenario: Sin aviso

- **WHEN** se marca como despachado con la casilla desmarcada
- **THEN** no se encola ningún correo

#### Scenario: Retiro en tienda

- **WHEN** se marca como entregado un pedido con retiro en tienda
- **THEN** no se encola ningún correo

#### Scenario: Si el correo no se puede encolar

- **WHEN** encolar el correo falla
- **THEN** la entrega no queda marcada

### Requirement: Correo de pedido cancelado

Al cancelar un pedido con la casilla de aviso marcada, el sistema MUST encolar, en la misma transacción, un correo al comprador con el número del pedido y el motivo, si se escribió. Si el pedido estaba pagado, el correo MUST decir que la tienda se pondrá en contacto por la devolución.

#### Scenario: Pedido sin pagar, con motivo

- **WHEN** se cancela el pedido 12 de «Tienda Demo», sin pagar, con el motivo «Sin stock» y la casilla marcada
- **THEN** se encola un correo al comprador con asunto «Cancelamos tu pedido 12 de Tienda Demo» que contiene «Sin stock» y no menciona ninguna devolución

#### Scenario: Pedido pagado

- **WHEN** se cancela un pedido pagado con la casilla marcada
- **THEN** el correo dice que la tienda se pondrá en contacto por la devolución

#### Scenario: Sin aviso

- **WHEN** se cancela con la casilla desmarcada
- **THEN** no se encola ningún correo

### Requirement: Reglas comunes de los correos nuevos

Los correos de pedido despachado y de pedido cancelado MUST cumplir las reglas de los correos de pedido existentes: escapar los datos que vienen del comprador o del comerciante, no cargar recursos externos, no incluir el token del pedido y llevar el prefijo `[PRUEBA]` en el asunto cuando el pedido es de prueba.

#### Scenario: Motivo con HTML

- **WHEN** el motivo de cancelación es `<script>alert(1)</script>`
- **THEN** el correo lo muestra como texto y no contiene una etiqueta `script`

#### Scenario: Pedido de prueba

- **WHEN** se marca como despachado un pedido de prueba
- **THEN** el asunto del correo empieza con `[PRUEBA]`

### Requirement: Registro de auditoría

Cada cancelación, cada marca de entrega y cada edición de seguimiento MUST quedar en el registro de auditoría de la organización, en la misma transacción, con el usuario que la hizo y el pedido afectado. El registro MUST NOT contener datos del comprador ni el motivo de cancelación.

#### Scenario: Cancelación registrada

- **WHEN** una administradora cancela un pedido pagado
- **THEN** el registro de auditoría tiene un evento `order.cancelled` de esa usuaria sobre ese pedido, con `was_paid` verdadero, y sin el correo del comprador

### Requirement: Aislamiento entre organizaciones

Las acciones sobre pedidos MUST afectar solo a pedidos de la organización activa.

#### Scenario: Pedido de otra organización

- **WHEN** un usuario de la organización A envía `POST /orders/{id}/cancel` con el id de un pedido de la organización B
- **THEN** la respuesta es 404 y el pedido de B no cambia

### Requirement: El contrato público no cambia

La API pública y el widget MUST seguir sin exponer la entrega ni el seguimiento. Un pedido cancelado MUST verse en la API pública con el estado `cancelled`, que el contrato ya define.

#### Scenario: Pedido despachado visto por el comprador

- **WHEN** el widget consulta un pedido pagado y despachado
- **THEN** la respuesta tiene los mismos campos que antes de este cambio y el estado `paid`
