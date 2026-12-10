# Design

## Context

- ADR-0012 fija las decisiones: entrega por el outbox, firma Standard Webhooks,
  sobre común, protección del destino, reintentos del outbox.
- El outbox ya admite canales nuevos: `outbox.Options.Senders` recibe un
  `map[string]outbox.Sender`. Hoy se construye en `cmd/api/main.go` con
  `outbox.New(db, cfg, outbox.Options{Mailer: …, Audit: …})`.
- `payment.Service.OnPaid` corre ganchos dentro de la transacción que marca el
  pedido pagado. `ordermail` es el modelo (lee las líneas con
  `order.Service.ItemsTx`).
- Modelo de un secreto cifrado por tienda y modo:
  `internal/feature/payment/credentials_postgres.go` (`secretbox.Seal` con un
  contexto que ata el dato a su fila).
- Modelo de «se muestra una sola vez»: `internal/feature/apikey/handler.go`,
  método `Create` (vuelve a pintar la página con el valor; no lo guarda en un
  aviso ni redirige).

## Goals / Non-Goals

**Goals:**
- Que el comerciante reciba cada pedido pagado, firmado, sin sondear.
- Que pueda saber por qué no le llegó uno, y reenviarlo.
- Que la dirección que escribe no sirva para alcanzar la red interna.

**Non-Goals:**
- Cambiar el trabajador del outbox o su política de reintentos.
- Más tipos de evento. El sobre y el canal quedan listos para agregarlos.

## Decisions

### Datos: migración 345

`internal/feature/webhook/migrations/345_webhook_endpoints.sql`:

```sql
CREATE TABLE IF NOT EXISTS webhook_endpoints (
    org_id     TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    livemode   BOOLEAN     NOT NULL,
    url        TEXT        NOT NULL,
    enabled    BOOLEAN     NOT NULL DEFAULT FALSE,
    secret_enc BYTEA       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (org_id, livemode)
);
```

`secret_enc` = `secretbox.Seal(secreto, "webhook:<org_id>:<test|live>")`. Sin
`OPENCARRITO_SECRETS_KEY` la página lo dice y no deja guardar, como hace Pagos.

### Paquete `internal/feature/webhook`

| Archivo | Contenido |
|---|---|
| `webhook.go` | `New(db, cfg) (*Feature, error)`, migraciones, `Feature{Store, Sender, Settings}` |
| `endpoint.go`, `endpoint_postgres.go` | `Endpoint`, `Store.Get/Save/SetEnabled/RotateSecret`; toda consulta con `org_id` |
| `sign.go` | `Sign(secret []byte, id string, ts time.Time, body []byte) string` y `Verify` (solo para tests y para el evento de prueba) |
| `event.go` | `Envelope`, `NewOrderPaid(o order.Order, items, p payment.Payment, now) (id string, body []byte, err error)` |
| `guard.go` | `ValidateURL(raw string, allowInsecure bool) error` y `DialControl(allowPrivate bool)` |
| `deliver.go` | `Deliverer.Deliver(ctx, ep Endpoint, id string, body []byte) (status int, err error)` |
| `sender.go` | `Sender`, que cumple `outbox.Sender` |
| `hook.go` | `PaidHook(orders) payment.PaidHook` |
| `handler_settings.go`, `routes.go`, `permissions.go`, `dto.go` | Panel |

### Secreto y firma

- Secreto: 32 bytes de `crypto/rand`. Se muestra como `whsec_` + base64
  estándar con relleno.
- `Sign` devuelve `"v1," + base64(HMAC-SHA256(secreto, id + "." + unix + "." + cuerpo))`.
- Vector de prueba, comprobado con la librería pública `standardwebhooks`
  1.4.2 de npm (no se agrega al proyecto):

  ```
  secreto:   whsec_AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=   (bytes 0x00 a 0x1f)
  id:        evt_01JEXAMPLE0000000000000000
  timestamp: 1796914800
  cuerpo:    {"id":"evt_01JEXAMPLE0000000000000000","type":"order.paid","created_at":"2026-12-10T15:00:00Z","livemode":false,"data":{"order":{"number":12}}}
  firma:     v1,pJ/ifOJk2EA9JxD3IRYEnS02B/9k4Ahi5U6xkXEDfjk=
  ```

  `sign_test.go` MUST reproducir esa firma exacta.

### Cuerpo de `order.paid`

`id` del evento: `evt_` + UUID v4 sin guiones, generado al encolar. Como la
clave de idempotencia del outbox impide encolar dos veces, el `id` y el cuerpo
son los mismos en todos los reintentos.

```json
{
  "id": "evt_3f0c…",
  "type": "order.paid",
  "created_at": "2026-12-10T15:00:00Z",
  "livemode": false,
  "data": {
    "order": {
      "id": "9f3c…",
      "number": 12,
      "status": "paid",
      "currency": "CLP",
      "subtotal": 19990,
      "shipping_total": 3990,
      "total": 23980,
      "tax_included": 3829,
      "created_at": "2026-12-10T14:58:11Z",
      "paid_at": "2026-12-10T15:00:00Z",
      "customer": { "name": "Ana Pérez", "email": "ana@example.com", "phone": "+56912345678", "rut": "12.345.678-5" },
      "shipping_method": "delivery",
      "shipping_address": { "line1": "Av. Siempre Viva 742", "line2": "", "comuna": "Providencia", "region": "RM" },
      "items": [
        { "id": "polera-negra", "name": "Polera negra", "unit_price": 9995, "quantity": 2, "total": 19990, "url": "https://…", "image_url": "https://…" }
      ],
      "payment": { "id": "…", "gateway": "flow", "amount": 23980 }
    }
  }
}
```

- Mismos nombres y formatos que la API pública (`snake_case`, montos enteros en
  pesos, fechas RFC 3339 en UTC).
- `shipping_address` es `null` en un retiro en tienda. `phone` y `rut` son `""`
  si el comprador no los dio.
- **No** incluye el token del pedido, `origin_host`, `needs_review` ni la
  referencia de la pasarela.
- El orden de las claves es fijo (structs, no mapas) y un archivo golden lo fija.
- **Tamaño.** El outbox rechaza un cuerpo de más de 256 KiB
  (`maxBodyLen`), y un pedido puede tener 100 líneas con dos URL de hasta
  2.000 caracteres cada una: unos 420 kB en el peor caso. Como el gancho corre
  en la transacción del pago, ese rechazo impediría confirmar el pago. Regla:
  si el cuerpo armado supera 200 KiB, se arma de nuevo con `url` e `image_url`
  vacíos en todas las líneas (queda muy por debajo del límite). El gancho
  nunca falla por tamaño.

### Encolar: el gancho

`PaidHook` corre dentro de la transacción del pago:

1. Lee el destino de `(o.OrgID, o.Livemode)` con la transacción. Si no existe o
   no está habilitado, termina sin encolar.
2. Arma el cuerpo y encola:

```go
outbox.Enqueue(ctx, tx, outbox.Message{
    OrgID:          o.OrgID,
    Channel:        "webhook",
    Recipient:      host,            // solo esquema y host, sin ruta ni consulta
    Subject:        "order.paid",
    Body:           string(body),
    Data:           map[string]any{"event_id": id, "livemode": o.Livemode},
    IdempotencyKey: "order:" + o.ID + ":paid:webhook",
    ReferenceType:  "order",
    ReferenceID:    o.ID,
})
```

No hace ninguna llamada externa. Un error devuelve error y revierte el pago,
como el gancho de correos.

`cmd/api/main.go`: `webhook.New(db, cfg)` **antes** de `outbox.New`, que recibe
`Senders: map[string]outbox.Sender{"webhook": webhookFeature.Sender}`; después
de crear pagos, `paymentFeature.Service.OnPaid(webhookFeature.PaidHook(orderFeature.Service))`,
a continuación del gancho de correos.

### Enviar: `Sender`

1. Lee el destino actual de `(msg.OrgID, livemode de msg.Data)`. Si no existe o
   está deshabilitado → `outbox.PermanentError`. La dirección y el secreto son
   los **actuales**, no los del momento de encolar: si el comerciante corrigió
   la dirección, el reintento va a la nueva.
2. `Deliverer.Deliver`. Resultado:

| Caso | Error que devuelve `Send` |
|---|---|
| 2xx | ninguno; `ProviderMessageID` = `event_id` |
| otro estado HTTP | `RetryableError("HTTP <estado>")` |
| tiempo agotado, conexión rechazada, DNS, TLS | `RetryableError` con una de esas cuatro palabras, sin la dirección |
| destino no permitido | `PermanentError("destino no permitido")` |

El texto del error queda en `last_error` y se muestra al comerciante: MUST NOT
contener el secreto, la firma, la ruta ni la consulta de la dirección.

### `Deliverer`

- `http.Client` propio, **no** `platform/httpclient` (ese reintenta por su
  cuenta; aquí reintenta el outbox). `Timeout: 10 * time.Second`.
- `Transport`: `Proxy: nil`; `DialContext` de un `net.Dialer` con
  `Control: DialControl(allowPrivate)`.
- `CheckRedirect` devuelve `http.ErrUseLastResponse`.
- Cabeceras: `Content-Type: application/json`, `User-Agent: Opencarrito-Webhooks/1`,
  `webhook-id`, `webhook-timestamp`, `webhook-signature`.
- Lee como máximo 64 KiB de la respuesta y los descarta.
- En los logs, solo el host del destino y el estado.

### Protección del destino (`guard.go`)

`allowPrivate = !cfg.IsProduction() || cfg.WebhookAllowPrivateHosts`
(`WEBHOOK_ALLOW_PRIVATE_HOSTS`, falso por defecto; va a `.env.example` con una
línea de explicación).

`ValidateURL` (al guardar): URL absoluta, sin usuario ni contraseña, con host,
hasta 500 caracteres, esquema `https`; `http` solo si `allowPrivate`.

`DialControl` (al conectar) recibe la IP ya resuelta. Con `allowPrivate` falso
rechaza la conexión si la IP, después de `Unmap()`:

- no es `IsGlobalUnicast()`, o es `IsPrivate()` (cubre 10/8, 172.16/12,
  192.168/16 y fc00::/7); con eso quedan fuera también loopback, enlace local
  (169.254/16, fe80::/10), multidifusión y la dirección sin especificar;
- o está en `100.64.0.0/10`, `192.0.0.0/24`, `198.18.0.0/15` o `64:ff9b::/96`.

Test con tabla: cada rango de arriba rechazado, `93.184.216.34` y
`2606:2800:220:1::1` aceptadas, `::ffff:127.0.0.1` rechazada.

### Panel: Configuración → Webhooks

Permiso `webhook.manage` («Gestionar webhooks», grupo «Tienda»), solo
administradores. Sección `webhooks` en `web/lib/settings-nav.ts`.

```
GET  /settings/webhooks
POST /settings/webhooks/{mode}             campos: url, enabled
POST /settings/webhooks/{mode}/secret      regenera
POST /settings/webhooks/{mode}/test        envía un evento de prueba
POST /settings/webhooks/deliveries/{id}/retry
```

`{mode}` es `test` o `live`; otro valor → 404.

- **Guardar:** valida con `ValidateURL`. La primera vez crea el secreto y
  vuelve a pintar la página mostrándolo una vez, con un botón para copiarlo y
  el texto «No lo volveremos a mostrar». Las siguientes veces redirige con un
  aviso.
- **Regenerar secreto:** con confirmación («Las entregas firmadas con el
  secreto anterior dejarán de verificarse en tu servidor»). Muestra el nuevo
  una vez.
- **Enviar evento de prueba:** llamada directa, fuera del outbox y sin
  transacción abierta, con `type: "webhook.test"` y `data: {}`. La página
  muestra el resultado: «Tu servidor respondió 200», «Tu servidor respondió
  500» o «No pudimos conectar: tiempo agotado». Exige un destino guardado; no
  exige que esté habilitado.
- **Entregas recientes:** las últimas 25 del canal `webhook` de la
  organización, de ambos modos: fecha, tipo, número de pedido (enlace al
  pedido), modo, estado («Entregado», «Pendiente», «Reintentando», «Falló»),
  intentos y último error. «Reenviar» en las que fallaron. Textos en
  `web/lib/webhooks.ts`.

Formularios con `useForm` y objetos simples, nunca `FormData`.

### Cambios en `internal/feature/outbox`

Dos métodos nuevos, sin tocar el trabajador ni los existentes:

```go
// ListByOrg devuelve los últimos mensajes de un canal de una organización.
func (s *Service) ListByOrg(ctx context.Context, orgID, channel string, limit int) ([]Record, error)

// RetryByOrg reencola un mensaje failed o dead de esa organización y ese canal.
// Un id de otra organización o de otro canal devuelve ErrNotFound.
func (s *Service) RetryByOrg(ctx context.Context, orgID, channel, id string) error
```

Ambas consultas llevan `org_id = $1 AND channel = $2`.

### Auditoría

`ActionWebhookEndpointUpdated = "webhook.endpoint_updated"`,
`ActionWebhookSecretRotated = "webhook.secret_rotated"`,
`ActionWebhookDeliveryRetried = "webhook.delivery_retried"`,
`EntityWebhookEndpoint = "webhook_endpoint"`. Metadatos: el modo, `enabled` y
el host de la dirección. Nunca el secreto ni la dirección completa. Etiquetas
en `web/lib/audit.ts`.

### Documentación: `docs/webhooks.md`

Para quien recibe: qué es, cómo configurarlo, el cuerpo de `order.paid` campo
por campo, las tres cabeceras, cómo verificar la firma (con una librería de
Standard Webhooks y a mano, en un ejemplo de menos de 20 líneas), responder 2xx
rápido y procesar después, reconocer duplicados por `webhook-id`, rechazar
marcas de tiempo de más de 5 minutos, que en pedidos muy grandes `url` e
`image_url` llegan vacíos, cuántas veces se reintenta y que después
hay que reenviar a mano, y la regla de compatibilidad (se pueden agregar
campos). Para quien hospeda: `WEBHOOK_ALLOW_PRIVATE_HOSTS`.

### Archivos

- **Crea:** `internal/feature/webhook/**`, `web/pages/Settings/Webhooks.tsx`,
  `web/lib/webhooks.ts` y su test, `docs/webhooks.md`, `web/e2e/webhooks.spec.ts`.
- **Modifica:** `internal/feature/outbox/{service.go,repository.go}` y sus
  tests, `internal/platform/config/` (campo `WebhookAllowPrivateHosts`),
  `.env.example`, `internal/platform/audit/actions.go`, `web/lib/audit.ts`,
  `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/` (catálogo y golden),
  `internal/platform/permission/legacy.go`, `web/lib/permissions.ts`,
  `web/lib/settings-nav.ts`, `docs/outbox.md` (nombrar el canal nuevo),
  `README.md`.

## Risks / Trade-offs

- **Ventana de reintentos corta** (unos 8 minutos con la configuración por
  defecto). ADR-0012 lo acepta; el reenvío manual y la lista de entregas lo
  hacen visible. Si se pierde más de lo tolerable, el siguiente paso es una
  política por canal en el outbox.
- **El evento de prueba es una llamada dentro de una petición del panel.**
  Puede tardar hasta 10 segundos. Está detrás de sesión y permiso, y pasa por
  la misma protección de destino.
- **Datos del comprador en el outbox en claro**, hasta `OUTBOX_RETENTION_DAYS`.
  Igual que los correos; el administrador de la plataforma los puede ver.
- **Un gancho más en la transacción del pago.** Si falla, el pago no se
  confirma y la reconciliación lo reintenta. Solo lee una fila y escribe otra.
- **`Proxy: nil`:** en una instalación que solo sale a Internet por un proxy,
  los webhooks no funcionan. Se documenta.
