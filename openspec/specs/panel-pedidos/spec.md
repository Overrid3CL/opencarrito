# panel-pedidos Specification

## Purpose

Define lo que el comerciante puede ver de sus pedidos y pagos en el panel.

## Requirements

### Requirement: Permiso para ver pedidos

El sistema MUST exigir el permiso `order.view` para ver el listado y el detalle de pedidos. Los roles `owner`, `admin` y `member` lo tienen.

#### Scenario: Usuario sin el permiso

- **WHEN** un usuario cuyo rol no tiene `order.view` pide `/orders`
- **THEN** la respuesta es 403

### Requirement: Listado de pedidos

`/orders` MUST mostrar los pedidos de la organización activa, del más reciente al más antiguo, 25 por página, con número, fecha, nombre y correo del comprador, total, estado, el estado de la entrega cuando el pedido está pagado y una marca visible cuando el pedido requiere revisión.

#### Scenario: Orden y paginación

- **WHEN** la organización tiene 30 pedidos reales y se abre `/orders`
- **THEN** se muestran los 25 más recientes y hay una segunda página con 5

#### Scenario: Sin pedidos

- **WHEN** la organización no tiene pedidos en el modo seleccionado
- **THEN** la página muestra un estado vacío que explica cómo instalar el widget y enlaza a Configuración → Tienda

#### Scenario: Columna de entrega

- **WHEN** el listado tiene un pedido pagado sin entregar, uno pagado y despachado, uno pagado y entregado por retiro, y uno pendiente de pago
- **THEN** la columna «Entrega» dice «Pendiente», «Despachado» y «Entregado» en los tres primeros y está vacía en el cuarto

### Requirement: Separación por modo

El listado MUST mostrar por defecto solo los pedidos reales y MUST permitir cambiar a los pedidos de prueba con el parámetro `mode=test`. Nunca MUST mezclar ambos en una misma lista.

#### Scenario: Modo por defecto

- **WHEN** hay 2 pedidos reales y 3 de prueba y se abre `/orders`
- **THEN** se muestran solo los 2 reales

#### Scenario: Modo de prueba

- **WHEN** se abre `/orders?mode=test`
- **THEN** se muestran solo los 3 de prueba y la página indica de forma visible que son de prueba

### Requirement: Filtros y búsqueda

El listado MUST permitir filtrar por estado (`status`), por entrega (`fulfillment`), por pedidos que requieren revisión (`review=1`) y buscar (`q`) por número exacto de pedido o por fragmento del nombre o del correo del comprador, sin distinguir mayúsculas. El filtro por entrega MUST considerar solo pedidos pagados.

#### Scenario: Filtro por estado

- **WHEN** se abre `/orders?status=paid`
- **THEN** solo aparecen pedidos `paid`

#### Scenario: Búsqueda por número

- **WHEN** se busca `12`
- **THEN** aparece el pedido número 12 y no el 112 ni el 120

#### Scenario: Búsqueda por correo

- **WHEN** se busca `ANA@`
- **THEN** aparecen los pedidos cuyo correo contiene `ana@`

#### Scenario: Pedidos por revisar

- **WHEN** se abre `/orders?review=1`
- **THEN** solo aparecen pedidos marcados para revisión

#### Scenario: Estado inválido

- **WHEN** se abre `/orders?status=inventado`
- **THEN** el filtro se ignora y se muestran todos los estados

#### Scenario: Por despachar

- **WHEN** hay un pedido pagado sin entregar, uno pagado y despachado, uno pendiente de pago y uno cancelado, y se abre `/orders?fulfillment=unfulfilled`
- **THEN** solo aparece el pedido pagado sin entregar

#### Scenario: Entregados

- **WHEN** se abre `/orders?fulfillment=fulfilled` con esos mismos pedidos
- **THEN** solo aparece el pedido pagado y despachado

#### Scenario: Entrega inválida

- **WHEN** se abre `/orders?fulfillment=inventado`
- **THEN** el filtro se ignora

### Requirement: Detalle del pedido

`/orders/{id}` MUST mostrar el número, el estado, las fechas de creación, vencimiento y pago, los datos del comprador, el método y los datos de entrega, el estado de la entrega con su fecha y su seguimiento, la fecha y el motivo de cancelación cuando existen, las líneas con precio unitario, cantidad y total, y el subtotal, el envío, el total y el IVA incluido. El detalle MUST ofrecer solo las acciones que el pedido admite en su estado actual y que el usuario tiene permiso de hacer.

#### Scenario: Pedido pagado con despacho

- **WHEN** se abre el detalle de un pedido pagado con despacho
- **THEN** se ven sus líneas, sus totales, la dirección con el nombre de la región y la fecha de pago

#### Scenario: Pedido en modo de prueba

- **WHEN** se abre el detalle de un pedido de prueba
- **THEN** la página lo indica de forma visible

#### Scenario: Acciones de un pedido pagado sin entregar

- **WHEN** un usuario con `order.manage` abre el detalle de un pedido pagado con despacho y sin entregar
- **THEN** la página ofrece «Marcar como despachado» y «Cancelar pedido», y no ofrece «Editar seguimiento»

#### Scenario: Acciones de un pedido despachado

- **WHEN** ese usuario abre el detalle de un pedido con despacho ya despachado
- **THEN** la página ofrece «Editar seguimiento» y no ofrece «Cancelar pedido» ni «Marcar como despachado»

#### Scenario: Pedido cancelado

- **WHEN** se abre el detalle de un pedido cancelado con el motivo «Sin stock»
- **THEN** la página muestra la fecha de cancelación y «Sin stock», y no ofrece ninguna acción

### Requirement: Pagos del pedido

El detalle MUST listar los intentos de pago del pedido, del más reciente al más antiguo, con número de intento, pasarela, estado, monto, fechas, motivo de fallo y referencia de la pasarela, y bajo cada intento su bitácora de eventos en orden cronológico.

#### Scenario: Pedido con un intento fallido y uno pagado

- **WHEN** se abre el detalle de un pedido cuyo intento 1 falló y cuyo intento 2 se pagó
- **THEN** se ven ambos intentos, el 2 primero, cada uno con sus eventos

#### Scenario: Pedido sin intentos

- **WHEN** se abre el detalle de un pedido sin pagos
- **THEN** la sección de pagos indica que el comprador aún no inició un pago

### Requirement: Aviso de revisión

Cuando un pedido está marcado para revisión, el detalle MUST mostrar un aviso destacado con una explicación en español del motivo.

#### Scenario: Monto distinto

- **WHEN** se abre el detalle de un pedido marcado con `amount_mismatch`
- **THEN** el aviso dice que la pasarela informó un monto distinto al del pedido y que hay que revisarlo en el panel de la pasarela antes de despachar

### Requirement: Aislamiento entre organizaciones

El sistema MUST mostrar solo pedidos y pagos de la organización activa.

#### Scenario: Pedido de otra organización

- **WHEN** un usuario de la organización A abre `/orders/` seguido del id de un pedido de la organización B
- **THEN** la respuesta es 404

#### Scenario: Listado

- **WHEN** las organizaciones A y B tienen pedidos y un usuario de A abre `/orders`
- **THEN** no aparece ningún pedido de B
