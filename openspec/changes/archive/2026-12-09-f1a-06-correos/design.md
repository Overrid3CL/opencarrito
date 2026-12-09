# Design

## Context

- `payment.Service.OnPaid(hook)` ejecuta `hook(ctx, tx, order, payment)` dentro
  de la transacción de pago (`f1a-04`).
- `outbox.Enqueue(ctx, q, outbox.Message{…})` acepta un `*sql.Tx` y deduplica
  por `(org_id, idempotency_key)` (`internal/feature/outbox/repository.go`).
- `outbox.EmailSender` hoy pasa `Body` al `mail.Mailer` sin distinguir HTML de texto.

## Goals / Non-Goals

**Goals:**
- Correos legibles en cualquier cliente, sin recursos externos.
- Cero posibilidad de «pagado sin correo» o «correo sin pago».

**Non-Goals:**
- Diseño de marca, logo de la tienda.
- Seguimiento de aperturas.

## Decisions

### Feature `internal/feature/ordermail`

Paquete nuevo, separado de `order` y de `payment` para que ninguno dependa de
plantillas ni del outbox.

```go
package ordermail

// Service renders and enqueues the e-mails of a paid order.
type Service struct{ /* stores *store.Service, orders *order.Service, appBaseURL string */ }

// orders: PaidHook lee las líneas con orders.ItemsTx dentro de la transacción.
func New(stores *store.Service, orders *order.Service, appBaseURL string) *Service

// PaidHook is registered with payment.Service.OnPaid.
func (s *Service) PaidHook(ctx context.Context, tx *sql.Tx, o order.Order, p payment.Payment) error

// Render builds both messages without touching the database (for tests).
func (s *Service) Render(st store.Store, o order.Order) (buyer, merchant *Mail, err error)

type Mail struct {
	To, Subject, HTML string
}
```

`PaidHook`:

1. `store.Get(ctx, o.OrgID)` (lectura fuera de `tx`; la tienda no cambia en esta transacción).
2. `Render`.
3. `outbox.Enqueue(ctx, tx, outbox.Message{OrgID: o.OrgID, Channel: outbox.ChannelEmail,
   Recipient: mail.To, Subject: mail.Subject, Body: mail.HTML,
   IdempotencyKey: "order:" + o.ID + ":paid:buyer", ReferenceType: "order", ReferenceID: o.ID})`
   y lo mismo con `:paid:merchant` si `merchant != nil`.
4. Cualquier error se devuelve (revierte el pago; ver riesgos).

`o` llega de `order.GetForUpdate`, que no trae las líneas: `PaidHook` las lee
con una consulta dentro de `tx`. Para eso `order.Service` gana
`ItemsTx(ctx, tx, orgID, orderID) ([]pricing.PricedLine, error)`.

Registro en `cmd/api/main.go`: `paymentFeature.Service.OnPaid(orderMail.PaidHook)`.

### Asuntos

| Mensaje | Asunto |
|---|---|
| Comprador | `Recibimos tu pago - Pedido {número} de {nombre de la tienda}` |
| Comerciante | `Nuevo pedido pagado - {número} ({total con formato})` |

Con `o.Livemode == false` se antepone `[PRUEBA] `.

### Plantillas

`internal/feature/ordermail/templates/{buyer_paid.html,merchant_paid.html}`,
embebidas con `//go:embed` y procesadas con `html/template` (que escapa solo).
Escritas desde cero para este proyecto (ADR-0011).

- Primera línea exacta: `<!doctype html>`.
- Solo tablas y estilos en línea. Sin `<img>`, `<link>`, `<script>`, fuentes ni
  URLs externas. El único enlace es el del panel, en el correo del comerciante:
  `{appBaseURL}/orders/{o.ID}`.
- Los montos se formatean con `amount.Minor.Format()` mediante una función de
  plantilla `clp`. El nombre de la región con `regioncl.Name`.
- Contenido del correo del comprador, en este orden: saludo con el nombre;
  «Recibimos tu pago» y el número; aviso de prueba si corresponde; tabla de
  líneas (producto, cantidad, total); subtotal; envío; total; `IVA incluido: $…`;
  bloque de entrega (dirección completa, o «Retiro en tienda» más las
  instrucciones); nombre de la tienda.
- Contenido del correo del comerciante: número y total; aviso de prueba; datos
  del comprador (nombre, correo, teléfono, RUT si hay); tabla de líneas; totales;
  bloque de entrega; enlace al panel.
- Datos de vista: un struct `view` propio, armado en Go. Las plantillas no
  llaman métodos del dominio.

### Cambio en el outbox

`internal/feature/outbox/drivers.go`, `EmailSender.Send`: si
`strings.HasPrefix(strings.ToLower(strings.TrimSpace(msg.Body)), "<!doctype html")`
entonces `mail.Message{To, Subject, HTML: msg.Body}` (con `Body` vacío, para que
el mailer derive el texto como ya sabe hacer); si no, lo de hoy. No cambia
ningún otro comportamiento del outbox.

### Archivos

- **Crea:** `internal/feature/ordermail/{ordermail.go,render.go,view.go}` con sus
  `_test.go`, `internal/feature/ordermail/templates/{buyer_paid.html,merchant_paid.html}`,
  `internal/feature/ordermail/testdata/` (HTML esperado de los casos de prueba).
- **Modifica:** `internal/feature/outbox/drivers.go` y `drivers_test.go`,
  `internal/feature/order/{service.go,repository_postgres.go}` (`ItemsTx`),
  `cmd/api/main.go`.

## Risks / Trade-offs

- **Un fallo al renderizar o encolar revierte el pago.** Es la consecuencia de
  la atomicidad. El encolado es un `INSERT`; el renderizado es puro y está
  cubierto por tests con datos extremos (nombres largos, sin teléfono, sin
  dirección). La reconciliación siguiente lo reintenta.
- **El cuerpo queda guardado en claro en `outbound_messages`** con datos
  personales del comprador. La base ya lo advierte en `docs/outbox.md`; no
  se incluyen secretos ni el token del pedido.
- **El proveedor de correo puede fallar:** lo absorbe el outbox con reintentos.
  Un correo que termina en `dead` se ve en Administración → Mensajes salientes.
