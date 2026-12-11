# webhooks-salientes Specification

## Purpose

Define cómo Opencarrito avisa al sistema del comerciante, con una petición HTTP
firmada, de que un pedido se pagó.

## Requirements

### Requirement: Destino por tienda y por modo

Cada tienda MUST poder configurar un destino para el modo de prueba y otro para el modo real, cada uno con su dirección, su secreto y su estado habilitado o deshabilitado. Un pedido de prueba MUST avisarse solo al destino de prueba y un pedido real solo al destino real.

#### Scenario: Solo hay destino de prueba

- **WHEN** la tienda tiene habilitado solo el destino de prueba y se paga un pedido real
- **THEN** no se encola ningún evento

#### Scenario: Cada modo a su destino

- **WHEN** la tienda tiene los dos destinos habilitados y se paga un pedido de prueba
- **THEN** se encola un evento con `livemode` falso y se entrega a la dirección de prueba

### Requirement: Permiso para gestionar webhooks

El sistema MUST exigir el permiso `webhook.manage` para ver y cambiar la configuración de webhooks, enviar el evento de prueba y reenviar una entrega. Los roles `owner` y `admin` lo tienen; el rol `member` no.

#### Scenario: Usuario sin el permiso

- **WHEN** un usuario sin `webhook.manage` pide `/settings/webhooks`
- **THEN** la respuesta es 403

### Requirement: Validación de la dirección

Al guardar un destino, la dirección MUST ser una URL absoluta `https`, con host, sin usuario ni contraseña y de hasta 500 caracteres. Una dirección `http` MUST aceptarse solo cuando la instalación permite destinos privados.

#### Scenario: Dirección sin https en producción

- **WHEN** en producción se guarda `http://mi-tienda.cl/hook`
- **THEN** no se guarda y el formulario muestra el error en el campo de la dirección

#### Scenario: Dirección con credenciales

- **WHEN** se guarda `https://usuario:clave@mi-tienda.cl/hook`
- **THEN** no se guarda y el formulario muestra el error en el campo de la dirección

#### Scenario: Dirección válida

- **WHEN** se guarda `https://mi-tienda.cl/hooks/opencarrito`
- **THEN** el destino queda guardado

### Requirement: Secreto del destino

El secreto MUST generarse en el servidor con 32 bytes aleatorios, MUST guardarse cifrado y MUST mostrarse completo una sola vez: al crearlo y al regenerarlo. Regenerarlo MUST invalidar el anterior de inmediato.

#### Scenario: Primera vez

- **WHEN** se guarda un destino por primera vez
- **THEN** la página muestra un secreto que empieza con `whsec_` y advierte que no se volverá a mostrar

#### Scenario: Después

- **WHEN** se vuelve a abrir la página
- **THEN** el secreto no aparece en la página ni en sus datos

#### Scenario: Regenerar

- **WHEN** se regenera el secreto y luego se entrega un evento
- **THEN** la firma verifica con el secreto nuevo y no con el anterior

#### Scenario: En la base de datos

- **WHEN** se lee la fila del destino directamente de la base
- **THEN** el secreto no aparece en claro

### Requirement: Evento order.paid

Cuando un pedido queda pagado y el destino de su modo está habilitado, el sistema MUST encolar, en la misma transacción que marca el pedido como pagado, un evento `order.paid` con el pedido completo. El sistema MUST NOT encolarlo cuando un pago confirmado deja el pedido para revisión sin marcarlo pagado.

#### Scenario: Pago aprobado

- **WHEN** la pasarela confirma el pago de un pedido con el destino habilitado
- **THEN** hay exactamente un evento `order.paid` encolado para ese pedido

#### Scenario: La misma confirmación dos veces

- **WHEN** la pasarela notifica dos veces el mismo pago aprobado
- **THEN** sigue habiendo exactamente un evento encolado

#### Scenario: Destino deshabilitado

- **WHEN** se paga un pedido y el destino de su modo existe pero está deshabilitado
- **THEN** no se encola ningún evento y el pedido queda pagado

#### Scenario: Pago que queda para revisión

- **WHEN** la pasarela confirma un pago por un monto distinto al del pedido
- **THEN** no se encola ningún evento

#### Scenario: Si no se puede encolar

- **WHEN** encolar el evento falla
- **THEN** el pedido no queda pagado en esa transacción

### Requirement: Cuerpo del evento

El cuerpo MUST ser JSON con `id`, `type`, `created_at`, `livemode` y `data`. En `order.paid`, `data.order` MUST contener el identificador, el número, el estado, la moneda, el subtotal, el envío, el total, el IVA incluido, las fechas de creación y de pago, los datos del comprador, el método y la dirección de entrega, las líneas y el pago. Los montos MUST ser enteros. El cuerpo MUST NOT contener el token del pedido.

#### Scenario: Pedido con despacho

- **WHEN** se paga un pedido de 2 poleras a 9.995 con despacho de 3.990
- **THEN** el cuerpo tiene `data.order.total` 23980, una línea con `quantity` 2 y `total` 19990, y `shipping_address` con la comuna y la región

#### Scenario: Retiro en tienda

- **WHEN** se paga un pedido con retiro en tienda
- **THEN** `data.order.shipping_address` es `null`

#### Scenario: Sin el token

- **WHEN** se inspecciona el cuerpo de cualquier evento
- **THEN** no contiene el token del pedido

### Requirement: Un pedido grande no impide confirmar el pago

El tamaño del cuerpo del evento MUST NOT impedir que un pedido quede pagado. Cuando el cuerpo supera 200 KiB, el sistema MUST encolarlo con `url` e `image_url` vacíos en todas las líneas.

#### Scenario: Pedido de 100 líneas con direcciones largas

- **WHEN** se paga un pedido de 100 líneas cuyos productos tienen `url` e `image_url` de 2.000 caracteres
- **THEN** el pedido queda pagado y se encola un evento con las 100 líneas, con `url` e `image_url` vacíos

#### Scenario: Pedido normal

- **WHEN** se paga un pedido de 3 líneas
- **THEN** el evento lleva `url` e `image_url` de cada línea

### Requirement: Firma

Cada petición MUST llevar las cabeceras `webhook-id`, `webhook-timestamp` y `webhook-signature`. La firma MUST ser `v1,` seguido del HMAC-SHA256, en base64, del texto `<webhook-id>.<webhook-timestamp>.<cuerpo>` con el secreto del destino. `webhook-id` MUST ser igual al `id` del cuerpo.

#### Scenario: Vector conocido

- **WHEN** se firma el cuerpo, el identificador, la marca de tiempo y el secreto del vector de `design.md`
- **THEN** la firma es `v1,pJ/ifOJk2EA9JxD3IRYEnS02B/9k4Ahi5U6xkXEDfjk=`

#### Scenario: Cuerpo alterado

- **WHEN** quien recibe cambia un carácter del cuerpo y recalcula
- **THEN** la firma no coincide

#### Scenario: Reintento

- **WHEN** un evento se entrega en el segundo intento
- **THEN** `webhook-id` y el cuerpo son los del primer intento y `webhook-timestamp` es el del segundo

### Requirement: El secreto no sale del cifrado

El secreto y la firma MUST NOT guardarse en el outbox, en los registros de la aplicación, en el registro de auditoría ni en el texto de un error.

#### Scenario: Mensaje encolado

- **WHEN** se lee la fila del outbox de un evento
- **THEN** no contiene el secreto ni la firma

#### Scenario: Registros

- **WHEN** falla una entrega y se revisan los registros de la aplicación
- **THEN** no contienen el secreto, la firma, ni la ruta o la consulta de la dirección

### Requirement: Resultado de una entrega

Una respuesta 2xx recibida en menos de 10 segundos MUST contar como entregada. Cualquier otra respuesta y cualquier error de red MUST reintentarse según la política del outbox. El sistema MUST NOT seguir redirecciones.

#### Scenario: Entregado

- **WHEN** el servidor del comerciante responde 204
- **THEN** la entrega queda como entregada y no se reintenta

#### Scenario: Error del servidor

- **WHEN** el servidor del comerciante responde 500 y en el siguiente intento responde 200
- **THEN** la entrega queda como entregada tras dos intentos

#### Scenario: Redirección

- **WHEN** el servidor del comerciante responde 302 hacia otra dirección
- **THEN** no se hace ninguna petición a esa otra dirección y la entrega se reintenta

#### Scenario: No responde

- **WHEN** el servidor del comerciante no responde en 10 segundos
- **THEN** la petición se corta y la entrega se reintenta

#### Scenario: Se agotan los intentos

- **WHEN** el servidor del comerciante responde 500 en todos los intentos
- **THEN** la entrega queda como fallida y el último error dice «HTTP 500»

### Requirement: Dirección y secreto vigentes

Cada intento MUST usar la dirección y el secreto que el destino tiene en ese momento. Si el destino ya no existe o está deshabilitado, el intento MUST fallar de forma definitiva sin hacer ninguna petición.

#### Scenario: Dirección corregida entre intentos

- **WHEN** el primer intento falla, el comerciante cambia la dirección y llega el segundo intento
- **THEN** el segundo intento va a la dirección nueva

#### Scenario: Deshabilitado con entregas pendientes

- **WHEN** el comerciante deshabilita el destino con una entrega pendiente
- **THEN** esa entrega queda como fallida sin que se haga ninguna petición

### Requirement: Protección del destino

Cuando la instalación no permite destinos privados, el sistema MUST negarse a conectar con una dirección IP local, privada, de enlace local o reservada, comprobándolo sobre la IP resuelta en el momento de conectar, y MUST tratarlo como fallo definitivo. La instalación permite destinos privados solo fuera de producción o con `WEBHOOK_ALLOW_PRIVATE_HOSTS=true`.

#### Scenario: Servicio de metadatos

- **WHEN** en producción el nombre del destino resuelve a `169.254.169.254`
- **THEN** no se envía ninguna petición y la entrega queda como fallida con «destino no permitido»

#### Scenario: Nombre que resuelve a la máquina local

- **WHEN** en producción el nombre del destino resuelve a `127.0.0.1`
- **THEN** no se envía ninguna petición

#### Scenario: IPv4 dentro de IPv6

- **WHEN** en producción el destino resuelve a `::ffff:10.0.0.1`
- **THEN** no se envía ninguna petición

#### Scenario: Instalación que lo permite

- **WHEN** la instalación tiene `WEBHOOK_ALLOW_PRIVATE_HOSTS=true` y el destino es `http://n8n:5678/webhook/pedidos`
- **THEN** la dirección se puede guardar y la entrega se hace

### Requirement: Evento de prueba

El panel MUST permitir enviar al destino guardado un evento de tipo `webhook.test`, firmado igual que los demás, y MUST mostrar el resultado: el estado HTTP que respondió el servidor o el motivo por el que no se pudo conectar. El evento de prueba MUST NOT pasar por el outbox.

#### Scenario: El servidor responde bien

- **WHEN** se envía el evento de prueba y el servidor responde 200
- **THEN** la página dice que el servidor respondió 200 y el servidor recibió una petición con las tres cabeceras y una firma válida

#### Scenario: El servidor falla

- **WHEN** se envía el evento de prueba y el servidor responde 500
- **THEN** la página dice que el servidor respondió 500

#### Scenario: Sin destino

- **WHEN** se intenta enviar el evento de prueba sin haber guardado un destino
- **THEN** no se hace ninguna petición y la página pide guardar primero la dirección

### Requirement: Entregas recientes

La página de webhooks MUST listar las últimas 25 entregas de la organización, de la más reciente a la más antigua, con fecha, tipo de evento, número de pedido, modo, estado, intentos y último error.

#### Scenario: Una entregada y una fallida

- **WHEN** la organización tiene una entrega hecha y otra que agotó sus intentos con «HTTP 500»
- **THEN** la lista muestra ambas, la fallida con «Falló» y «HTTP 500»

#### Scenario: Sin entregas

- **WHEN** la organización no tiene entregas
- **THEN** la sección lo dice y explica cuándo aparecerá la primera

### Requirement: Reenviar una entrega

El panel MUST permitir reenviar una entrega fallida. Reenviar MUST volver a encolar el mismo evento, con el mismo `id`.

#### Scenario: Reenvío

- **WHEN** se reenvía una entrega fallida y el servidor ahora responde 200
- **THEN** la entrega queda como entregada y el `webhook-id` es el del evento original

#### Scenario: Entrega ya hecha

- **WHEN** se intenta reenviar una entrega ya entregada
- **THEN** no se vuelve a enviar

### Requirement: Registro de auditoría

Guardar un destino, regenerar su secreto y reenviar una entrega MUST quedar en el registro de auditoría con el usuario y el modo. El registro MUST NOT contener el secreto ni la dirección completa.

#### Scenario: Secreto regenerado

- **WHEN** una administradora regenera el secreto del modo de prueba
- **THEN** el registro tiene un evento `webhook.secret_rotated` de esa usuaria con el modo `test` y sin el secreto

### Requirement: Aislamiento entre organizaciones

La configuración y las entregas MUST verse y modificarse solo desde su organización.

#### Scenario: Entrega de otra organización

- **WHEN** un usuario de la organización A pide reenviar una entrega de la organización B
- **THEN** la respuesta es 404 y la entrega no cambia

#### Scenario: Lista de entregas

- **WHEN** las organizaciones A y B tienen entregas y un usuario de A abre la página
- **THEN** solo ve las de A

#### Scenario: Correos no aparecen

- **WHEN** la organización tiene correos en el outbox
- **THEN** no aparecen en la lista de entregas ni se pueden reenviar desde ella
