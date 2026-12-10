# ADR-0012: Webhooks salientes

- **Estado:** Aceptada
- **Fecha:** 2026-12-10

## Contexto

Un comerciante necesita enterarse de un pedido pagado sin mirar el panel: para
emitir la boleta en su sistema, descontar stock o avisar a bodega. El correo al
comerciante no sirve para eso; hace falta un aviso que una máquina pueda leer.

Enviar peticiones HTTP a una dirección que escribe un usuario tiene tres
problemas conocidos: quien recibe debe poder comprobar que el aviso es
auténtico, el aviso no puede perderse si el servidor del comerciante está caído
un momento, y la dirección no puede usarse para alcanzar servicios internos de
quien hospeda Opencarrito.

## Decisión

1. **Entrega por el outbox** (ADR-0008). Cada evento es un mensaje del canal
   `webhook`, encolado en la misma transacción que el hecho que anuncia. La
   entrega es **al menos una vez**: quien recibe debe tolerar duplicados y los
   reconoce por el identificador del evento.
2. **Un destino por tienda y por modo** (prueba y real), no una lista. Cada
   destino recibe todos los tipos de evento.
3. **Firma según la especificación abierta
   [Standard Webhooks](https://www.standardwebhooks.com/)**
   ([repositorio](https://github.com/standard-webhooks/standard-webhooks)).
   Cada petición lleva tres cabeceras:
   - `webhook-id`: el identificador del evento, igual en todos los reintentos;
   - `webhook-timestamp`: segundos Unix del momento del envío;
   - `webhook-signature`: `v1,` seguido de la firma en base64.

   La firma es HMAC-SHA256 del texto `<id>.<timestamp>.<cuerpo>` con el secreto
   del destino. El secreto son 32 bytes aleatorios y se muestra como `whsec_`
   más su base64. Se guarda cifrado con `secretbox` y se muestra una sola vez.
   La firma se calcula al enviar: el secreto nunca se escribe en el outbox.
4. **Sobre común para todos los eventos:**

   ```json
   {
     "id": "evt_…",
     "type": "order.paid",
     "created_at": "2026-12-10T15:00:00Z",
     "livemode": false,
     "data": { }
   }
   ```

   `data` es una foto del momento del evento, armada al encolar. Agregar campos
   no rompe el contrato; quitar o renombrar uno sí.
5. **Protección del destino.** En producción la dirección debe ser `https` y,
   al conectar, la IP resuelta no puede ser local ni privada. La comprobación
   se hace en el momento de abrir la conexión, no al guardar, para que un
   cambio de DNS no la burle. No se siguen redirecciones y no se usa el proxy
   de salida del entorno. Quien hospeda Opencarrito puede permitir destinos
   privados con `WEBHOOK_ALLOW_PRIVATE_HOSTS=true` (por ejemplo, un servicio en
   su misma red).
6. **Resultado de una entrega.** Una respuesta 2xx en menos de 10 segundos es
   éxito. Cualquier otra respuesta, un 3xx incluido, y cualquier error de red
   se reintentan. Un destino bloqueado por el punto 5, o un destino que ya no
   existe o está deshabilitado, es un fallo definitivo. El cuerpo de la
   respuesta no se guarda.
7. **Reintentos: los del outbox**, iguales para todos los canales
   (`OUTBOX_MAX_ATTEMPTS`, `OUTBOX_BASE_BACKOFF`; por defecto 5 intentos en
   unos 8 minutos). Después el comerciante puede reenviar a mano desde el panel.

## Consecuencias

- El evento existe si y solo si el hecho ocurrió: van en la misma transacción.
- El comerciante puede verificar la firma con las librerías públicas de
  Standard Webhooks, sin código nuestro.
- El cuerpo del evento, con datos del comprador, queda en el outbox en claro
  hasta que se purga, igual que los correos.
- Un servidor del comerciante caído más de unos 8 minutos pierde la entrega
  automática. Es una limitación conocida; ver alternativas.
- Regenerar el secreto invalida el anterior al instante: no hay un período con
  dos secretos válidos.

## Alternativas descartadas

- **Esquema de firma propio** (una cabecera con marca de tiempo y firma en
  hexadecimal): funciona igual, pero obliga a publicar y mantener ejemplos de
  verificación para cada lenguaje.
- **Tabla y trabajador propios para webhooks:** duplicaría el outbox.
- **Política de reintentos por canal** (por ejemplo, 24 horas para webhooks):
  es lo correcto a mediano plazo, pero exige cambiar el trabajador del outbox y
  su recuperación de mensajes atascados. Se hará cuando haya evidencia de
  entregas perdidas; el reenvío manual cubre el caso mientras tanto.
- **Varios destinos por tienda y filtro por tipo de evento:** no hay más que un
  tipo de evento todavía.
- **Validar la IP solo al guardar la dirección:** no protege contra un nombre
  que después resuelve a otra IP.
