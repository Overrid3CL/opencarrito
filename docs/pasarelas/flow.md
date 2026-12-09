# Flow

Consultado el: 2026-12-09. Documentación oficial: [https://developers.flow.cl/api](https://developers.flow.cl/api) (especificación OpenAPI [https://developers.flow.cl/es-openApiFlow.yaml](https://developers.flow.cl/es-openApiFlow.yaml), página titulada «Flow API (3.0.1)»).

El adaptador solo usa lo que esta página registra. Lo que la documentación no dice está en «Dudas abiertas» y no se implementa.

## Ambientes

| Ambiente | URL base | Fuente |
|---|---|---|
| Pruebas (sandbox) | `https://sandbox.flow.cl/api` | [Acceso al API](https://developers.flow.cl/api) y `servers` del OpenAPI |
| Producción | `https://www.flow.cl/api` | [Acceso al API](https://developers.flow.cl/api) y `servers` del OpenAPI |

Las credenciales se obtienen en la cuenta de Flow: producción [https://www.flow.cl/app/web/misDatos.php](https://www.flow.cl/app/web/misDatos.php), sandbox [https://sandbox.flow.cl/app/web/misDatos.php](https://sandbox.flow.cl/app/web/misDatos.php). Fuente: [Autenticación y seguridad](https://developers.flow.cl/api).

## Autenticación y firma

Todas las llamadas llevan `apiKey` (identificador del comercio) y el parámetro `s` (firma). La `secretKey` no se envía: es la clave del HMAC. Fuente: [¿Cómo firmar con su SecretKey?](https://developers.flow.cl/api) y [Primeros pasos](https://developers.flow.cl/docs/intro).

Algoritmo:

1. Se firman todos los parámetros excepto `s`.
2. Se ordenan por nombre, alfabético ascendente.
3. Se concatenan `nombre` + `valor` sin separadores.
4. HMAC-SHA256 de esa cadena, con la `secretKey` como clave.
5. La firma es el hexadecimal en minúsculas (`hash_hmac('sha256', …)` en PHP y `digest("hex")` en el ejemplo Node). Fuente: [ejemplo PHP y Node](https://developers.flow.cl/docs/tutorial-basics/create-order).

Ejemplo de la documentación: con `amount=5000`, `apiKey=XXXX-XXXX-XXXX` y `currency=CLP`, la cadena es `amount5000apiKeyXXXX-XXXX-XXXXcurrencyCLP`. Fuente: [https://developers.flow.cl/api](https://developers.flow.cl/api).

Esa página no publica el HMAC ya calculado. El ejemplo `33373581FC32576FAF33C46FC6454B1FFEBD7E1H` termina en `H` y no es un hexadecimal. El vector del repositorio se calculó así:

```bash
printf '%s' 'amount5000apiKeyXXXX-XXXX-XXXXcurrencyCLP' | openssl dgst -sha256 -hmac 'secret-ejemplo'
```

Resultado: `44b584db83ca5f97dd0bef1c8dc5b4f24834e5efed470c1c2d46a466407a27eb`.

## Crear un cobro

| | |
|---|---|
| Método | `POST` |
| Ruta | `/payment/create` |
| Contenido | `application/x-www-form-urlencoded` |
| Fuente | [Genera una orden de pago](https://developers.flow.cl/api) y [Crear una orden](https://developers.flow.cl/docs/tutorial-basics/create-order) |

Parámetros. «Obligatorio» es la lista `required` del OpenAPI.

| Nombre | Obligatorio | Formato | Fuente |
|---|---|---|---|
| `apiKey` | sí | string | OpenAPI `POST /payment/create` |
| `commerceOrder` | sí | string, orden del comercio | el mismo |
| `subject` | sí | string | el mismo |
| `amount` | sí | number | el mismo |
| `email` | sí | email del pagador | el mismo |
| `urlConfirmation` | sí | URL | el mismo |
| `urlReturn` | sí | URL | el mismo |
| `s` | sí | firma | el mismo |
| `currency` | no | string, moneda de la orden | el mismo; el tutorial lo muestra |
| `paymentMethod` | no | integer; `9` significa todos los medios | el mismo |
| `optional` | no | string JSON | el mismo |
| `timeout` | no | integer, segundos hasta que la orden no se pueda pagar. Si no se envía, no expira | el mismo |
| `checkout_timeout` | no | integer, segundos para elegir medio de pago | el mismo |
| `merchantId` | no | string, solo comercio integrador | el mismo |
| `payment_currency` | no | string | el mismo |

El adaptador envía `apiKey`, `commerceOrder` (el id del pago), `subject`, `currency` (cuando viene en la entrada), `amount` (entero, sin decimales), `email`, `urlConfirmation`, `urlReturn`, `timeout` (solo si el vencimiento está a un segundo o más) y `s`. No envía `paymentMethod`, `optional`, `checkout_timeout`, `merchantId` ni `payment_currency`: la entrada del núcleo no los trae.

Respuesta de éxito (`200`, objeto `PayResponse`):

| Campo | Significado | Fuente |
|---|---|---|
| `url` | base del checkout | OpenAPI `PayResponse` |
| `token` | token de la transacción | el mismo |
| `flowOrder` | número de orden de Flow | el mismo |

La URL de redirección es `url + "?token=" + token`. Fuente: [Genera una orden de pago](https://developers.flow.cl/api). El adaptador usa el `token` como referencia para consultar el cobro.

Respuesta de error: `400` «Error del Api» y `401` «Error de negocio», cuerpo `Error`: `code` (number) y `message` (string). Ejemplo del esquema: `code` 401, `message` «Bad Request». Fuente: OpenAPI `components/schemas/Error` y las respuestas de `POST /payment/create`. El adaptador informa el `code` numérico y no el `message`.

## Consultar un cobro

| | |
|---|---|
| Método | `GET` |
| Ruta | `/payment/getStatus` |
| Parámetros | query: `apiKey`, `token`, `s`, los tres obligatorios |
| Fuente | [Obtiene el estado de una orden de pago](https://developers.flow.cl/api) y [Estado de una orden](https://developers.flow.cl/docs/tutorial-basics/status) |

`token` es el que devolvió la creación. Con ese token se puede consultar el estado.

Respuesta `200`, objeto `PaymentStatus` (solo los campos que el adaptador lee):

| Campo | Formato | Uso | Fuente |
|---|---|---|---|
| `flowOrder` | integer | número de orden de Flow | OpenAPI `PaymentStatus` |
| `status` | integer | estado, tabla de abajo | el mismo |
| `amount` | number, ejemplo `12000` | monto de la orden | el mismo |
| `currency` | string, ejemplo `CLP` | moneda | el mismo |
| `paymentData.media` | string, ejemplo `webpay` | medio de pago, si viene | el mismo |

El objeto también trae `payer` (email), `subject`, `optional` y otros datos de `paymentData` (comisión, saldo, fecha). El adaptador no los copia. No llama a `getStatusExtended`: ese servicio agrega últimos dígitos de tarjeta y el error del intento, y este change no los necesita.

Errores: los mismos `400` y `401` con el objeto `Error`.

El esquema declara `amount` como `number` / `float` con ejemplo entero `12000`. El adaptador acepta solo montos enteros (un `12000.0` vale; una fracción no). No usa `float64` para el dinero.

## Estados

| Valor de Flow | Significado según Flow | Estado en Opencarrito | Fuente |
|---|---|---|---|
| `1` | pendiente de pago | `pending` | OpenAPI `PaymentStatus.status` |
| `2` | pagada | `paid` | el mismo |
| `3` | rechazada | `failed` | el mismo |
| `4` | anulada | `cancelled` | el mismo |

Cualquier otro valor es un error del adaptador. No se traduce a `paid`.

## Notificación y retorno

Notificación (`urlConfirmation`): Flow hace `POST` con `Content-Type: application/x-www-form-urlencoded` y el cuerpo `token`. El comercio debe responder HTTP 200 en menos de 15 segundos (un rango razonable es 1 a 10). Si la respuesta no es 200 o tarda más, Flow manda un correo de alerta; el estado del pago en Flow no cambia por eso. Con el token se llama a `GET /payment/getStatus`. Fuente: [Confirmación de orden](https://developers.flow.cl/docs/tutorial-basics/order-confirmation), [Notificaciones de Flow](https://developers.flow.cl/api) y el callback del OpenAPI de `POST /payment/create` (respuesta 200).

Opencarrito ya responde 200 `{"received": true}` en `POST /api/hooks/{gateway}/{payment_id}` e ignora el cuerpo: el estado sale de `getStatus`, no del POST. El plazo de 15 segundos incluye esa consulta.

Retorno (`urlReturn`): Flow hace `POST` desde el navegador, con `token` en el cuerpo. El `Accept` es `text/html`, `application/xhtml+xml` o `application/xml`. La documentación dice que, al recibir ese POST, el comercio puede redirigir al usuario a su página de resultado. Un código distinto de 200 en `urlReturn` no genera la alerta de la confirmación. Fuente: [Finalización de orden](https://developers.flow.cl/docs/tutorial-basics/order-finished).

La ruta de retorno de Opencarrito reconcilia con `getStatus` (no lee el cuerpo) y responde 303 hacia la URL del comercio. Eso es la redirección que el tutorial permite. No hace falta otra respuesta.

## Límites

| Límite | Valor | Fuente |
|---|---|---|
| Monto mínimo en Chile | 350 CLP | [Woocommerce 8.0, pruebas en sandbox](https://developers.flow.cl/docs/plugins/woocommerce/latest). El ejemplo de error de un invoice en el OpenAPI dice «The minimum amount is 350 CLP». |
| Monto máximo | no publicado como número | El código de intento `-3` significa «Excede monto máximo», sin cifra. Ver dudas. |
| Vencimiento del cobro | solo si se envía `timeout`, en segundos desde la creación. Si no se envía, la orden no expira | OpenAPI `timeout` |
| Plazo de la confirmación | HTTP 200 en menos de 15 segundos | [Confirmación de orden](https://developers.flow.cl/docs/tutorial-basics/order-confirmation) |
| Plazo de la llamada del adaptador | 15 segundos, el de `payment.GatewayTimeout` | decisión de este change, no de Flow |

Códigos de error de un intento de pago (solo `getStatusExtended`, que este adaptador no llama): `-1` tarjeta inválida, `-2` error de conexión, `-3` excede monto máximo, `-4` fecha de expiración inválida, `-5` problema en autenticación, `-6` rechazo general, `-7` tarjeta bloqueada, `-8` tarjeta vencida, `-9` transacción no soportada, `-10` problema en la transacción, `-11` excede límite de reintentos, `999` error desconocido. Fuente: [Códigos de error de intentos de pago](https://developers.flow.cl/api).

## Datos de prueba

La compra contra el sandbox no es parte de este change. La hace `f1a-12-verificar-flow`. Procedimiento, sin inventar su resultado:

1. Crear una cuenta en [https://sandbox.flow.cl](https://sandbox.flow.cl).
2. Copiar `apiKey` y `secretKey` desde [https://sandbox.flow.cl/app/web/misDatos.php](https://sandbox.flow.cl/app/web/misDatos.php).
3. Arrancar Opencarrito con `OPENCARRITO_SECRETS_KEY` (32 bytes en base64: `openssl rand -base64 32`).
4. En Configuración → Pagos, guardar esas credenciales en el modo de prueba y habilitar Flow en modo de prueba. El modo real sigue bloqueado.
5. En la tienda de ejemplo (`examples/astro-basic`, cuando exista; la usa `f1a-12-verificar-flow`), con la clave publicable de prueba, armar un pedido de al menos 350 CLP y elegir Flow.
6. Pago aceptado: tarjeta `4051885600446623`, cualquier vencimiento, CVV `123`. En la simulación del banco, RUT `11111111-1` (también documentado como `11.111.111-1`) y clave `123`. Fuente: [pruebas en sandbox](https://developers.flow.cl/api) y [credenciales de prueba](https://developers.flow.cl/docs/credentials).
7. Pago rechazado: tarjeta `5186059559590568`, el mismo vencimiento, CVV, RUT y clave. Fuente: [Woocommerce 8.0](https://developers.flow.cl/docs/plugins/woocommerce/latest).
8. Servipag, Multicaja, Mach y Cryptocompra muestran un simulador: hay que pulsar aceptar. Fuente: [pruebas en sandbox](https://developers.flow.cl/api).
9. Flow no puede notificar a `localhost`. Sin una URL pública, el pedido se cierra por el retorno del navegador o por la tarea `payment.reconcile`. Hay que anotar cuál ocurrió. No se anota aquí un resultado que no se haya hecho.

## Estado de verificación

- Documentación revisada: 2026-12-09.
- Compra en el ambiente de pruebas: pendiente (`f1a-12-verificar-flow`).
- Modo real: bloqueado hasta esa compra.

## Dudas abiertas

- El monto máximo en CLP no aparece como cifra. No se valida un máximo en el adaptador.
- La documentación no dice qué `status` devuelve `getStatus` cuando vence `timeout`. Un valor fuera de 1–4 es un error y el pago no cambia de estado.
- `currency` no está en `required` de `POST /payment/create`, aunque el tutorial lo muestra. El adaptador lo envía cuando la entrada trae moneda.
- El `message` del objeto `Error` no se copia al error del adaptador: podría repetir parámetros de la petición.
