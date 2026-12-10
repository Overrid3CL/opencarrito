# Design

## Context

- `orders.status` ya admite `cancelled`, pero ningún código lo escribe.
- `payment.reviewReason` ya trata un pago confirmado sobre un pedido cancelado:
  no lo marca pagado y lo deja para revisión con `order_not_payable`.
  `payment.Service.Start` ya rechaza un pedido que no está `pending_payment`.
  Este change no toca `internal/feature/payment`.
- `ordermail` encola correos en la transacción del pago mediante
  `payment.Service.OnPaid`. Aquí se repite el patrón con ganchos de `order`.
- Modelo de acción con formulario en el panel: `internal/feature/payment/handler_settings.go`
  (`httpx.EnsureForm`, errores por campo, aviso y redirección 303).

## Goals / Non-Goals

**Goals:**
- Que el comerciante sepa de un vistazo qué pedidos pagados le falta entregar.
- Que el comprador reciba el número de seguimiento sin que nadie le escriba a mano.
- Que cancelar nunca deje un pedido en un estado que el núcleo de pagos no entienda.

**Non-Goals:**
- Mover dinero. Cancelar un pedido pagado es una anotación; el reembolso se
  hace fuera de Opencarrito hasta F2.
- Un estado nuevo de pedido. La entrega es un dato aparte del estado de pago.

## Decisions

### La entrega no es un estado del pedido

`orders.status` sigue con sus cuatro valores (`pending_payment`, `paid`,
`expired`, `cancelled`): es lo que mira el núcleo de pagos y lo que ve el widget.
La entrega va en una columna propia, `fulfillment_status`, con `unfulfilled` y
`fulfilled`. Así este change no toca la máquina de pagos ni el contrato público.

El panel traduce `fulfilled` según el método de entrega: «Despachado» si es
`delivery`, «Entregado» si es `pickup`.

### Migración 340

`internal/feature/order/migrations/340_order_fulfillment.sql`:

```sql
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS fulfillment_status TEXT NOT NULL DEFAULT 'unfulfilled'
        CHECK (fulfillment_status IN ('unfulfilled', 'fulfilled')),
    ADD COLUMN IF NOT EXISTS fulfilled_at     TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS tracking_carrier TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS tracking_number  TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS tracking_url     TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS cancelled_at     TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancel_reason    TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_orders_to_fulfill
    ON orders(org_id, livemode, created_at DESC)
    WHERE status = 'paid' AND fulfillment_status = 'unfulfilled';
```

No se edita `320_orders.sql`.

### Servicio

`internal/feature/order/actions.go`:

```go
var (
	ErrNotCancellable = errors.New("order: not cancellable")
	ErrNotFulfillable = errors.New("order: not fulfillable")
	ErrNoTracking     = errors.New("order: tracking not editable")
	ErrStale          = errors.New("order: changed since it was read")
)

type Tracking struct {
	Carrier string // hasta 80
	Number  string // hasta 80
	URL     string // vacío o URL absoluta http/https, hasta 500
}

type CancelInput struct {
	ExpectedStatus string // el estado que el formulario mostraba
	Reason         string // opcional, hasta 500
	NotifyBuyer    bool
}

type FulfillInput struct {
	Tracking    Tracking // se ignora si el pedido es pickup
	NotifyBuyer bool     // se ignora si el pedido es pickup
}

// ActionEvent es lo que reciben los ganchos, dentro de la transacción.
type ActionEvent struct {
	Order       Order // ya con el cambio aplicado y con sus líneas
	WasPaid     bool  // solo en cancelación: el pedido estaba pagado
	NotifyBuyer bool
}

type ActionHook func(ctx context.Context, tx *sql.Tx, ev ActionEvent) error

func (s *Service) OnCancelled(h ActionHook)
func (s *Service) OnFulfilled(h ActionHook)

func (s *Service) Cancel(ctx context.Context, sc scope.Scope, id string, in CancelInput) (Order, error)
func (s *Service) Fulfill(ctx context.Context, sc scope.Scope, id string, in FulfillInput) (Order, error)
func (s *Service) UpdateTracking(ctx context.Context, sc scope.Scope, id string, t Tracking) (Order, error)
```

Las tres abren una transacción, leen el pedido con `GetForUpdate` (siempre con
`org_id`), comprueban la regla, escriben, registran auditoría y llaman a los
ganchos antes de confirmar. Un gancho que falla revierte todo.

| Acción | Se permite cuando | Efecto |
|---|---|---|
| `Cancel` | `status` es `pending_payment` o `paid`, **y** `fulfillment_status` es `unfulfilled`, **y** `status == in.ExpectedStatus` | `status = 'cancelled'`, `cancelled_at`, `cancel_reason` |
| `Fulfill` | `status` es `paid` y `fulfillment_status` es `unfulfilled` | `fulfillment_status = 'fulfilled'`, `fulfilled_at`, seguimiento |
| `UpdateTracking` | `status` es `paid`, `fulfillment_status` es `fulfilled` y `shipping_method` es `delivery` | reemplaza el seguimiento |

Errores: estado distinto de `ExpectedStatus` → `ErrStale`; el resto de los
incumplimientos → `ErrNotCancellable`, `ErrNotFulfillable` o `ErrNoTracking`.
Datos mal formados → `*ValidationError` con claves `reason`, `carrier`,
`tracking_number`, `tracking_url`.

**Por qué `ExpectedStatus`:** el diálogo de cancelación dice cosas distintas
para un pedido sin pagar y para uno pagado. Si el pago se confirma mientras el
diálogo está abierto, el comerciante estaría cancelando un pedido pagado
creyendo que no lo está. Con `ErrStale` se le pide mirar de nuevo.

**Concurrencia con el pago:** `payment.onPaid` también toma el pedido con
`GetForUpdate`, así que las dos operaciones van una detrás de la otra. La
reconciliación bloquea primero el pago y luego el pedido; `Cancel` solo bloquea
el pedido: no hay orden cruzado. Si gana `Cancel`, el pago que llegue después
queda para revisión (`order_not_payable`), que es lo que ya hace el núcleo.

`ExpireDue` no toca pedidos cancelados (solo vence `pending_payment`).

### Auditoría

`order.Service` gana `SetAudit(*audit.Recorder)` (como `payment.CredentialStore`),
que `order.New` llama con `audit.NewRecorder(db)`. Cada acción registra su
evento con `RecordTx`, dentro de la misma transacción: si la auditoría falla,
el cambio no se guarda.

En `internal/platform/audit/actions.go`: `ActionOrderCancelled = "order.cancelled"`,
`ActionOrderFulfilled = "order.fulfilled"`, `ActionOrderTrackingUpdated = "order.tracking_updated"`,
`EntityOrder = "order"`. Sus etiquetas van en `web/lib/audit.ts` (un test lo
exige). Metadatos: `number`, `livemode` y, en la cancelación, `was_paid`.
**Nunca** datos del comprador ni el motivo escrito.

### Permiso

`order.manage` («Gestionar pedidos», grupo «Pedidos») en
`internal/feature/order/permissions.go`. En `permission/legacy.go` lo reciben
los mismos roles que hoy tienen `store.manage`. `web/lib/permissions.ts` lo declara.

### Rutas del panel

En `internal/feature/order/routes.go`, las tres con `RequirePermission(PermManage)`:

```
POST /orders/{id}/cancel     campos: expected_status, reason, notify_buyer
POST /orders/{id}/fulfill    campos: carrier, tracking_number, tracking_url, notify_buyer
POST /orders/{id}/tracking   campos: carrier, tracking_number, tracking_url
```

`handler_actions.go`: `httpx.EnsureForm`; `scope.RequireOrg`; pedido de otra
organización o inexistente → 404. Resultado:

| Caso | Respuesta |
|---|---|
| Éxito | aviso de éxito y redirección 303 a `/orders/{id}` |
| `*ValidationError` | `inertia.ValidationError` sobre `Orders/Show` con las props del detalle, como hace `payment.SettingsHandler.validation` |
| `ErrStale` | aviso de error «El pedido cambió mientras lo veías. Revísalo de nuevo.» y 303 |
| `ErrNotCancellable`, `ErrNotFulfillable`, `ErrNoTracking` | aviso de error «Esa acción ya no se puede hacer sobre este pedido.» y 303 |

### Datos para las páginas

`toPanelOrder` agrega: `fulfillmentStatus`, `fulfilledAt`, `tracking`
(`{carrier, number, url}` o `null`), `cancelledAt`, `cancelReason`, y
`can: { cancel, fulfill, editTracking }`, calculado en el servidor con las
reglas de la tabla **y** el permiso `order.manage` del usuario. La página no
repite las reglas: muestra un botón si y solo si su `can` es verdadero.

Listado: `ListFilter` gana `Fulfillment string` (`""`, `unfulfilled`,
`fulfilled`; cualquier otro valor se trata como `""`), leído de `?fulfillment=`.
Con `unfulfilled` o `fulfilled` el SQL agrega `status = 'paid' AND
fulfillment_status = $n`. `ListRow` gana `FulfillmentStatus` y `ShippingMethod`.

### Interfaz

Formularios con `useForm` de Inertia y objetos simples, **nunca** `FormData`
(`httpx.EnsureForm` no lee `multipart/form-data`; pasó en `f1a-05`).
Diálogos con `web/components/ui/alert-dialog.tsx` y `dialog.tsx`.

`Orders/Show.tsx`:

- Sección «Entrega» con el estado: «Pendiente», «Despachado el …» o «Entregado
  el …», y el seguimiento si lo hay (el enlace se abre en otra pestaña con
  `rel="noopener noreferrer"`).
- Botón «Marcar como despachado» (`delivery`) o «Marcar como entregado»
  (`pickup`). Con `delivery` abre un diálogo con Transportista, Número de
  seguimiento y Enlace de seguimiento (los tres opcionales) y la casilla
  «Avisar al comprador por correo», marcada. Con `pickup` solo pide confirmar.
- Botón «Editar seguimiento» cuando `can.editTracking`.
- Botón «Cancelar pedido» (variante destructiva). El diálogo muestra:
  - pedido sin pagar: «El comprador ya no podrá pagar este pedido.»
  - pedido pagado: «Este pedido ya está pagado. Cancelarlo aquí **no devuelve
    el dinero**: el reembolso se hace desde tu pasarela de pago.»
  - Motivo (opcional, hasta 500 caracteres; «El comprador lo verá en el correo»)
    y la casilla «Avisar al comprador por correo», marcada.
- Pedido cancelado: «Cancelado el …» y el motivo.

`Orders/Index.tsx`: columna «Entrega» (vacía si el pedido no está pagado;
«Pendiente», «Despachado» o «Entregado» si lo está) y un filtro «Entrega» con
«Todas», «Por despachar» (`unfulfilled`) y «Entregados» (`fulfilled`). Las
etiquetas viven en `web/lib/orders.ts`.

### Correos

`ordermail` registra dos ganchos en `cmd/api/main.go`:
`orderFeature.Service.OnFulfilled(orderMail.FulfilledHook)` y
`OnCancelled(orderMail.CancelledHook)`. Cada uno encola **un** correo al
comprador con `outbox.Enqueue(ctx, tx, …)` cuando `ev.NotifyBuyer` es verdadero.

| Correo | Cuándo | Asunto | Clave de idempotencia |
|---|---|---|---|
| `buyer_fulfilled.html` | `Fulfill` de un pedido `delivery` con aviso | `Tu pedido N de <tienda> va en camino` | `order:<id>:fulfilled:buyer` |
| `buyer_cancelled.html` | `Cancel` con aviso | `Cancelamos tu pedido N de <tienda>` | `order:<id>:cancelled:buyer` |

- Un pedido `pickup` no genera correo al marcarlo entregado: el comprador lo
  tiene en la mano.
- `UpdateTracking` no envía correo.
- El de despacho lista las líneas y, si existen, transportista, número y enlace.
- El de cancelación incluye el motivo si se escribió y, si `ev.WasPaid`, la
  frase «Si ya pagaste, <tienda> se pondrá en contacto contigo por la devolución.»
- Mismas reglas que los correos de `f1a-06`: `html/template`, sin recursos
  externos, sin el token del pedido, prefijo `[PRUEBA]` en modo de prueba
  (`withTestPrefix`).

### Archivos

- **Crea:** los de `proposal.md`.
- **Modifica:** `internal/feature/order/{model.go,order.go,repository.go,repository_postgres.go,list.go,dto_panel.go,routes.go,permissions.go}`,
  `internal/feature/ordermail/{ordermail.go,render.go,view.go}`,
  `internal/platform/audit/actions.go`, `internal/platform/migrateall/` (catálogo y golden),
  `internal/platform/permission/legacy.go`, `cmd/api/main.go`,
  `web/pages/Orders/{Index.tsx,Show.tsx}`, `web/lib/{orders.ts,permissions.ts,audit.ts}`.

## Risks / Trade-offs

- **Cancelar un pedido pagado no devuelve dinero.** Lo dice el diálogo y lo
  dice el correo. Hasta F2 es responsabilidad del comerciante.
- **No se puede deshacer.** Un despacho o una cancelación marcados por error se
  quedan así; el seguimiento sí se corrige. Deshacer complicaría los correos ya
  enviados y se deja fuera.
- **El correo de despacho se envía una sola vez.** Si el comerciante corrige el
  número de seguimiento, el comprador no recibe el nuevo.
- **Un pedido con pago en curso se puede cancelar.** Si ese pago termina
  aprobado, el pedido queda cancelado y marcado para revisión, y el comerciante
  debe devolver el dinero. Es el comportamiento que ADR-0007 ya define.
