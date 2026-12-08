# Design

## Context

Lee ADR-0007 antes que este documento: aquí están las firmas y los pasos; allá,
las razones.

Piezas que ya existen:

- `publicapi.Routes` tiene los campos `CreatePayment`, `PaymentReturn` y
  `GatewayHook`, con sus rutas ya definidas. Este change solo los llena.
- `order.Service` ofrece `GetByToken`, `GetByTokenAnyStore`, `GetForUpdate`,
  `MarkPaid` y `FlagForReview`.
- `publicapi.GatewayLister` espera una implementación.

## Goals / Non-Goals

**Goals:**
- Que agregar una pasarela real sea escribir un adaptador de dos métodos.
- Que ninguna combinación de notificaciones, retornos y tareas produzca un
  pedido pagado dos veces o un pago perdido.
- Probar todo sin red, con la pasarela simulada.

**Non-Goals:**
- Reembolsos, anulaciones, cobros parciales.
- Reintentar automáticamente la creación del cobro.

## Decisions

### Migración `330_payments.sql`

En `internal/feature/payment/migrations/330_payments.sql`. Esquema congelado:

```sql
CREATE TABLE IF NOT EXISTS payments (
    id              TEXT        PRIMARY KEY,
    org_id          TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    order_id        TEXT        NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    livemode        BOOLEAN     NOT NULL,
    attempt         INTEGER     NOT NULL CHECK (attempt >= 1),
    gateway         TEXT        NOT NULL,
    status          TEXT        NOT NULL
                    CHECK (status IN ('created', 'pending', 'paid', 'failed', 'cancelled', 'expired')),
    amount          BIGINT      NOT NULL CHECK (amount > 0),
    currency        TEXT        NOT NULL DEFAULT 'CLP' CHECK (currency = 'CLP'),
    provider_ref    TEXT,
    redirect_url    TEXT        NOT NULL DEFAULT '',
    return_url      TEXT        NOT NULL,
    failure_reason  TEXT        NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    last_checked_at TIMESTAMPTZ,
    paid_at         TIMESTAMPTZ,
    UNIQUE (order_id, attempt)
);

-- Un solo pago abierto por pedido (ADR-0007, regla 6).
CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_open
    ON payments(order_id) WHERE status IN ('created', 'pending');

CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_provider_ref
    ON payments(org_id, gateway, livemode, provider_ref) WHERE provider_ref IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_payments_to_check
    ON payments(last_checked_at NULLS FIRST) WHERE status IN ('created', 'pending');

CREATE INDEX IF NOT EXISTS idx_payments_order ON payments(org_id, order_id, attempt DESC);

CREATE TABLE IF NOT EXISTS payment_events (
    id              TEXT        PRIMARY KEY,
    org_id          TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    payment_id      TEXT        NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
    source          TEXT        NOT NULL CHECK (source IN ('create', 'webhook', 'return', 'job')),
    kind            TEXT        NOT NULL CHECK (kind IN ('created', 'transition', 'review')),
    from_status     TEXT        NOT NULL DEFAULT '',
    to_status       TEXT        NOT NULL DEFAULT '',
    provider_status TEXT        NOT NULL DEFAULT '',
    detail          JSONB       NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_payment_events_payment ON payment_events(payment_id, created_at);
```

`payments.id` es un UUID (`uuid.NewString()`): viaja en URLs públicas.

### Interfaz de pasarela (congelada)

`internal/feature/payment/gateway.go`:

```go
package payment

// ProviderStatus is what a gateway says about a charge.
type ProviderStatus string

const (
	ProviderPending   ProviderStatus = "pending"
	ProviderPaid      ProviderStatus = "paid"
	ProviderFailed    ProviderStatus = "failed"
	ProviderCancelled ProviderStatus = "cancelled"
	ProviderExpired   ProviderStatus = "expired"
)

// GatewayConfig is what an adapter needs to talk to the provider for one store and mode.
type GatewayConfig struct {
	OrgID       string
	Livemode    bool
	Credentials map[string]string // decrypted; never log it
}

type CreateInput struct {
	PaymentID     string
	OrderNumber   int64
	Amount        amount.Minor
	Currency      string // "CLP"
	Subject       string // "Pedido 12 - Poleras Ñuñoa"
	CustomerEmail string
	ReturnURL     string // browser comes back here (our return route)
	NotifyURL     string // provider notifies here (our hook route)
	ExpiresAt     time.Time
}

type CreateResult struct {
	ProviderRef string // provider's identifier of the charge; required
	RedirectURL string // where to send the buyer; required
}

type ProviderState struct {
	Status   ProviderStatus
	Amount   amount.Minor
	Currency string
	PaidAt   *time.Time
	Reason   string         // short, for failure_reason
	Detail   map[string]any // goes to payment_events.detail; no secrets, no card data
}

// Gateway is a payment provider adapter. It never touches the database and
// never decides order states.
type Gateway interface {
	ID() string    // "flow"; lowercase, used in URLs
	Label() string // "Flow"; shown to the buyer
	Create(ctx context.Context, cfg GatewayConfig, in CreateInput) (CreateResult, error)
	Fetch(ctx context.Context, cfg GatewayConfig, providerRef string) (ProviderState, error)
}

// ConfigSource says whether a store can use a gateway in a mode, and with what.
// cfg must be returned whenever credentials exist, even if enabled is false:
// Reconcile needs them to check charges created before the gateway was disabled.
type ConfigSource interface {
	GatewayConfig(ctx context.Context, orgID string, livemode bool) (cfg GatewayConfig, enabled bool, err error)
}

type Registration struct {
	Gateway Gateway
	Config  ConfigSource
}

// Registry holds the gateways in registration order.
type Registry struct{ /* … */ }

func NewRegistry() *Registry
func (r *Registry) Register(reg Registration) error // rejects duplicated or empty ids
func (r *Registry) Get(id string) (Registration, bool)

// EnabledGateways implements publicapi.GatewayLister.
func (r *Registry) EnabledGateways(ctx context.Context, orgID string, livemode bool) ([]publicapi.GatewayInfo, error)
```

### Modelo

```go
const (
	StatusCreated   = "created"
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
	StatusExpired   = "expired"

	TTL            = 30 * time.Minute // vida de un intento
	GatewayTimeout = 15 * time.Second // por llamada a la pasarela
	CreateGrace    = 60 * time.Second // un `created` más viejo se considera abandonado
	RecheckEvery   = 2 * time.Minute  // revisión periódica
	JobBatch       = 50
)

const (
	SourceCreate  = "create"
	SourceWebhook = "webhook"
	SourceReturn  = "return"
	SourceJob     = "job"
)

const (
	ReasonAmountMismatch   = "amount_mismatch"
	ReasonDuplicatePayment = "duplicate_payment"
	ReasonOrderNotPayable  = "order_not_payable"
	ReasonGatewayError     = "gateway_error"
	ReasonCreateAbandoned  = "create_abandoned"
)
```

`transitions.go` contiene **una** función pura con la tabla de ADR-0007:

```go
// next returns the status a payment in `current` moves to when the provider
// reports `observed` at time now, or "" when nothing changes.
func next(current string, observed ProviderStatus, expired bool) string
```

| `current` | `observed` | resultado |
|---|---|---|
| `pending` | `paid` | `paid` |
| `pending` | `failed` / `cancelled` / `expired` | el mismo nombre |
| `pending` | `pending`, y `expired == true` | `expired` |
| `pending` | `pending`, y `expired == false` | `""` |
| `failed`, `cancelled`, `expired` | `paid` | `paid` |
| `failed`, `cancelled`, `expired` | cualquier otro | `""` |
| `paid` | cualquiera | `""` |
| `created` | cualquiera | `""` (lo resuelve el flujo de creación) |

### Iniciar un pago

`payment.Service.Start(ctx, p publicapi.Principal, token string, in StartInput) (Payment, created bool, err error)`.

1. Validar `in`: `gateway` no vacío (≤ 40); `return_url` con `url.Parse`,
   esquema `http` o `https`, host no vacío, largo ≤ 2000. Fallo → `*ValidationError`.
2. `order.GetByToken(ctx, p.OrgID, p.Livemode, token)` → `order.ErrNotFound` → 404.
3. `registry.Get(in.Gateway)` y `Config.GatewayConfig(…)`; inexistente o
   `enabled == false` → `ErrGatewayUnavailable`.
4. `store.NormalizeHost(return_url)` + `store.HostAllowed(…)`; no → `ErrReturnURLNotAllowed`.
5. `o.Payable(now)` falso → `ErrOrderNotPayable`.
6. Buscar el pago abierto del pedido (`status IN ('created','pending')`):
   - no hay → paso 7;
   - `pending`, vencido → `Reconcile(ctx, id, SourceCreate)` y volver al paso 5;
   - `pending`, misma pasarela → devolverlo con `created = false` (HTTP 200);
   - `pending`, otra pasarela → `ErrPaymentInProgress`;
   - `created` con menos de `CreateGrace` → `ErrPaymentInProgress`;
   - `created` más viejo → marcarlo `failed` (`ReasonCreateAbandoned`) en una
     transacción con `FOR UPDATE`, registrar el evento, y seguir al paso 7.
7. **Transacción 1:** `INSERT` del pago en `created` con
   `attempt = COALESCE(MAX(attempt), 0) + 1`, `amount = o.Totals.Total`,
   `expires_at = now + TTL`, y su evento `created`. Si el `INSERT` viola
   `idx_payments_open` (otra petición ganó), volver al paso 6 **una** vez.
8. **Fuera de toda transacción:** `Gateway.Create` con un contexto de
   `GatewayTimeout`. URLs:
   - `ReturnURL = cfg.Auth.AppBaseURL + "/api/public/v1/orders/" + token + "/payments/" + id + "/return"`
   - `NotifyURL = cfg.Auth.AppBaseURL + "/api/hooks/" + gatewayID + "/" + id`
   - `Subject = fmt.Sprintf("Pedido %d - %s", o.Number, store.PublicName)`
9. **Transacción 2** (`SELECT … FOR UPDATE` del pago):
   - error de `Create`, o `ProviderRef`/`RedirectURL` vacíos → `failed` con
     `ReasonGatewayError`, evento, y devolver `ErrGatewayError`;
   - éxito → guardar `provider_ref`, `redirect_url`, `status = 'pending'`, evento.

El token del pedido solo existe en memoria durante esta llamada: no se guarda
(el pedido guarda su hash) y no se escribe en logs.

### Reconciliar

`payment.Service.Reconcile(ctx context.Context, paymentID, source string) error`.

1. Leer el pago **sin** bloqueo. Si está `paid` → terminar.
   Si está `created`: si `now < created_at + CreateGrace` → terminar; si no,
   transacción con `FOR UPDATE`, y si sigue `created` → `failed`
   (`ReasonCreateAbandoned`) + evento. Terminar.
2. `registry.Get(p.Gateway)` y `GatewayConfig(ctx, p.OrgID, p.Livemode)`.
   Se usa `cfg` aunque `enabled` sea falso.
3. **Fuera de toda transacción:** `Gateway.Fetch(ctx, cfg, p.ProviderRef)` con
   `GatewayTimeout`. Si falla: `UPDATE payments SET last_checked_at = now` y
   devolver el error (no hay transición).
4. **Transacción:**
   1. `SELECT … FROM payments WHERE id = $1 AND org_id = $2 FOR UPDATE`.
   2. `target := next(p.Status, state.Status, now >= p.ExpiresAt)`.
   3. `UPDATE … SET last_checked_at = now`. Si `target == ""` → `COMMIT`, terminar.
   4. Aplicar `target` (`failure_reason = state.Reason` si no es `paid`;
      `paid_at` si es `paid`) y registrar el evento `transition`.
   5. Si `target == paid`:
      - `o := order.GetForUpdate(ctx, tx, p.OrgID, p.OrderID)`;
      - motivo de revisión: `amount_mismatch` si `state.Amount != p.Amount`,
        `state.Currency != p.Currency` o `p.Amount != o.Totals.Total`;
        `duplicate_payment` si `o.Status == paid`; `order_not_payable` si
        `o.Status == cancelled`;
      - con motivo → `order.FlagForReview(ctx, tx, …, motivo)` + evento `review`;
      - sin motivo → `order.MarkPaid(ctx, tx, …, now)` y luego cada `PaidHook` en
        orden de registro. Un error de un hook se devuelve y **revierte todo**.
   6. `COMMIT`.

Orden de bloqueo: siempre primero el pago, después el pedido.

```go
// PaidHook runs inside the transaction that marks an order as paid.
// It must only write to the database through tx (for example, outbox.Enqueue).
type PaidHook func(ctx context.Context, tx *sql.Tx, o order.Order, p Payment) error

func (s *Service) OnPaid(h PaidHook)
```

`f1a-06-correos` registra aquí el encolado de correos.

### Rutas

`internal/feature/payment/handler_public.go`, tipo `PublicHandler`:

| Campo de `publicapi.Routes` | Método | Qué hace |
|---|---|---|
| `CreatePayment` | `Start` | Cuerpo JSON ≤ 8 KiB, `DisallowUnknownFields`. 201 si `created`, 200 si no |
| `PaymentReturn` | `Return` | Ver abajo |
| `GatewayHook` | `Hook` | Ver abajo |

Errores de `Start`:

| Error | Respuesta |
|---|---|
| `*ValidationError` o cuerpo ilegible | 422 `validation_failed` |
| `order.ErrNotFound` | 404 `not_found` |
| `ErrGatewayUnavailable` | 422 `gateway_unavailable` |
| `ErrReturnURLNotAllowed` | 422 `return_url_not_allowed` |
| `ErrOrderNotPayable` | 409 `order_not_payable` |
| `ErrPaymentInProgress` | 409 `payment_in_progress` |
| `ErrGatewayError` | 502 `gateway_error` |

`Return` (GET y POST, sin clave publicable):

1. `order.GetByTokenAnyStore(ctx, token)` → 404 si no existe.
2. Pago por `id` **y** `org_id = o.OrgID` **y** `order_id = o.ID` → 404 si no existe.
3. `Reconcile(ctx, id, SourceReturn)`; el error solo se registra con `slog`.
4. 303 a `p.ReturnURL` con el parámetro `opencarrito_order=<token>` agregado
   con `url.Parse` + `Query().Set` (conserva los parámetros existentes).
   Cabeceras `Cache-Control: no-store` y `Referrer-Policy: no-referrer`.

El cuerpo del POST no se lee.

`Hook` (sin clave):

1. `chi.URLParam` de `gateway` y `payment_id`. Pago por `id` y `gateway` → 404
   si no existe. Es la única lectura de pagos sin `org_id`: el id es un UUID que
   solo conocen el servidor y la pasarela. Comentarlo en el código.
2. `Reconcile(ctx, id, SourceWebhook)`; el error solo se registra.
3. 200 `{"received": true}`.

El cuerpo no se lee.

### Tarea periódica

`jobs.Job{Name: "payment.reconcile", Interval: time.Minute, Timeout: 4 * time.Minute, RunRows: …}`:

```sql
SELECT id FROM payments
WHERE status IN ('created', 'pending')
  AND (last_checked_at IS NULL OR last_checked_at <= $1)   -- now - RecheckEvery
  AND created_at <= $2                                      -- now - CreateGrace
ORDER BY last_checked_at NULLS FIRST
LIMIT 50
```

y llama a `Reconcile(ctx, id, SourceJob)` uno por uno. Un error se registra y
se sigue con el siguiente. Esta consulta no filtra por `org_id` (mantenimiento
del sistema); comentarlo.

### Cambios en `order`

- `repository_postgres.go`, consulta de `ExpireDue`: agregar
  `AND NOT EXISTS (SELECT 1 FROM payments p WHERE p.order_id = orders.id AND p.status IN ('created', 'pending'))`.
- `handler_public.go`: interfaz local

  ```go
  type PaymentStatusSource interface {
  	LastStatus(ctx context.Context, orgID, orderID string) (status string, ok bool, err error)
  }
  func (h *PublicHandler) SetPaymentStatusSource(s PaymentStatusSource)
  ```

  `toOrderDTO` recibe el estado y llena `last_payment_status` cuando `ok`.
  `payment.Service` implementa `LastStatus` (el pago de mayor `attempt`).

### Pasarela simulada

`internal/feature/payment/gateway/fake/`:

```go
package fake

const ID = "fake"

type Gateway struct{ /* mutex + map[ref]*charge */ }

func New(appBaseURL string) *Gateway

// payment.Gateway
func (g *Gateway) ID() string    // "fake"
func (g *Gateway) Label() string // "Pago de prueba"
func (g *Gateway) Create(…) (payment.CreateResult, error)
func (g *Gateway) Fetch(…) (payment.ProviderState, error)

// payment.ConfigSource: enabled only when livemode == false.
func (g *Gateway) GatewayConfig(ctx context.Context, orgID string, livemode bool) (payment.GatewayConfig, bool, error)

// Test helpers.
func (g *Gateway) SetState(ref string, st payment.ProviderState)
func (g *Gateway) FailNextCreate(err error)
func (g *Gateway) FailFetch(err error) // nil restores
func (g *Gateway) CreateCalls() int
func (g *Gateway) BlockFetch() (release func()) // Fetch waits until release is called

// Mount registers the simulator page under /api/dev/fake-gateway.
func (g *Gateway) Mount(r chi.Router)
```

- `Create`: `ProviderRef = in.PaymentID`; `RedirectURL = appBaseURL + "/api/dev/fake-gateway/" + ref`;
  guarda monto, moneda, número de pedido y `ReturnURL`, en estado `pending`.
- `GET /api/dev/fake-gateway/{ref}`: página HTML con `html/template` (sin
  JavaScript): «Pago de prueba», número de pedido, monto con `amount.Format`, y
  un formulario con tres botones `name="result"`: `approve`, `reject`, `cancel`.
- `POST /api/dev/fake-gateway/{ref}`: fija el estado (`paid` con el monto del
  cobro, `failed`, `cancelled`) y responde 303 a `ReturnURL`.
- El estado vive en memoria del proceso. Se pierde al reiniciar: es aceptable
  para desarrollo y CI.
- La ruta está bajo `/api/` a propósito (regla 9 de `AGENTS.md`).

Registro en `cmd/api/main.go`, **solo** si `!cfg.IsProduction()`:

```go
if !cfg.IsProduction() {
	fakeGW := fake.New(cfg.Auth.AppBaseURL)
	_ = registry.Register(payment.Registration{Gateway: fakeGW, Config: fakeGW})
	paymentFeature.Fake = fakeGW
}
```

y en `router.go`: `if features.Payment != nil && features.Payment.Fake != nil { features.Payment.Fake.Mount(r) }`.

### Conexión en `cmd/api/main.go`

```go
publicAPIFeature.Gateways = registry
publicAPIFeature.Routes.CreatePayment = paymentFeature.Public.Start
publicAPIFeature.Routes.PaymentReturn = paymentFeature.Public.Return
publicAPIFeature.Routes.GatewayHook = paymentFeature.Public.Hook
orderFeature.Public.SetPaymentStatusSource(paymentFeature.Service)
// y paymentFeature.Jobs() en scheduler.RegisterAll
```

### Archivos

- **Crea:** `internal/feature/payment/{payment.go,gateway.go,registry.go,model.go,errors.go,transitions.go,repository.go,repository_postgres.go,service_start.go,service_reconcile.go,request.go,dto.go,handler_public.go,jobs.go}`
  con sus `_test.go`, `isolation_test.go`, `concurrency_test.go`,
  `migrations/330_payments.sql`,
  `internal/feature/payment/gateway/fake/{fake.go,page.go,fake_test.go}`.
- **Modifica:** `internal/feature/order/{repository_postgres.go,handler_public.go,dto.go}`
  y sus tests, `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/catalog.go` y su golden.
- **No modifica:** `docs/contracts/`, `internal/feature/publicapi/routes.go`.

## Risks / Trade-offs

- **Cobro huérfano:** si el proceso muere entre `Gateway.Create` y la
  transacción 2, existe un cobro en la pasarela que el comprador nunca vio. Sin
  `redirect_url` no puede pagarlo. El pago local termina `failed`.
- **Cambiar de pasarela** con un pago `pending` exige esperar su vencimiento
  (30 minutos). Con una sola pasarela real en F1a no afecta.
- **La notificación responde 200 aunque la consulta falle.** La pasarela no
  reintenta, pero la tarea periódica revisa el pago en 2 minutos.
- **Un hook que falla siempre** deja el pago en `pending` hasta que vence, y el
  dinero cobrado sin registrar. Se detecta en logs; los hooks deben limitarse a
  encolar en el outbox, que no falla por causas externas.
- **Estado de `fake` en memoria:** con varias réplicas no funciona. Solo se usa
  con un proceso.
