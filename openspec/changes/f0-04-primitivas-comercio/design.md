# Design

## Context

Cuatro paquetes puros bajo `internal/platform/`. No importan nada de
`internal/feature/` ni usan base de datos. Solo biblioteca estándar.

## Goals / Non-Goals

**Goals:**
- Una sola implementación de cada primitiva, con tests de tabla que fijan los
  valores de los specs.

**Non-Goals:**
- Usar estas piezas en alguna feature (eso ocurre en F1a).
- Modificar o borrar `internal/platform/money`.

## Decisions

### `internal/platform/amount`

```go
package amount

// Minor is an amount of money in the currency's minor unit. For CLP, one peso.
type Minor int64

const (
	// Max is the largest amount the system accepts.
	Max Minor = 999_999_999_999
	// VATPercent is the Chilean VAT rate (IVA), in percent.
	VATPercent = 19
)

var (
	ErrOutOfRange = errors.New("amount: out of range")
	ErrInvalid    = errors.New("amount: invalid")
)

// New validates that v is within [0, Max].
func New(v int64) (Minor, error)

// Parse reads a string made only of ASCII digits.
func Parse(s string) (Minor, error)

// Mul multiplies by a quantity >= 1.
func (m Minor) Mul(quantity int) (Minor, error)

// Sum adds amounts.
func Sum(values ...Minor) (Minor, error)

// VATIncluded splits a VAT-inclusive total into net and VAT.
func VATIncluded(total Minor) (net, vat Minor)

// Format renders "$12.990".
func (m Minor) Format() string
```

- `VATIncluded` en enteros: `net = (total*200 + 119) / 238`; `vat = total - net`.
  Con `total <= Max` no hay desbordamiento de `int64`.
- `Mul` y `Sum` comprueban el rango **antes** de devolver; `Mul` detecta el
  desbordamiento dividiendo (`Max / Minor(quantity) < m`), no multiplicando primero.
- `Parse` rechaza textos de más de 12 caracteres sin convertirlos.
- `Minor` implementa `json.Marshaler` y `json.Unmarshaler` como número entero;
  al leer rechaza decimales, negativos, textos y valores sobre `Max`.

### `internal/platform/rut`

```go
package rut

var ErrInvalid = errors.New("rut: invalid")

// Normalize returns the canonical form "12345678-5", or ErrInvalid.
func Normalize(input string) (string, error)

// Valid reports whether input is a valid RUT in any accepted format.
func Valid(input string) bool
```

Algoritmo del dígito verificador (público, módulo 11): recorrer los dígitos del
cuerpo de derecha a izquierda multiplicando por la serie 2, 3, 4, 5, 6, 7 que se
repite; sumar; `r = 11 - (suma mod 11)`; si `r == 11` el dígito es `0`, si
`r == 10` es `K`, si no es `r`.

Pasos de `Normalize`: quitar espacios, puntos y guiones; pasar a mayúsculas;
exigir al menos 2 caracteres; el último es el dígito verificador (`0-9` o `K`);
el resto debe ser solo dígitos; quitar ceros a la izquierda; el cuerpo debe
tener entre 1 y 8 dígitos y no ser cero; comparar el dígito verificador.

### `internal/platform/regioncl`

```go
package regioncl

type Region struct {
	Code string // "RM"
	Name string // "Metropolitana de Santiago"
}

// All returns the 16 regions, north to south. The slice is a copy.
func All() []Region
func Valid(code string) bool
func Name(code string) (string, bool)
```

Datos, en este orden. Fuente: ISO 3166-2:CL (estándar público).

| Código | Nombre |
|---|---|
| `AP` | Arica y Parinacota |
| `TA` | Tarapacá |
| `AN` | Antofagasta |
| `AT` | Atacama |
| `CO` | Coquimbo |
| `VS` | Valparaíso |
| `RM` | Metropolitana de Santiago |
| `LI` | Libertador General Bernardo O'Higgins |
| `ML` | Maule |
| `NB` | Ñuble |
| `BI` | Biobío |
| `AR` | La Araucanía |
| `LR` | Los Ríos |
| `LL` | Los Lagos |
| `AI` | Aysén del General Carlos Ibáñez del Campo |
| `MA` | Magallanes y de la Antártica Chilena |

El archivo fuente lleva un comentario con la fuente y la fecha.

### `internal/platform/secretbox`

```go
package secretbox

var (
	ErrNoKey              = errors.New("secretbox: no key configured")
	ErrUnsupportedVersion = errors.New("secretbox: unsupported version")
	ErrDecrypt            = errors.New("secretbox: decryption failed")
)

// Box encrypts and decrypts small secrets with AES-256-GCM.
type Box struct{ /* key */ }

// New returns a Box. key must be 32 bytes; a nil key yields a Box whose
// Seal and Open return ErrNoKey.
func New(key []byte) (*Box, error)

// KeyFromBase64 decodes a standard-base64 key and checks it is 32 bytes.
func KeyFromBase64(s string) ([]byte, error)

// Seal returns version(1) || nonce(12) || ciphertext. context is authenticated
// but not stored: Open needs the same context.
func (b *Box) Seal(plaintext []byte, context string) ([]byte, error)
func (b *Box) Open(sealed []byte, context string) ([]byte, error)
```

- `crypto/aes` + `cipher.NewGCM`; nonce de `crypto/rand`; el contexto va como
  datos asociados (AAD).
- `Open` devuelve `ErrDecrypt` para cualquier fallo de autenticación, sin más
  detalle, y `ErrUnsupportedVersion` si el primer byte no es `1`.
- Convención de contexto para quien lo use: `<org_id>:<gateway>:<test|live>`.

### Configuración

`internal/platform/config/config.go`: campo `SecretsKey []byte`, leído de
`OPENCARRITO_SECRETS_KEY` con `secretbox.KeyFromBase64`. Vacía → `nil`.
`validate.go`: si la variable está presente y no decodifica a 32 bytes, error
que nombra la variable. En este change **no** es obligatoria en producción; lo
será cuando exista la primera pasarela real (`f1a-05-flow`).

`.env.example`: documentar la variable y cómo generarla
(`openssl rand -base64 32`).

### Archivos

- **Crea:** `internal/platform/amount/{amount.go,amount_test.go}`,
  `internal/platform/rut/{rut.go,rut_test.go}`,
  `internal/platform/regioncl/{regioncl.go,regioncl_test.go}`,
  `internal/platform/secretbox/{secretbox.go,secretbox_test.go}`.
- **Modifica:** `internal/platform/config/config.go`, `validate.go`, sus tests,
  `.env.example`.
- **No modifica:** `cmd/api/main.go`, el router, migraciones.

## Risks / Trade-offs

- **Convivencia con `internal/platform/money`.** Quedan dos paquetes para
  dinero. `AGENTS.md` prohíbe `money` en código de comercio; se elimina cuando
  ya no lo use ninguna feature de la base (`f1a-11-retirar-ejemplos`).
- **Rotación de la clave maestra** no está resuelta. El byte de versión deja la
  puerta abierta para hacerlo sin romper lo ya cifrado.
