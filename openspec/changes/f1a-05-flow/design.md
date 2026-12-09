# Design

## Context

`f1a-04-pagos` dejó la interfaz `payment.Gateway`, el `Registry` y
`payment.ConfigSource`. Este change agrega un almacén de credenciales genérico
(sirve para cualquier pasarela) y el primer adaptador real.

**Este documento fue escrito sin acceso a la documentación de Flow.** Todo lo
que aparece en la sección «Lo que creemos de Flow» es un punto de partida para
buscar, no un dato. La fuente de verdad será `docs/pasarelas/flow.md`.

## Goals / Non-Goals

**Goals:**
- Un adaptador pequeño, sin estado, probado contra un servidor de mentira.
- Credenciales cifradas que ninguna pantalla ni log pueda filtrar.

**Non-Goals:**
- Reintentos dentro del adaptador (los hace la reconciliación).
- Interpretar el cuerpo de las notificaciones de Flow (ADR-0007).

## Decisions

### Paso 0: verificar la documentación

Antes de escribir código, crear `docs/pasarelas/flow.md` con esta estructura:

```markdown
# Flow

Consultado el: <fecha>. Documentación oficial: <URL raíz>.

## Ambientes
| Ambiente | URL base | Fuente |

## Autenticación y firma
Algoritmo exacto, orden de los parámetros, codificación, nombre del parámetro
de la firma. Con un ejemplo calculado a mano. Fuente.

## Crear un cobro
Método, ruta, tipo de contenido, tabla de parámetros (nombre, obligatorio,
formato), respuesta de éxito, respuesta de error. Fuente.

## Consultar un cobro
Igual que arriba.

## Estados
| Valor de Flow | Significado según Flow | Estado en Opencarrito | Fuente |

## Notificación y retorno
Qué envía Flow a cada URL, con qué método y con qué campos. Fuente.

## Límites
Monto mínimo y máximo en CLP, vencimiento del cobro, plazos de respuesta. Fuente.

## Datos de prueba
Cómo se paga en el ambiente de pruebas. Fuente.

## Estado de verificación
- Documentación revisada: <fecha>.
- Compra en el ambiente de pruebas: pendiente (`f1a-12-verificar-flow`).
- Modo real: bloqueado hasta esa compra.

## Dudas abiertas
```

Cada fila lleva el enlace a la página oficial de donde salió. Lo que la
documentación no diga va a «Dudas abiertas» y **no** se implementa.

**Detente y pregunta en el issue** si la documentación muestra que:

- crear un cobro o consultar su estado necesita algo que `payment.CreateInput`
  o `payment.Gateway.Fetch` no entregan;
- Flow no permite consultar el estado con la referencia que devuelve al crear;
- el retorno del navegador exige una respuesta distinta de una redirección;
- la notificación exige una respuesta distinta de `200`.

Si la red del entorno no permite abrir la documentación de Flow, detente y
dilo: no escribas el adaptador de memoria.

### Lo que creemos de Flow (sin verificar)

| Tema | Suposición |
|---|---|
| URL base de pruebas | `https://sandbox.flow.cl/api` |
| URL base de producción | `https://www.flow.cl/api` |
| Crear cobro | `POST /payment/create`, formulario |
| Consultar cobro | `GET /payment/getStatus` con el `token` |
| Credenciales | `apiKey` (pública) y `secretKey` (secreta) |
| Firma | HMAC-SHA256 con `secretKey` sobre los parámetros ordenados por nombre y concatenados; va en el parámetro `s` |
| Respuesta de crear | `url` y `token`; el comprador va a `url?token=<token>` |
| Estados | `1` pendiente, `2` pagado, `3` rechazado, `4` anulado |
| Notificación | `POST` a `urlConfirmation` con `token` |
| Retorno | `POST` a `urlReturn` con `token` |

### Migración `335_gateway_configs.sql`

En `internal/feature/payment/migrations/335_gateway_configs.sql`. Esquema congelado:

```sql
CREATE TABLE IF NOT EXISTS gateway_configs (
    org_id          TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    gateway         TEXT        NOT NULL,
    livemode        BOOLEAN     NOT NULL,
    enabled         BOOLEAN     NOT NULL DEFAULT FALSE,
    credentials_enc BYTEA,
    hint            TEXT        NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (org_id, gateway, livemode)
);
```

`credentials_enc` es `secretbox.Seal(json, contexto)`, donde `json` es el mapa
de credenciales y `contexto` es `<org_id>:<gateway>:test` o `…:live`.

### Almacén de credenciales (en `internal/feature/payment`)

```go
// CredentialField describes one credential a gateway needs.
type CredentialField struct {
	Key    string // "api_key"
	Label  string // "API Key"
	Secret bool   // true → input type=password, never hinted
	Hint   bool   // true → its last 4 characters are stored as the hint
}

// Configurable is an OPTIONAL interface for gateways with per-store credentials.
type Configurable interface {
	CredentialFields() []CredentialField
}

type CredentialStore struct{ /* db, *secretbox.Box */ }

func NewCredentialStore(db *sql.DB, box *secretbox.Box) *CredentialStore

// Load returns the decrypted credentials. ok is false when none are stored.
func (s *CredentialStore) Load(ctx context.Context, orgID, gateway string, livemode bool) (creds map[string]string, enabled, ok bool, err error)

// Save encrypts and stores credentials. It does not change `enabled`.
func (s *CredentialStore) Save(ctx context.Context, sc scope.Scope, gateway string, livemode bool, creds map[string]string, hint string) error

// SetEnabled fails with ErrCredentialsMissing when enabling without credentials.
func (s *CredentialStore) SetEnabled(ctx context.Context, sc scope.Scope, gateway string, livemode, enabled bool) error

// Status is what the panel may see: never the credentials.
type Status struct {
	Gateway, Label string
	Livemode       bool
	Configured     bool
	Enabled        bool
	Hint           string // "••••1a2b" or ""
}
func (s *CredentialStore) Statuses(ctx context.Context, orgID string, reg *Registry) ([]Status, error)

// StoredConfig adapts the store to payment.ConfigSource for one gateway.
func (s *CredentialStore) StoredConfig(gateway string) ConfigSource

// LiveGate is an OPTIONAL interface. A gateway that implements it and returns
// false cannot be enabled in live mode.
type LiveGate interface {
	LiveReady() bool
}

// LiveAvailable reports whether g may be enabled in live mode: true unless g
// implements LiveGate and LiveReady() is false.
func LiveAvailable(g Gateway) bool

var ErrLiveNotVerified = errors.New("payment: gateway not verified for live mode")
```

- `StoredConfig(…).GatewayConfig` devuelve `cfg` con las credenciales siempre
  que existan, y `enabled` según la columna (requisito «Deshabilitar con un
  pago en curso»).
- `secretbox.ErrNoKey` al guardar → `ErrSecretsKeyMissing`, que el handler
  muestra como «Falta configurar OPENCARRITO_SECRETS_KEY en el servidor.».
- `Save` valida que vengan todos los `CredentialFields` del gateway, sin
  espacios alrededor y con largo entre 1 y 500.
- Auditoría con `audit.Recorder`: `payment.credentials_updated`,
  `payment.gateway_enabled`, `payment.gateway_disabled`; metadatos: pasarela y
  modo. Nunca valores.
- Nunca pasar el mapa de credenciales a `slog`, a `fmt.Errorf` ni a un error.

### Panel

Permiso `payment.manage` (`Label: "Configurar pagos"`, `Group: "payment"`,
`GroupLabel: "Pagos"`), en `legacyAdminKeys`. Sección `payments` en
`web/lib/settings-nav.ts` (`title: 'Pagos'`, `url: '/settings/payments'`,
`menuGroup: 'workspace'`).

`payment.RegisterSettingsRoutes`, con la forma de `apikey.RegisterSettingsRoutes`:

| Método y ruta | Efecto |
|---|---|
| `GET /settings/payments` | Renderiza `Settings/Payments` con `Statuses` y los campos de cada pasarela |
| `POST /settings/payments/{gateway}/{mode}/credentials` | Guarda credenciales (`mode` = `test` o `live`) |
| `POST /settings/payments/{gateway}/{mode}/enable` | Habilita |
| `POST /settings/payments/{gateway}/{mode}/disable` | Deshabilita |

`enable` comprueba, en este orden:

1. La pasarela existe en el registro e implementa `Configurable`; si no, 404.
2. Si `mode` es `live` y `payment.LiveAvailable(gateway)` es falso: no cambia
   nada y muestra «<Label> todavía no está verificada para cobros reales.»
   (`ErrLiveNotVerified`).
3. `CredentialStore.SetEnabled`; `ErrCredentialsMissing` → «Faltan credenciales.».

Guardar credenciales del modo real **sí** se permite aunque el modo real esté
bloqueado: solo se bloquea habilitar.

Solo aparecen las pasarelas del registro que implementan `Configurable` (la
simulada no). Props de la página:

```ts
type PaymentsPageProps = {
  gateways: {
    id: string
    label: string
    fields: { key: string; label: string; secret: boolean }[]
    liveAvailable: boolean
    test: { configured: boolean; enabled: boolean; hint: string }
    live: { configured: boolean; enabled: boolean; hint: string }
  }[]
  secretsKeyConfigured: boolean
}
```

Los campos de credenciales se envían vacíos al navegador siempre; guardar
reemplaza todas las credenciales de ese modo. El formulario se envía como
objeto plano (`router.post(url, { api_key, secret_key })`), nunca como
`FormData`: `httpx.EnsureForm` no lee `multipart/form-data`. Al guardar bien,
la página vacía los campos. Los errores de campo se muestran solo en el
formulario del modo que se envió. Si `secretsKeyConfigured` es
falso, la página muestra un aviso y deshabilita los formularios. Si
`liveAvailable` es falso, la sección del modo real no muestra el botón de
habilitar y muestra el texto «El modo real se podrá habilitar cuando esta
pasarela esté verificada con una compra de prueba.».

### Adaptador `internal/feature/payment/gateway/flow`

```go
package flow

const ID = "flow"

type Options struct {
	BaseURLTest string       // default: el del documento
	BaseURLLive string       // default: el del documento
	HTTPClient  *http.Client // default: timeout 15 s
}

type Gateway struct{ /* … */ }

func New(opts Options) *Gateway

func (g *Gateway) ID() string    // "flow"
func (g *Gateway) Label() string // "Flow"
func (g *Gateway) CredentialFields() []payment.CredentialField
func (g *Gateway) LiveReady() bool // false en este change; ver «Modo real bloqueado»
func (g *Gateway) Create(ctx context.Context, cfg payment.GatewayConfig, in payment.CreateInput) (payment.CreateResult, error)
func (g *Gateway) Fetch(ctx context.Context, cfg payment.GatewayConfig, ref string) (payment.ProviderState, error)
```

Archivos:

- `sign.go`: la firma, función pura `sign(params map[string]string, secret string) string`.
- `client.go`: armar, firmar y enviar; leer errores.
- `status.go`: la tabla de estados como `map`, función pura
  `mapStatus(v int) (payment.ProviderStatus, error)`.
- `flow.go`: `Create` y `Fetch`.

Reglas:

- La URL base se elige con `cfg.Livemode`.
- `Create` envía `in.PaymentID` como identificador de orden del comercio,
  `in.Amount` como entero, `in.Subject`, `in.CustomerEmail`, `in.ReturnURL`,
  `in.NotifyURL` y, si Flow lo admite, el vencimiento según `in.ExpiresAt`.
- `ProviderRef` es el identificador con que Flow permite consultar el cobro.
- `Fetch` devuelve `Detail` solo con: estado de Flow, número de orden de Flow,
  monto, moneda y medio de pago si Flow lo informa. Nunca el correo ni datos de tarjeta.
- Los errores tienen la forma `flow: create: http 400: code=<código de Flow>`.
  Nunca incluyen parámetros de la petición.
  `payment.Service` registra ese error con `slog.Error` cuando falla la
  creación de un cobro: es la única pista para diagnosticar credenciales mal
  copiadas.
- Usa `http.Client` de la biblioteca estándar o `internal/platform/httpclient`.
  Sin SDK de terceros.

### Modo real bloqueado

Este change se cierra **sin** una compra contra el ambiente de pruebas de Flow:
el adaptador solo se prueba contra un servidor de prueba escrito a partir de
la documentación. Eso no alcanza para cobrar dinero real, así que
`flow.Gateway.LiveReady()` devuelve `false` y Flow no se puede habilitar en modo
real. El modo de prueba funciona completo.

`f1a-12-verificar-flow` hace la compra de prueba, corrige lo que difiera y
quita `LiveReady` de Flow. `payment.LiveGate` queda para pasarelas futuras.

Registro en `cmd/api/main.go`, en todos los entornos:

```go
flowGW := flow.New(flow.Options{})
_ = registry.Register(payment.Registration{Gateway: flowGW, Config: credentialStore.StoredConfig(flow.ID)})
```

Se registra **después** de `fake`, de modo que en desarrollo la pasarela
simulada aparece primero.

### Configuración

`internal/platform/config/validate.go`: en producción, `SecretsKey` vacía → error
que nombra `OPENCARRITO_SECRETS_KEY`. Actualizar `.env.example`, `README.md` y
las guías de despliegue de `docs/` que listen variables obligatorias.

### Pruebas

- **`sign_test.go`:** al menos un vector tomado del ejemplo de la documentación
  de Flow si existe; si no, uno calculado con
  `printf '%s' '<cadena>' | openssl dgst -sha256 -hmac '<clave>'`, con el comando
  en un comentario.
- **`flow_test.go`:** un `httptest.Server` que se comporta como describe
  `docs/pasarelas/flow.md`: verifica la firma recalculándola, exige los
  parámetros obligatorios y responde lo que el caso pida. Las credenciales de
  los tests son cadenas inventadas en el propio test (`test-api-key`), nunca reales.
- **Modo real bloqueado:** tests de handler de «Modo real solo para pasarelas
  verificadas» con una pasarela de prueba que implementa `LiveGate`, y de «Flow
  sin modo real hasta la compra de prueba» con el adaptador real.
- **Página de pagos en un navegador:** `web/e2e/payments.spec.ts` guarda y
  habilita credenciales inventadas en el modo de prueba. Los tests de handler
  no alcanzan: envían el formulario de otra forma que el navegador.
- **Compra en el ambiente de pruebas de Flow:** no es parte de este change. Es
  `f1a-12-verificar-flow`. Aquí solo se deja escrito el procedimiento.

### Archivos

- **Crea:** `docs/pasarelas/flow.md`,
  `internal/feature/payment/migrations/335_gateway_configs.sql`,
  `internal/feature/payment/{credentials.go,credentials_postgres.go,handler_settings.go,routes_settings.go,permissions.go}`
  con sus `_test.go`,
  `internal/feature/payment/gateway/flow/{flow.go,client.go,sign.go,status.go}`
  con sus `_test.go`, `web/pages/Settings/Payments.tsx`.
- **Modifica:** `internal/feature/payment/payment.go` (migración, `Feature`),
  `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/catalog.go` y su golden,
  `internal/platform/permission/legacy.go`, `web/lib/permissions.ts`,
  `web/lib/settings-nav.ts`, `internal/platform/config/validate.go`, `.env.example`.

## Risks / Trade-offs

- **Suposiciones falsas sobre Flow.** Es el riesgo principal y por eso el paso 0
  existe y bloquea el resto.
- **Adaptador sin probar contra Flow.** El servidor de prueba lo escribe quien
  escribe el adaptador, a partir del mismo documento: un error de lectura se
  repite en ambos y los tests pasan igual. Por eso el modo real queda bloqueado
  hasta `f1a-12-verificar-flow`.
- **Sin «probar conexión»:** unas credenciales mal copiadas se descubren en el
  primer cobro, que falla con `gateway_error`. Aceptado para F1a.
- **Rotación de la clave maestra** sigue sin resolver (ver `f0-04`). Perder la
  clave obliga a reingresar las credenciales de todas las tiendas.
- **Notificación inalcanzable en desarrollo local:** Flow no puede llamar a
  `localhost`. El retorno del navegador y la tarea periódica cubren el caso.
