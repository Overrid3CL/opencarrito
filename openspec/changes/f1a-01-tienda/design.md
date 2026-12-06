# Design

## Context

Dos features nuevas:

- `internal/feature/store`: datos de la tienda, dominios y claves. La usa el
  panel y la consultan las demás features de comercio.
- `internal/feature/publicapi`: todo lo común de `/api/public/v1` y
  `/api/hooks`. Es **el único lugar** donde se escriben las rutas de la API
  pública. Los changes siguientes solo le entregan handlers.

Modelo para copiar la estructura de archivos de una feature con página de
configuración: `internal/feature/apikey/` (ya existe en la base).

## Goals / Non-Goals

**Goals:**
- Que un change posterior agregue un endpoint público llenando un campo, sin
  tocar middlewares ni rutas.
- Reglas de origen y CORS probadas una sola vez.

**Non-Goals:**
- Caché de claves (una consulta indexada por petición alcanza en F1a).
- Verificar que el comerciante es dueño del dominio.

## Decisions

### Migración `300_stores.sql`

En `internal/feature/store/migrations/300_stores.sql`. Esquema congelado:

```sql
CREATE TABLE IF NOT EXISTS stores (
    org_id              TEXT        PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    public_name         TEXT        NOT NULL,
    notification_email  TEXT        NOT NULL DEFAULT '',
    currency            TEXT        NOT NULL DEFAULT 'CLP' CHECK (currency = 'CLP'),
    delivery_enabled    BOOLEAN     NOT NULL DEFAULT TRUE,
    shipping_flat_cost  BIGINT      NOT NULL DEFAULT 0
                        CHECK (shipping_flat_cost BETWEEN 0 AND 999999999999),
    pickup_enabled      BOOLEAN     NOT NULL DEFAULT FALSE,
    pickup_instructions TEXT        NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL,
    updated_at          TIMESTAMPTZ NOT NULL,
    CHECK (delivery_enabled OR pickup_enabled)
);

CREATE TABLE IF NOT EXISTS store_domains (
    id         TEXT        PRIMARY KEY,
    org_id     TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    host       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (org_id, host)
);

CREATE TABLE IF NOT EXISTS store_publishable_keys (
    id         TEXT        PRIMARY KEY,
    org_id     TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    livemode   BOOLEAN     NOT NULL,
    key        TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_store_publishable_keys_active
    ON store_publishable_keys(org_id, livemode) WHERE revoked_at IS NULL;
```

Los ids son `uuid.NewString()`, como en `apikey`. La clave publicable se guarda
en claro: no es un secreto (ADR-0009).

### `internal/feature/store` — interfaz para otras features

```go
package store

const PermManage = "store.manage"

var (
	ErrNotFound      = errors.New("store: not found")
	ErrInvalidKey    = errors.New("store: invalid publishable key")
	ErrDomainExists  = errors.New("store: domain already exists")
	ErrTooManyDomains = errors.New("store: too many domains")
	ErrInvalidHost   = errors.New("store: invalid host")
)

type Store struct {
	OrgID              string
	PublicName         string
	NotificationEmail  string
	Currency           string // always "CLP"
	DeliveryEnabled    bool
	ShippingFlatCost   amount.Minor
	PickupEnabled      bool
	PickupInstructions string
	CreatedAt, UpdatedAt time.Time
}

type KeyInfo struct {
	OrgID    string
	Livemode bool
}

// Get returns the store of an organization, or ErrNotFound.
func (s *Service) Get(ctx context.Context, orgID string) (Store, error)

// ResolveKey maps an active publishable key to its store and mode.
// Unknown, malformed or revoked keys return ErrInvalidKey.
func (s *Service) ResolveKey(ctx context.Context, key string) (KeyInfo, error)

// HostAllowed reports whether host (already normalized) may use the store.
// With livemode == false, "localhost" and "127.0.0.1" are always allowed.
func (s *Service) HostAllowed(ctx context.Context, orgID, host string, livemode bool) (bool, error)

// NormalizeHost turns user input or an Origin/URL into a bare host:
// lowercase, without scheme, userinfo, port, path, or leading "www.".
// Returns ErrInvalidHost when the result is not a hostname.
func NormalizeHost(raw string) (string, error)
```

Estas firmas quedan congeladas: las usan `f1a-03` y `f1a-04`.

Además, para el panel: `Ensure(ctx, sc scope.Scope) (Store, error)`,
`Update(ctx, sc, UpdateInput) (Store, error)`, `ListDomains`, `AddDomain`,
`RemoveDomain(ctx, sc, id)`, `ActiveKeys(ctx, orgID) (test, live string, err)`,
`RotateKey(ctx, sc, livemode bool) (string, error)`.

Reglas:

- `Ensure` crea en **una transacción**: la fila de `stores` con
  `INSERT … SELECT id, name, … FROM organizations WHERE id = $1 ON CONFLICT (org_id) DO NOTHING`,
  y las dos claves si no hay activas. Es idempotente.
- `RotateKey` en una transacción: `UPDATE … SET revoked_at = now WHERE org_id AND livemode AND revoked_at IS NULL`
  y luego `INSERT` de la nueva.
- `NormalizeHost`: quitar espacios; si no contiene `://`, anteponer `https://`;
  `url.Parse`; tomar `Hostname()`; minúsculas; quitar un `www.` inicial. Válido
  si mide entre 1 y 253, cada etiqueta cumple `^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`
  y tiene al menos un punto, o si es exactamente `localhost`, o si
  `net.ParseIP` lo acepta.
- Generación de clave: 24 caracteres del alfabeto `A-Za-z0-9` con `crypto/rand`,
  eligiendo cada carácter por rechazo (descartar bytes ≥ 248) para no sesgar.
- `ResolveKey` valida primero el formato con la expresión del spec y solo
  entonces consulta la base.
- Toda consulta lleva `org_id` en el `WHERE` (regla 8 de `AGENTS.md`).
- `Update`, `AddDomain`, `RemoveDomain` y `RotateKey` registran auditoría con
  `audit.Recorder`, igual que `apikey.Service.Create`. Acciones:
  `store.updated`, `store.domain_added`, `store.domain_removed`,
  `store.key_rotated`. El valor de la clave no se escribe en la auditoría.

### Rutas del panel

`store.RegisterSettingsRoutes(r, h, resolver, secret, secure)`, con la misma
forma que `apikey.RegisterSettingsRoutes` y los mismos middlewares
(`RequireOrgMember` + `RequirePermission(PermManage)`):

| Método y ruta | Handler | Efecto |
|---|---|---|
| `GET /settings/store` | `Show` | `Ensure` y renderiza `Settings/Store` |
| `POST /settings/store` | `Update` | Guarda datos y métodos de entrega |
| `POST /settings/store/domains` | `AddDomain` | Campo `host` |
| `POST /settings/store/domains/{id}/delete` | `RemoveDomain` | 404 si no es de la organización |
| `POST /settings/store/keys/{mode}/rotate` | `RotateKey` | `mode` es `test` o `live`; otro valor → 404 |

Los formularios se leen con `httpx.EnsureForm` + `r.PostFormValue` y los
errores se devuelven con `inertia.ValidationError`, como en `apikey/handler.go`.

Props de la página `Settings/Store`:

```ts
type StorePageProps = {
  store: {
    publicName: string
    notificationEmail: string
    deliveryEnabled: boolean
    shippingFlatCost: number
    pickupEnabled: boolean
    pickupInstructions: string
  }
  domains: { id: string; host: string }[]
  keys: { test: string; live: string }
  apiUrl: string      // cfg.Auth.AppBaseURL
  widgetUrl: string   // apiUrl + "/static/widget/opencarrito.js"
}
```

La página tiene cuatro secciones: **Datos**, **Entrega**, **Dominios** y
**Instalación**. Instalación muestra las dos claves, un botón «Rotar» con
confirmación para cada una y el fragmento para copiar:

```html
<script>
  window.OpencarritoSettings = { publicKey: "pk_test_…", apiUrl: "https://…" };
</script>
<script async src="https://…/static/widget/opencarrito.js"></script>
```

Componentes: los de `web/components/ui` y `form-section.tsx` que ya usa
`web/pages/Settings/General.tsx`.

### Permiso

`internal/feature/store/permissions.go` registra `store.manage`
(`Label: "Configurar la tienda"`, `Group: "store"`, `GroupLabel: "Tienda"`).
Se agrega a `legacyAdminKeys` en `internal/platform/permission/legacy.go`, a
`PERM` en `web/lib/permissions.ts` (`storeManage`) y una sección en
`web/lib/settings-nav.ts` (`code: 'store'`, `title: 'Tienda'`,
`url: '/settings/store'`, `menuGroup: 'workspace'`,
`permissions: [PERM.storeManage]`).

### `internal/feature/publicapi`

```go
package publicapi

const (
	Prefix      = "/api/public/v1"
	HooksPrefix = "/api/hooks"
	KeyHeader   = "X-Opencarrito-Key"
)

// Principal is who a public request acts for.
type Principal struct {
	OrgID      string
	Livemode   bool
	OriginHost string // normalized; empty when the request had no Origin
}

func PrincipalFrom(ctx context.Context) (Principal, bool)

// Routes holds the handlers of the public surface. A nil handler is not
// mounted. Paths are fixed in Mount; features only provide handlers.
type Routes struct {
	Config        http.HandlerFunc // GET  {Prefix}/config
	CreateOrder   http.HandlerFunc // POST {Prefix}/orders
	GetOrder      http.HandlerFunc // GET  {Prefix}/orders/{token}
	CreatePayment http.HandlerFunc // POST {Prefix}/orders/{token}/payments
	PaymentReturn http.HandlerFunc // GET and POST {Prefix}/orders/{token}/payments/{payment_id}/return — no key
	GatewayHook   http.HandlerFunc // POST {HooksPrefix}/{gateway}/{payment_id} — no key
}

// GatewayInfo is one entry of Config.gateways.
type GatewayInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// GatewayLister tells which gateways a store can charge with in a mode.
// f1a-04-pagos provides the implementation; nil means "none".
type GatewayLister interface {
	EnabledGateways(ctx context.Context, orgID string, livemode bool) ([]GatewayInfo, error)
}

type Feature struct {
	Routes   Routes
	Gateways GatewayLister // set later by f1a-04-pagos
	// …
}

func New(stores *store.Service, cfg config.Config) *Feature

// Mount registers every non-nil route with its middleware chain.
func Mount(r chi.Router, f *Feature, limiter ratelimit.Limiter)
```

Cadena de middlewares de `Mount`, en este orden:

1. **CORS** (todas las rutas de `Prefix`): si hay `Origin`, pone
   `Access-Control-Allow-Origin: <origin>` y `Vary: Origin` **antes** de llamar
   al siguiente, para que también los errores los lleven. Si el método es
   `OPTIONS` y viene `Access-Control-Request-Method`, responde 204 con las
   cabeceras del spec y termina.
2. **Límite por IP:** `limiter.LimitBy(cfg.PublicAPIRateLimitPerMin, time.Minute, <clave por IP>, <respuesta JSON 429>)`.
   Copiar el patrón de `apikey.Authenticator` (`ipLim` y `tooManyRequests`).
3. **Clave** (solo rutas con clave): cabecera vacía → 401 `missing_key`;
   `store.ErrInvalidKey` → 401 `invalid_key`; otro error → `httpx.WriteAPIInternalError`.
4. **Origen** (solo rutas con clave): si hay `Origin`, `store.NormalizeHost` y
   `HostAllowed`; si no pasa → 403 `origin_not_allowed`. Guarda el `Principal`
   en el contexto.

`PaymentReturn` y `GatewayHook` solo llevan el límite por IP.

`CreateOrder` lleva además un segundo límite por IP, más estricto:
`limiter.LimitBy(cfg.PublicOrderRateLimitPerMin, time.Minute, …)`. Queda
escrito aquí para que `routes.go` no vuelva a cambiar; su comportamiento se
prueba en `f1a-03-pedidos`, cuando existe el handler. `Mount` define
además `NotFound` y `MethodNotAllowed` con `httpx.WriteAPINotFound` y
`httpx.WriteAPIError(…, "method_not_allowed", …)` dentro de `Prefix`.

Mensajes en español para personas:

| `code` | `message` |
|---|---|
| `missing_key` | Falta la cabecera X-Opencarrito-Key. |
| `invalid_key` | La clave publicable no es válida. |
| `origin_not_allowed` | Este dominio no está autorizado para esta tienda. Agrégalo en Configuración → Tienda. |
| `rate_limited` | Demasiadas peticiones. Intenta de nuevo en un momento. |

### `GET /config`

`publicapi/handler_config.go`. Lee `Principal`, `store.Get`, y
`f.Gateways.EnabledGateways` si no es `nil`. Respuesta con la forma exacta del
esquema `Config`. `gateways` es `[]`, nunca `null`. Cabecera
`Cache-Control: no-store`.

### Configuración

- `Config.PublicAPIRateLimitPerMin` ← `PUBLIC_API_RATE_LIMIT_PER_MIN`, por defecto 120.
- `Config.PublicOrderRateLimitPerMin` ← `PUBLIC_ORDER_RATE_LIMIT_PER_MIN`, por defecto 20.

Documentar ambas en `.env.example`.

### Test del contrato

`internal/feature/publicapi/contract_test.go`, `TestRoutesMatchContract`.
Copiar el método de `internal/feature/apiv1/spec_test.go` (`chi.Walk` +
`go.yaml.in/yaml/v2`), leyendo el contrato con
`os.ReadFile("../../../docs/contracts/public-api.openapi.yaml")`.

- Monta `Mount` con **todos** los campos de `Routes` llenos con un handler vacío
  y comprueba que el conjunto de rutas es **igual** al de operaciones del
  contrato (ignorando `OPTIONS`).
- Un segundo test monta con `Routes{}` y comprueba que no se monta ninguna
  operación del contrato.

### Conexión

- `cmd/api/main.go`: crear `storeFeature` y `publicAPIFeature`, y llenar
  `publicAPIFeature.Routes.Config`.
- `internal/platform/server/router.go`: campos `Store *store.Feature` y
  `PublicAPI *publicapi.Feature` en `Features`. `publicapi.Mount` se llama junto
  al bloque de `apiv1.RegisterRoutes` (fuera de los grupos con sesión).
  `store.RegisterSettingsRoutes` junto a `apikey.RegisterSettingsRoutes`.
- `internal/platform/migrateall/catalog.go`: `store.Migrations()` al final; y
  regenerar `testdata/catalog.golden` como indica `docs/base/AGENTS.md`.

### Archivos

- **Crea:** `internal/feature/store/{store.go,model.go,host.go,key.go,errors.go,permissions.go,repository.go,repository_postgres.go,service.go,handler.go,dto.go,routes.go}`
  con sus `_test.go`, `internal/feature/store/isolation_test.go`,
  `internal/feature/store/migrations/300_stores.sql`,
  `internal/feature/publicapi/{publicapi.go,principal.go,middleware.go,routes.go,handler_config.go}`
  con sus `_test.go`, `internal/feature/publicapi/contract_test.go`,
  `web/pages/Settings/Store.tsx`, `web/lib/store-settings.ts` y su test.
- **Modifica:** los archivos compartidos listados en «Conexión» y «Permiso»,
  `internal/platform/config/config.go`, `.env.example`.

## Risks / Trade-offs

- **CORS abierto a cualquier origen en la respuesta.** Deliberado (ADR-0009): la
  barrera es la validación de origen del paso 4 y, sobre todo, que el servidor
  pone los precios. Nunca se envían credenciales.
- **`Origin` ausente se acepta.** Un cliente que no es un navegador puede
  llamar con solo la clave. No obtiene nada que el HTML del sitio no publique.
- **Sin caché de claves:** una consulta por petición. Se mide antes de optimizar.
