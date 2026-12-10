# Design

## Context

`order` y `payment` ya tienen los datos. Falta leerlos paginados y mostrarlos.
Modelo de página de listado en la base: `internal/feature/client/handler.go`
(`Index`) con `web/pages/Clients/Index.tsx` y los componentes de
`web/components/list-page`. Se copia la estructura, no el contenido.

## Goals / Non-Goals

**Goals:**
- Que el comerciante encuentre un pedido por número o correo en una búsqueda.
- Que un pedido por revisar no pase inadvertido.

**Non-Goals:**
- Cualquier escritura.
- Totales, gráficos o reportes.

## Decisions

### Lecturas nuevas

En `internal/feature/order/list.go`:

```go
type ListFilter struct {
	Livemode    bool
	Status      string // "" = todos
	NeedsReview bool   // true = solo marcados
	Query       string
	Page        int // desde 1
	PerPage     int // 25
}

type ListRow struct {
	ID            string
	Number        int64
	Status        string
	Total         amount.Minor
	CustomerName  string
	CustomerEmail string
	NeedsReview   bool
	CreatedAt     time.Time
}

func (s *Service) List(ctx context.Context, orgID string, f ListFilter) (rows []ListRow, total int, err error)
```

SQL: siempre `WHERE org_id = $1 AND livemode = $2`. Búsqueda: si `Query` son
solo dígitos, `number = $n`; si no, `customer_email ILIKE '%'||$n||'%' OR
customer_name ILIKE '%'||$n||'%'` escapando `%` y `_` de la entrada.
`ORDER BY created_at DESC, id DESC`.

En `internal/feature/payment`:

```go
type Event struct {
	Source, Kind, FromStatus, ToStatus, ProviderStatus string
	CreatedAt time.Time
}

type PaymentWithEvents struct {
	Payment
	Events []Event
}

// ListByOrder returns the attempts of an order, newest first, each with its
// events in chronological order.
func (s *Service) ListByOrder(ctx context.Context, orgID, orderID string) ([]PaymentWithEvents, error)
```

`payment_events.detail` **no** se envía al navegador en F1a.

Para evitar un ciclo de importación (`payment` importa `order`), el handler del
panel recibe los pagos por una interfaz local:

```go
// in package order
type PaymentLister interface {
	ListForPanel(ctx context.Context, orgID, orderID string) ([]PanelPayment, error)
}
```

`PanelPayment` es un struct plano definido en `order` (intento, pasarela,
estado, monto, fechas, motivo, referencia y eventos). `payment.Service`
implementa `ListForPanel` convirtiendo desde `ListByOrder`.

### Rutas

`order.RegisterRoutes(r, h)`, en el grupo con organización activa de
`router.go` (donde hoy está `client.RegisterRoutes`), con
`appmw.RequirePermission(order.PermView)`:

| Ruta | Handler | Página Inertia |
|---|---|---|
| `GET /orders` | `PanelHandler.Index` | `Orders/Index` |
| `GET /orders/{id}` | `PanelHandler.Show` | `Orders/Show` |

Parámetros de `Index`: `mode` (`live` por defecto, `test`), `status`, `review`
(`1`), `q` (recortado, máximo 100), `page`. Valores inválidos se ignoran, no
dan error.

`Show`: `order.GetByID(ctx, sc.OrgID, id)` → `ErrNotFound` → 404 con la página
de error de la base.

### Permiso

`order.view` (`Label: "Ver pedidos"`, `Group: "order"`, `GroupLabel: "Pedidos"`)
en `legacyAdminKeys` y `legacyMemberKeys`; `orderView` en `web/lib/permissions.ts`.

### Páginas

Props de `Orders/Index`:

```ts
type OrdersIndexProps = {
  orders: {
    id: string
    number: number
    status: 'pending_payment' | 'paid' | 'expired' | 'cancelled'
    total: number
    customerName: string
    customerEmail: string
    needsReview: boolean
    createdAt: string // ISO 8601
  }[]
  filters: { mode: 'live' | 'test'; status: string; review: boolean; q: string }
  pagination: { page: number; perPage: number; total: number }
}
```

Props de `Orders/Show`: el pedido completo en camelCase (mismos datos que el
esquema `Order` del contrato público, más `id`, `customer`, `address`,
`originHost`, `needsReview`, `reviewReason`) y `payments: PanelPayment[]`.

Textos en `web/lib/orders.ts` (con test):

| Clave | Texto |
|---|---|
| `pending_payment` | Pendiente de pago |
| `paid` | Pagado |
| `expired` | Vencido |
| `cancelled` | Cancelado |
| pago `created` | Iniciando |
| pago `pending` | Esperando pago |
| pago `paid` | Pagado |
| pago `failed` | Rechazado |
| pago `cancelled` | Anulado por el comprador |
| pago `expired` | Vencido |
| revisión `amount_mismatch` | La pasarela informó un monto distinto al del pedido. Revísalo en el panel de la pasarela antes de despachar. |
| revisión `duplicate_payment` | Este pedido recibió más de un pago. Revisa en el panel de la pasarela si corresponde devolver uno. |
| revisión `order_not_payable` | Se recibió un pago para un pedido que ya no se podía pagar. Revísalo antes de despachar. |

- Montos con `formatCLP` de `web/lib/clp.ts` (de `f1a-02`).
- Fechas con `web/lib/format-datetime.ts` de la base.
- Selector «Reales / De prueba» arriba del listado; en modo de prueba, una
  franja de aviso sobre la tabla y en el detalle.
- Ítem «Pedidos» en el menú lateral, primero entre los de comercio, visible con
  `order.view`. Mismo método que «Catálogo» en `f1a-02`.
- Migas de pan: `Pedidos` → `Pedido 12` en `web/lib/page-breadcrumbs.ts`.

### Archivos

- **Crea:** `internal/feature/order/{list.go,handler_panel.go,dto_panel.go,routes.go,permissions.go}`
  con sus `_test.go`, `internal/feature/payment/panel.go` y su test,
  `web/pages/Orders/{Index.tsx,Show.tsx}`, `web/lib/orders.ts`, `web/lib/orders.test.ts`.
- **Modifica:** `internal/feature/order/{repository.go,repository_postgres.go}`,
  `internal/feature/order/isolation_test.go`, `cmd/api/main.go`,
  `internal/platform/server/router.go`, `internal/platform/permission/legacy.go`,
  `web/lib/permissions.ts`, `web/lib/page-breadcrumbs.ts`, menú lateral.

## Risks / Trade-offs

- **`ILIKE '%…%'` no usa índice.** Con miles de pedidos por tienda alcanza; el
  filtro por `org_id` y `livemode` acota primero. Se revisa cuando una tienda
  supere las decenas de miles.
- **Sin acciones:** un pedido por revisar se resuelve fuera del sistema. Queda
  marcado para siempre hasta que exista la acción (F1b).
- **Datos personales visibles a `member`.** Es lo que el rol necesita para
  despachar. Una organización que no lo quiera puede crear un rol propio sin
  `order.view` con los roles de la base.
