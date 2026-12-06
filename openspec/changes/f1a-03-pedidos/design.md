# Design

## Context

`publicapi` (de `f1a-01`) ya resuelve la clave, el origen y CORS, y deja un
`publicapi.Principal` en el contexto. Este change entrega dos handlers
(`Routes.CreateOrder`, `Routes.GetOrder`) y la feature `order`.

El contrato de entrada y salida es `docs/contracts/public-api.openapi.yaml`
(operaciones `createOrder` y `getOrder`). Los nombres de campos JSON se copian
de ahí, no de este documento.

## Goals / Non-Goals

**Goals:**
- Cálculo de totales en un paquete puro, probado con tablas.
- Creación atómica: o existe el pedido completo con su número, o no existe nada.
- Dejar listas las funciones que el núcleo de pagos necesita.

**Non-Goals:**
- Reservar inventario.
- Reutilizar un pedido pendiente anterior del mismo comprador.

## Decisions

### Migración `320_orders.sql`

En `internal/feature/order/migrations/320_orders.sql`. Esquema congelado:

```sql
CREATE TABLE IF NOT EXISTS order_counters (
    org_id      TEXT    NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    livemode    BOOLEAN NOT NULL,
    last_number BIGINT  NOT NULL,
    PRIMARY KEY (org_id, livemode)
);

CREATE TABLE IF NOT EXISTS orders (
    id               TEXT        PRIMARY KEY,
    org_id           TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    livemode         BOOLEAN     NOT NULL,
    number           BIGINT      NOT NULL,
    token_hash       TEXT        NOT NULL UNIQUE,
    status           TEXT        NOT NULL
                     CHECK (status IN ('pending_payment', 'paid', 'expired', 'cancelled')),
    currency         TEXT        NOT NULL DEFAULT 'CLP' CHECK (currency = 'CLP'),
    subtotal         BIGINT      NOT NULL CHECK (subtotal >= 0),
    shipping_total   BIGINT      NOT NULL CHECK (shipping_total >= 0),
    total            BIGINT      NOT NULL CHECK (total = subtotal + shipping_total),
    tax_included     BIGINT      NOT NULL CHECK (tax_included >= 0),
    customer_email   TEXT        NOT NULL,
    customer_name    TEXT        NOT NULL,
    customer_phone   TEXT        NOT NULL DEFAULT '',
    customer_rut     TEXT        NOT NULL DEFAULT '',
    shipping_method  TEXT        NOT NULL CHECK (shipping_method IN ('delivery', 'pickup')),
    shipping_address JSONB,
    origin_host      TEXT        NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL,
    expires_at       TIMESTAMPTZ NOT NULL,
    paid_at          TIMESTAMPTZ,
    needs_review     BOOLEAN     NOT NULL DEFAULT FALSE,
    review_reason    TEXT        NOT NULL DEFAULT '',
    UNIQUE (org_id, livemode, number)
);

CREATE INDEX IF NOT EXISTS idx_orders_org_created ON orders(org_id, livemode, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_expiring ON orders(expires_at) WHERE status = 'pending_payment';

CREATE TABLE IF NOT EXISTS order_items (
    id         TEXT    PRIMARY KEY,
    org_id     TEXT    NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    order_id   TEXT    NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    product_id TEXT    NOT NULL,
    name       TEXT    NOT NULL,
    unit_price BIGINT  NOT NULL CHECK (unit_price >= 0),
    quantity   INTEGER NOT NULL CHECK (quantity BETWEEN 1 AND 999),
    total      BIGINT  NOT NULL CHECK (total = unit_price * quantity),
    url        TEXT    NOT NULL DEFAULT '',
    image_url  TEXT    NOT NULL DEFAULT '',
    UNIQUE (order_id, position)
);
```

`shipping_address` guarda `{"line1","line2","comuna","region"}` o `NULL` con retiro.

### Cálculo: `internal/feature/order/pricing`

Paquete sin base de datos ni HTTP.

```go
package pricing

type Line struct {
	ProductID string
	Quantity  int
}

type PricedLine struct {
	ProductID string
	Name      string
	UnitPrice amount.Minor
	Quantity  int
	Total     amount.Minor
	URL       string
	ImageURL  string
}

type Totals struct {
	Subtotal      amount.Minor
	ShippingTotal amount.Minor
	Total         amount.Minor
	TaxIncluded   amount.Minor
}

type ItemProblem struct {
	ID          string
	Code        string // "not_found" | "duplicated" | "max_quantity_exceeded"
	MaxQuantity int    // only with max_quantity_exceeded
}

// CheckCart validates lines against the products found in the catalog.
// It returns the priced lines, or the list of problems in cart order.
func CheckCart(lines []Line, products map[string]catalog.Product) ([]PricedLine, []ItemProblem)

// Total computes the totals. shipping is the store's flat cost for delivery, 0 for pickup.
// It returns amount.ErrOutOfRange when a sum exceeds amount.Max.
func Total(lines []PricedLine, shipping amount.Minor) (Totals, error)
```

Reglas de `CheckCart`:

- Un id repetido produce **un** problema `duplicated`, en la posición de su
  primera aparición, y no se evalúa nada más para ese id.
- `not_found` si el id no está en el mapa (`catalog.FindActive` ya excluye archivados).
- `max_quantity_exceeded` si el producto tiene `MaxQuantity` y la cantidad lo supera.
- Si hay algún problema, las líneas devueltas son `nil`.

`Total`: `Subtotal = Σ línea`, `Total = Subtotal + shipping`,
`TaxIncluded` = el IVA de `amount.VATIncluded(Total)`. Solo usa `amount`.

### `internal/feature/order` — interfaz para otras features

```go
package order

const (
	StatusPendingPayment = "pending_payment"
	StatusPaid           = "paid"
	StatusExpired        = "expired"
	StatusCancelled      = "cancelled"

	// TTL is how long an unpaid order can be paid.
	TTL = 2 * time.Hour
)

var (
	ErrNotFound   = errors.New("order: not found")
	ErrNotPayable = errors.New("order: not payable")
)

type Order struct {
	ID, OrgID      string
	Livemode       bool
	Number         int64
	Status         string
	Currency       string
	Totals         pricing.Totals
	Customer       Customer // Email, Name, Phone, RUT
	ShippingMethod string
	Address        *Address // Line1, Line2, Comuna, Region
	OriginHost     string
	Items          []pricing.PricedLine
	CreatedAt, UpdatedAt, ExpiresAt time.Time
	PaidAt         *time.Time
	NeedsReview    bool
	ReviewReason   string
}

// Payable reports whether a payment may be started now.
func (o Order) Payable(now time.Time) bool // pending_payment && now < ExpiresAt

// GetByToken finds an order by its public token within a store and mode.
func (s *Service) GetByToken(ctx context.Context, orgID string, livemode bool, token string) (Order, error)

// GetByTokenAnyStore finds an order by its token alone. ONLY for the gateway
// return route, where the browser arrives without a publishable key and the
// token is the credential.
func (s *Service) GetByTokenAnyStore(ctx context.Context, token string) (Order, error)

// GetByID is for the panel and for payments. It always filters by org.
func (s *Service) GetByID(ctx context.Context, orgID, id string) (Order, error)

// GetForUpdate reads the order inside tx with SELECT … FOR UPDATE (without items).
func (s *Service) GetForUpdate(ctx context.Context, tx *sql.Tx, orgID, id string) (Order, error)

// MarkPaid moves the order to paid inside the caller's transaction.
// It is the ONLY code that sets status = 'paid'. Allowed from pending_payment
// and expired; otherwise it returns ErrNotPayable and changes nothing.
func (s *Service) MarkPaid(ctx context.Context, tx *sql.Tx, orgID, id string, paidAt time.Time) error

// FlagForReview marks the order as needing a human, inside the caller's
// transaction. It never changes status. reason is a short code.
func (s *Service) FlagForReview(ctx context.Context, tx *sql.Tx, orgID, id, reason string) error

// ExpireDue expires unpaid orders whose expires_at has passed. Returns how many.
func (s *Service) ExpireDue(ctx context.Context, now time.Time) (int64, error)

// Jobs returns the periodic jobs of this feature.
func (f *Feature) Jobs() []jobs.Job
```

Estas firmas quedan congeladas: las usan `f1a-04`, `f1a-06` y `f1a-07`.

`MarkPaid` es un solo `UPDATE orders SET status = 'paid', paid_at = $3, updated_at = $3
WHERE id = $1 AND org_id = $2 AND status IN ('pending_payment', 'expired')`; si
no afecta exactamente una fila devuelve `ErrNotPayable`.

`ExpireDue` es un solo `UPDATE orders SET status = 'expired', updated_at = $1
WHERE status = 'pending_payment' AND expires_at <= $1`.

Solo dos consultas de esta feature no llevan `org_id`, y cada una lleva un
comentario que lo explica: `ExpireDue` (mantenimiento de todo el sistema, no
devuelve datos de ninguna tienda) y `GetByTokenAnyStore` (filtra por el hash de
un secreto de 256 bits, que es único en toda la tabla).

`NeedsReview` y `ReviewReason` **no** se exponen en la API pública. Los usan el
núcleo de pagos (`f1a-04`) y el panel (`f1a-07`).

Job: `jobs.Job{Name: "order.expire", Interval: time.Minute, RunRows: …}`,
registrado en `cmd/api/main.go` junto a los demás (`scheduler.RegisterAll`).

### Token

`internal/feature/order/token.go`:

```go
// NewToken returns a random token (43 base64url chars) and its SHA-256 in hex.
func NewToken() (token, hash string, err error)

// HashToken returns the hex SHA-256 of a token, or false when the token does
// not have the expected shape (43 chars, base64url alphabet).
func HashToken(token string) (hash string, ok bool)
```

`crypto/rand` (32 bytes) + `base64.RawURLEncoding` + `sha256` + `hex`.
`GetByToken` con `ok == false` devuelve `ErrNotFound` sin consultar la base.

### Crear el pedido

`order.Service.Create(ctx, p publicapi.Principal, in CreateInput) (Order, token string, err error)`.
Pasos, en este orden (requisito «Orden de las validaciones»):

1. `in` ya viene validado en formato por el handler (ver abajo).
2. `store.Get(ctx, p.OrgID)`. Método no habilitado → `ErrShippingUnavailable`.
3. `catalog.FindActive(ctx, p.OrgID, ids)` y `pricing.CheckCart`. Problemas → `*CartError`.
4. `pricing.Total`. `amount.ErrOutOfRange` → `*ValidationError` sobre `items`.
5. Total distinto de `in.ExpectedTotal` → `*TotalChangedError` con líneas y totales.
6. Transacción:
   - número: `INSERT INTO order_counters (org_id, livemode, last_number) VALUES ($1, $2, 1)
     ON CONFLICT (org_id, livemode) DO UPDATE SET last_number = order_counters.last_number + 1
     RETURNING last_number`;
   - `INSERT` del pedido con `status = 'pending_payment'`,
     `expires_at = now + TTL`, `origin_host = p.OriginHost`;
   - `INSERT` de las líneas con `position` desde 0.

Los pasos 2 a 5 no escriben nada: un `total_changed` no consume número.

### Handlers públicos

`internal/feature/order/handler_public.go`, tipo `PublicHandler` con `Create` y
`Get`. En `cmd/api/main.go`:

```go
publicAPIFeature.Routes.CreateOrder = orderFeature.Public.Create
publicAPIFeature.Routes.GetOrder = orderFeature.Public.Get
```

`Create`:

- `http.MaxBytesReader` de 64 KiB; `json.Decoder` con `DisallowUnknownFields()`.
  Cualquier fallo de lectura o de forma → 422 `validation_failed` con mensaje
  «El cuerpo no es un pedido válido.» (el contrato no define 400).
- Validación de formato (`request.go`), acumulando todos los errores en un mapa
  `ruta → mensaje en español`:
  - `items`: 1 a 100; `items[i].id`: 1 a 100 caracteres; `items[i].quantity`: 1 a 999.
  - `customer.email`: `strings.TrimSpace` + minúsculas, ≤ 254, `mail.ParseAddress`
    y que la dirección resultante sea igual a la entrada normalizada.
  - `customer.name`: recortado, 1 a 120.
  - `customer.phone`: opcional; se quitan los espacios; debe cumplir `^\+?[0-9]{8,15}$`.
  - `customer.rut`: opcional; `rut.Normalize`.
  - `shipping.method`: `delivery` o `pickup`.
  - `shipping.address`: obligatoria con `delivery`; `line1` 1 a 200, `line2` ≤ 200,
    `comuna` 1 a 80, `region` con `regioncl.Valid`. Con `pickup` se ignora y no se guarda.
  - `expected_total`: entero entre 0 y `amount.Max`.
- Traducción de errores del servicio a HTTP:

  | Error | Respuesta |
  |---|---|
  | `*ValidationError` | 422 `validation_failed` + `fields` (`httpx.WriteAPIValidationError`) |
  | `ErrShippingUnavailable` | 422 `shipping_method_unavailable` |
  | `*CartError` | 422 `cart_invalid` + `items` |
  | `*TotalChangedError` | 409 `total_changed` + `preview` |
  | otro | `httpx.WriteAPIInternalError` |

  `cart_invalid` y `total_changed` llevan campos extra dentro de `error`
  (`items`, `preview`) que `httpx.APIErrorBody` no tiene. Escribe esas dos
  respuestas con un struct propio en `dto.go` que repita `code`, `message` y
  `request_id` y agregue el campo extra. No modifiques `httpx`.

`Get`: `chi.URLParam(r, "token")` → `GetByToken`; `ErrNotFound` →
`httpx.WriteAPINotFound`. Cabecera `Cache-Control: no-store` en ambas respuestas.

DTO de salida (`dto.go`): una función `toOrderDTO(o Order) orderDTO` con los
campos exactos del esquema `Order`; `paid_at` se omite si es `nil`;
`last_payment_status` no se envía en este change (lo agrega `f1a-04`).
`createdOrderDTO` incrusta `orderDTO` y agrega `token`.

### Límite de creación

Ya existe: `publicapi.Mount` (de `f1a-01`) aplica a `Routes.CreateOrder` un
segundo límite por IP con `cfg.PublicOrderRateLimitPerMin`. Este change solo
agrega el test con el handler real.

### El token fuera de los logs

Paquete nuevo `internal/platform/redact`:

```go
// Path hides credentials that travel in URL paths before they are logged.
func Path(path string) string
```

Aplica `publiclink.RedactPath` (lo que ya hace la base) y además reemplaza por
`[token]` el segmento que sigue a `/api/public/v1/orders/`.
`internal/platform/middleware/logger.go` y `metrics.go` pasan a llamar a
`redact.Path` donde hoy llaman a `publiclink.RedactPath`.

### Archivos

- **Crea:** `internal/feature/order/pricing/{pricing.go,pricing_test.go}`,
  `internal/feature/order/{order.go,model.go,errors.go,token.go,repository.go,repository_postgres.go,service.go,request.go,dto.go,handler_public.go,jobs.go}`
  con sus `_test.go`, `isolation_test.go`, `migrations/320_orders.sql`,
  `internal/platform/redact/{redact.go,redact_test.go}`.
- **Modifica:** `internal/platform/middleware/{logger.go,metrics.go}`,
  `cmd/api/main.go`, `internal/platform/migrateall/catalog.go` y su golden.
- **No modifica:** `docs/contracts/`, `internal/feature/publicapi/routes.go`.

## Risks / Trade-offs

- **Pedidos basura:** cualquiera con la clave publicable puede crear pedidos
  pendientes. Mitigación: límite por IP, validación de origen y vencimiento a
  las 2 horas. No se envía ningún correo hasta que hay pago.
- **El contador serializa la creación por tienda y modo.** Es una fila
  bloqueada durante una transacción corta; alcanza de sobra para F1a.
- **Números con huecos:** no hay, salvo caída del proceso entre el contador y
  el `COMMIT`, que revierte ambos.
- **Sin reserva de inventario:** dos compradores pueden pagar la última unidad.
  El inventario no existe en F1a.
