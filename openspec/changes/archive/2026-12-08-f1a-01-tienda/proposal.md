# Proposal

## Why

Antes de vender, una organización necesita decir cómo vende: con qué nombre,
desde qué dominios, si despacha o entrega en tienda y cuánto cobra por el envío.
Y el widget necesita una puerta de entrada al servidor que identifique a la
tienda sin sesión. Este change crea ambas cosas y deja lista la superficie
`/api/public/v1` para los changes siguientes.

## What Changes

- Tabla `stores` (una fila por organización) y página **Configuración → Tienda**.
- Dominios permitidos de la tienda.
- Claves publicables `pk_test_…` y `pk_live_…`, con rotación.
- Feature `publicapi`: autenticación por clave, validación de origen, CORS,
  límite por IP y la tabla única de rutas de la API pública.
- `GET /api/public/v1/config`.
- Test que compara las rutas montadas con `docs/contracts/public-api.openapi.yaml`.

**Fuera de alcance:** tarifas por comuna o región, varias monedas, logo y
colores del checkout, pasarelas (la lista `gateways` responde vacía).

**Depende de:** `f0-02-login-dev`, `f0-04-primitivas-comercio`.

## Capabilities

### New Capabilities

- `tienda`: configuración de comercio de una organización y sus dominios permitidos.
- `claves-publicables`: claves que identifican la tienda y el modo desde el widget.
- `api-publica`: reglas comunes de la superficie `/api/public/v1` y su endpoint de configuración.

### Modified Capabilities

Ninguna.

## Impact

- Código nuevo: `internal/feature/store/`, `internal/feature/publicapi/`,
  `web/pages/Settings/Store.tsx`.
- Archivos compartidos: `cmd/api/main.go`, `internal/platform/server/router.go`,
  `internal/platform/migrateall/catalog.go` y su golden,
  `internal/platform/permission/legacy.go`, `web/lib/permissions.ts`,
  `web/lib/settings-nav.ts`, `internal/platform/config/`.
- Migración: `300`.
- Dependencias nuevas: ninguna.
- Decisiones: ADR-0003, ADR-0009.
