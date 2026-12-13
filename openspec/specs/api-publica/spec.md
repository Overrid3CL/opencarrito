# api-publica Specification

## Purpose

Define las reglas comunes de la superficie `/api/public/v1` que consume el widget desde el navegador del comprador: autenticación por clave publicable, origen, CORS, límite de peticiones y formato de errores.

## Requirements

### Requirement: Autenticación por clave publicable

Toda ruta de `/api/public/v1` que el contrato marca con `publishableKey` MUST exigir una clave publicable activa en la cabecera `X-Opencarrito-Key`.

#### Scenario: Sin cabecera

- **WHEN** se pide `GET /api/public/v1/config` sin `X-Opencarrito-Key`
- **THEN** la respuesta es 401 con `error.code` igual a `missing_key`

#### Scenario: Clave desconocida, mal formada o rotada

- **WHEN** se pide con `X-Opencarrito-Key: pk_test_noexiste`, con `sk_algo` o con una clave ya rotada
- **THEN** la respuesta es 401 con `error.code` igual a `invalid_key`

### Requirement: Origen permitido

Cuando la petición trae la cabecera `Origin`, el sistema MUST aceptar la petición solo si el nombre de host del origen, sin puerto y sin prefijo `www.`, es un dominio permitido de la tienda. Con una clave de prueba MUST aceptar además `localhost` y `127.0.0.1`. Una petición sin `Origin` MUST aceptarse.

#### Scenario: Origen permitido con www y puerto

- **WHEN** la tienda permite `polerasnunoa.cl` y la petición trae `Origin: https://www.polerasnunoa.cl:8443`
- **THEN** la petición se acepta

#### Scenario: Origen no permitido

- **WHEN** la petición trae `Origin: https://otro-sitio.cl`
- **THEN** la respuesta es 403 con `error.code` igual a `origin_not_allowed`

#### Scenario: localhost con clave de prueba

- **WHEN** la petición trae la clave de prueba y `Origin: http://localhost:4321`
- **THEN** la petición se acepta

#### Scenario: localhost con clave real

- **WHEN** la petición trae la clave real y `Origin: http://localhost:4321`, y `localhost` no es un dominio permitido
- **THEN** la respuesta es 403 con `error.code` igual a `origin_not_allowed`

#### Scenario: Sin cabecera Origin

- **WHEN** la petición trae una clave válida y ninguna cabecera `Origin`
- **THEN** la petición se acepta

### Requirement: CORS

El sistema MUST responder toda petición a `/api/public/v1` que traiga `Origin` con `Access-Control-Allow-Origin` igual a ese origen y `Vary: Origin`, también en las respuestas de error, y MUST NOT enviar `Access-Control-Allow-Credentials`. Una petición `OPTIONS` de preflight MUST responderse con 204 sin exigir clave.

#### Scenario: Preflight

- **WHEN** se envía `OPTIONS /api/public/v1/orders` con `Origin: https://polerasnunoa.cl` y `Access-Control-Request-Method: POST`
- **THEN** la respuesta es 204
- **THEN** trae `Access-Control-Allow-Origin: https://polerasnunoa.cl`, `Access-Control-Allow-Methods: GET, POST, OPTIONS`, `Access-Control-Allow-Headers: Content-Type, X-Opencarrito-Key` y `Access-Control-Max-Age: 600`

#### Scenario: Error legible desde el navegador

- **WHEN** una petición con `Origin: https://otro-sitio.cl` recibe 403
- **THEN** la respuesta trae `Access-Control-Allow-Origin: https://otro-sitio.cl`

### Requirement: Límite de peticiones por IP

El sistema MUST limitar las peticiones a `/api/public/v1` por dirección IP a la cantidad por minuto configurada en `PUBLIC_API_RATE_LIMIT_PER_MIN` (120 por defecto).

#### Scenario: Límite superado

- **WHEN** una misma IP supera el límite configurado dentro de un minuto
- **THEN** la respuesta es 429 con `error.code` igual a `rate_limited` y la cabecera `Retry-After`

### Requirement: Errores con un solo formato

Toda respuesta de error de `/api/public/v1`, incluidas la ruta inexistente y el método no permitido, MUST ser JSON con la forma `{"error":{"code","message","request_id"}}`, con `code` en inglés y `message` en español.

#### Scenario: Ruta inexistente

- **WHEN** se pide `GET /api/public/v1/no-existe` con una clave válida
- **THEN** la respuesta es 404, es JSON y `error.code` es `not_found`

### Requirement: Configuración pública de la tienda

`GET /api/public/v1/config` MUST devolver el nombre público, el modo, la moneda, los métodos de entrega con el modo de despacho, su costo fijo y las instrucciones de retiro, y la lista de pasarelas habilitadas en ese modo, con la forma del esquema `Config` del contrato. Con modo de despacho `zones`, `shipping.delivery.cost` MUST ser `null`. El sistema MUST NOT incluir el correo de avisos, los dominios, las zonas, las tarifas ni ningún otro dato de la organización.

#### Scenario: Respuesta completa

- **WHEN** la tienda `Poleras Ñuñoa` tiene despacho con costo fijo 3990 y retiro deshabilitado, y se pide la configuración con la clave de prueba
- **THEN** la respuesta es 200 con `store.name` `Poleras Ñuñoa`, `livemode` `false`, `currency` `CLP`, `shipping.delivery` `{"enabled": true, "mode": "flat", "cost": 3990}`, `shipping.pickup.enabled` `false` y `gateways` `[]`

#### Scenario: No expone datos privados

- **WHEN** se pide la configuración
- **THEN** el cuerpo no contiene el correo de avisos ni la lista de dominios

#### Scenario: Despacho por zonas

- **WHEN** la tienda despacha por zonas
- **THEN** `shipping.delivery` es `{"enabled": true, "mode": "zones", "cost": null}` y el cuerpo no contiene nombres de zonas ni tarifas

### Requirement: Rutas montadas iguales al contrato

El sistema MUST montar bajo `/api/public/v1` y `/api/hooks` solo operaciones que existen en `docs/contracts/public-api.openapi.yaml`.

#### Scenario: Ruta fuera del contrato

- **WHEN** alguien monta una ruta bajo `/api/public/v1` que no está en el contrato
- **THEN** el test `TestRoutesMatchContract` falla

### Requirement: La configuración informa si hay factura

`GET /api/public/v1/config` MUST incluir `invoice.enabled`, verdadero solo si la tienda ofrece factura en el checkout.

#### Scenario: Tienda que no factura

- **WHEN** se pide la configuración de una tienda que no ofrece factura
- **THEN** la respuesta trae `invoice` `{"enabled": false}`

#### Scenario: Tienda que factura

- **WHEN** la tienda activa la opción
- **THEN** la respuesta trae `invoice` `{"enabled": true}`
