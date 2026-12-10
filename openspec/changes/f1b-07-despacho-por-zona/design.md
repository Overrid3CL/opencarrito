# Design

## Context

- La tienda guarda `delivery_enabled`, `shipping_flat_cost`, `pickup_enabled`
  y `pickup_instructions`. `GET /config` entrega
  `shipping.delivery {enabled, cost}`.
- `shipping.address.comuna` es texto libre de hasta 80 caracteres. La región
  se valida con `internal/platform/regioncl` (16 códigos ISO 3166-2:CL).
- Después de `f1b-04-cotizacion`, `pricing.Compute` recibe
  `Shipping{Method, FlatCost}` y la cotización solo recibe
  `shipping.method`.
- El widget muestra la región como selector y la comuna como campo de texto.
  Pesa cerca de 21 kB de un máximo de 25 kB, antes de los changes de F1b.

Reglas que vienen del
[ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md): puntos
4.5 (despacho), 10 (el peso llega por el catálogo), 11 (el pedido guarda zona
y peso) y 12 (los dos cambios no aditivos del contrato).

## Goals / Non-Goals

**Goals**

- Que el comerciante exprese «Santiago $2.990, resto de la RM $3.990,
  regiones $5.990, y más caro si pesa más» sin tocar código.
- Que la comuna de un pedido sea siempre una comuna real de la región.
- Que la lista de comunas no engorde el widget.

**Non-Goals**

- Transportistas, etiquetas y seguimiento.
- Más de una opción de envío por destino.

## Decisions

### Comunas: `internal/platform/comunacl`

Paquete hermano de `regioncl`, sin base de datos.

```go
type Comuna struct {
	Code   string // Código Único Territorial, 5 dígitos, p. ej. "13101"
	Name   string // nombre oficial, con tildes
	Region string // código de regioncl, p. ej. "RM"
}

func All() []Comuna
func ByRegion(region string) []Comuna            // orden alfabético
func ByCode(code string) (Comuna, bool)
func Find(region, name string) (Comuna, bool)    // comparación tolerante
func Fold(s string) string
```

- **Origen de los datos (ADR-0011).** La lista se toma de una fuente oficial
  pública: los Códigos Únicos Territoriales de la Subsecretaría de Desarrollo
  Regional y Administrativo (SUBDERE) o la División Político Administrativa
  del Instituto Nacional de Estadísticas. El archivo cita la fuente, la URL y
  la fecha de consulta en un comentario, como hace `regioncl`. **No se copia
  de ningún repositorio, paquete ni producto.** Si el agente no puede
  alcanzar ninguna fuente oficial desde su entorno, se detiene y lo dice.
- Los dos primeros dígitos del código son el número de la región. La
  correspondencia con los códigos de `regioncl`: `01` TA, `02` AN, `03` AT,
  `04` CO, `05` VS, `06` LI, `07` ML, `08` BI, `09` AR, `10` LL, `11` AI,
  `12` MA, `13` RM, `14` LR, `15` AP, `16` NB.
- `Fold`: minúsculas, sin tildes ni diéresis, `ñ` como `n`, apóstrofos
  tipográficos como `'`, espacios repetidos como uno, sin espacios en los
  extremos. Se hace con una tabla propia; no hace falta una dependencia.
- `Find` compara `Fold(name)` con el `Fold` de cada comuna de esa región.
- Pruebas: 346 comunas; códigos únicos y de 5 dígitos; la región de cada
  comuna coincide con sus dos primeros dígitos; toda región tiene al menos
  una; los nombres plegados son únicos dentro de cada región; cantidad por
  región: AP 4, TA 7, AN 9, AT 9, CO 15, VS 38, RM 52, LI 33, ML 30, NB 21,
  BI 33, AR 32, LR 12, LL 30, AI 10, MA 11 (suman 346). **Estas cantidades
  las anotó el arquitecto de memoria. Si la fuente oficial dice otra cosa,
  vale la fuente y se informa en el PR.**

### Ruta `GET /api/public/v1/comunas`

Dentro del grupo autenticado de la API pública, igual que `/config`.
Respuesta `200`, con las regiones en el orden de `regioncl`:

```json
{ "regions": [
  { "code": "AP", "comunas": [ { "code": "15101", "name": "Arica" }, … ] },
  …
] }
```

Cabecera `Cache-Control: private, max-age=86400`. El widget no trae la lista
en su archivo: la pide una vez por visita.

### La comuna en pedidos y cotizaciones

- `shipping.address.comuna` (pedido y cotización) debe corresponder, con
  `comunacl.Find`, a una comuna de `shipping.address.region`. Si no:
  `422 validation_failed` con la clave `shipping.address.comuna` y el mensaje
  «La comuna no pertenece a la región.».
- Se guarda el nombre oficial y el código. `order.Address` gana
  `ComunaCode string` (`json:"comuna_code"`); la dirección ya se guarda como
  JSON, no hace falta migración. Los pedidos anteriores quedan sin código.
- Vale también para tiendas con costo fijo.
- `QuoteRequest.shipping.address`: `{ "region": "RM", "comuna": "Providencia" }`,
  obligatorio con `delivery`. No lleva calle. Con `pickup` se ignora, como
  hace hoy el pedido.

### Peso de los productos

- Migración `internal/feature/catalog/migrations/367_catalog_weight.sql`:

  ```sql
  ALTER TABLE catalog_products
      ADD COLUMN IF NOT EXISTS weight_grams INTEGER NOT NULL DEFAULT 0
      CHECK (weight_grams BETWEEN 0 AND 1000000);
  ```

- `PUT /api/v1/catalog`: `weight_grams` opcional, entero de 0 a 1 000 000.
  `sameProduct` lo compara. `GET` lo devuelve. `docs/openapi.yaml`.
- Atributo `data-item-weight`: solo dígitos, mismo rango. `Item.weight` en
  `packages/core`. El widget no lo usa para calcular; existe para que Astro
  lo extraiga (`scan.ts`, conflicto `weight` en `merge.ts`, `weight_grams` en
  el producto sincronizado).
- Un producto sin peso pesa 0. El peso de un pedido es la suma de
  `weight_grams × cantidad` de sus líneas. No hay peso por opción.
- Panel, página Catálogo: el peso junto al producto cuando no es 0.

### Zonas: feature `internal/feature/shipping`

`internal/feature/store/migrations/365_store_shipping_mode.sql`:

```sql
ALTER TABLE stores
    ADD COLUMN IF NOT EXISTS shipping_mode TEXT NOT NULL DEFAULT 'flat'
    CHECK (shipping_mode IN ('flat', 'zones'));
```

`internal/feature/shipping/migrations/366_shipping_zones.sql`:

```sql
CREATE TABLE IF NOT EXISTS shipping_zones (
    id         TEXT        PRIMARY KEY,
    org_id     TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (org_id, name)
);

CREATE TABLE IF NOT EXISTS shipping_zone_areas (
    org_id      TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    zone_id     TEXT NOT NULL REFERENCES shipping_zones(id) ON DELETE CASCADE,
    region      TEXT NOT NULL,
    comuna_code TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (org_id, region, comuna_code)
);
CREATE INDEX IF NOT EXISTS idx_shipping_zone_areas_zone ON shipping_zone_areas(zone_id);

CREATE TABLE IF NOT EXISTS shipping_zone_rates (
    id               TEXT   PRIMARY KEY,
    org_id           TEXT   NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    zone_id          TEXT   NOT NULL REFERENCES shipping_zones(id) ON DELETE CASCADE,
    max_weight_grams BIGINT CHECK (max_weight_grams BETWEEN 0 AND 100000000000),
    price            BIGINT NOT NULL CHECK (price BETWEEN 0 AND 999999999999)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_shipping_zone_rates_tier
    ON shipping_zone_rates(zone_id, COALESCE(max_weight_grams, -1));
```

- **Área**: una región completa (`comuna_code` vacío) o una comuna. La clave
  primaria garantiza que una región completa o una comuna esté en una sola
  zona de la organización, de modo que el destino siempre resuelve a lo más
  a una zona por nivel.
- **Tarifa**: «hasta `max_weight_grams`, cuesta `price`».
  `max_weight_grams` nulo es «sin límite de peso». Precio 0 es despacho
  gratis.
- Límites: 100 zonas por organización, 20 tarifas por zona, nombre de 1 a 60
  caracteres.

**Resolver un destino** (`region`, `comuna_code`):

1. Si hay un área con esa comuna, su zona.
2. Si no, si hay un área de esa región completa, su zona.
3. Si no, no hay zona.

**Elegir la tarifa** para un peso `w`: la de menor `max_weight_grams` que
cumple `w <= max_weight_grams`; si ninguna, la de límite nulo; si tampoco, no
hay tarifa.

### Cálculo

`pricing.Shipping` pasa a:

```go
type Shipping struct {
	Method   string
	Mode     string       // "flat" | "zones"
	FlatCost amount.Minor
	Zone     *Zone        // zona ya resuelta para el destino; nil si no hay
}

type Zone struct {
	Name  string
	Tiers []Tier // {MaxWeightGrams *int64; Price amount.Minor}
}
```

- `Result` gana `WeightGrams int64` y `ZoneName string`.
- `pickup` → 0. `delivery` con `flat` → `FlatCost`. `delivery` con `zones` →
  la tarifa; sin zona o sin tarifa, `Compute` devuelve un error con el motivo
  (`no_zone` o `too_heavy`).
- El peso se calcula con los productos ya validados, así que el destino se
  evalúa **después** del carrito y **antes** del cupón.
- `order.Service.Quote` lee el modo de la tienda y, si es `zones`, resuelve
  la zona a través de una interfaz `zoneReader` (como `storeReader`).

Error nuevo de la API pública: `422 shipping_destination_unavailable`, con
`error.reason` `no_zone` o `too_heavy`. Vale para la cotización y para el
pedido.

Orden de las validaciones: formato y campos, método de entrega, carrito
contra catálogo, **destino del despacho**, cupón, total esperado.

### Pedido

`internal/feature/order/migrations/368_order_shipping_zone.sql`:

```sql
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS shipping_weight_grams BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS shipping_zone_name    TEXT   NOT NULL DEFAULT '';
```

El peso se guarda siempre que hay despacho; el nombre de la zona, solo en
modo por zonas. Borrar o cambiar una zona no altera los pedidos.

### Configuración pública

`Config.shipping.delivery` pasa a `{ enabled, mode, cost }`:

- `mode`: `flat` o `zones`.
- `cost`: el costo fijo con `flat`; `null` con `zones`.

### Panel: Configuración → Despacho

Página nueva `/settings/shipping`, en `web/lib/settings-nav.ts` después de
«Tienda», con el permiso `store.manage`.

- **Modo**: «Costo fijo para todo Chile» o «Por zonas». No se puede guardar
  «Por zonas» sin al menos una zona («Crea al menos una zona antes de
  activar el despacho por zonas»). El costo fijo se sigue editando en
  «Tienda»; ese campo gana la nota «Solo se usa con costo fijo».
- **Zonas**: tabla con nombre, resumen de áreas («Metropolitana de Santiago
  (toda la región)», «3 comunas de Valparaíso») y de tarifas («hasta 1 kg
  $2.990 · hasta 5 kg $4.990»). Acciones: editar y eliminar (con
  confirmación).
- **Formulario de zona**: nombre; por cada región, «No incluida», «Toda la
  región» o «Algunas comunas» con casillas; tabla de tarifas con «Hasta
  (gramos)» y «Precio», y en la última fila la casilla «Sin límite de peso».
- Validación por campo: nombre repetido; ninguna área; ninguna tarifa; dos
  tarifas con el mismo límite; un área que ya está en otra zona («Providencia
  ya está en la zona Santiago centro»).
- La lista de comunas llega a la página como propiedad desde `comunacl`.
- No se puede eliminar la última zona mientras el modo es «Por zonas».
- Auditoría con `RecordTx`: `shipping.mode_changed`, `shipping.zone_created`,
  `shipping.zone_updated`, `shipping.zone_deleted`. Constantes y etiquetas.
- Detalle del pedido: junto al envío, «Zona Santiago · 500 g» cuando hay
  zona.

### Widget

- Paso Datos, con despacho: la comuna pasa a ser un `<select>` que depende
  de la región. La lista se pide con `GET /comunas` la primera vez que el
  paso muestra los campos de dirección y se guarda en memoria durante la
  visita.
  - Mientras carga: selector deshabilitado con «Cargando comunas…».
  - Si falla: «No pudimos cargar las comunas» y «Reintentar». No se puede
    continuar con despacho.
  - Cambiar la región vacía la comuna.
  - Una comuna guardada de una visita anterior que no está en la lista de su
    región se descarta.
- En modo por zonas, la opción de entrega dice «Despacho a domicilio (se
  calcula según tu comuna)» en vez de mostrar un monto.
- La cotización lleva `shipping.address {region, comuna}` y ambos entran en
  la huella.
- `shipping_destination_unavailable`: el widget queda en el paso Datos, con
  el error bajo la comuna: «No hacemos despacho a esta comuna» (`no_zone`) o
  «Tu pedido supera el peso máximo para despacho a esta comuna»
  (`too_heavy`). Si la tienda ofrece retiro, el comprador puede cambiar.
- Tamaño: informar antes y después (ADR-0013, punto 13).

### Dónde más se muestra

| Lugar | Qué |
|---|---|
| Correo al comerciante | zona y peso junto al envío, cuando hay zona |
| Cuerpo de `order.paid` | `shipping_zone` (cadena, `""` si no hay), `shipping_weight_grams` y `shipping_address.comuna_code`; golden y `docs/webhooks.md` |

### Archivos

| Archivo | Cambio |
|---|---|
| `internal/platform/comunacl/*` | paquete nuevo |
| `internal/feature/shipping/*` | feature nueva (zonas, panel) |
| `internal/feature/store/*`, `migrations/365_store_shipping_mode.sql` | modo de despacho |
| `internal/feature/catalog/*`, `migrations/367_catalog_weight.sql` | peso |
| `internal/feature/order/pricing/pricing.go` | despacho por zona y peso |
| `internal/feature/order/{service,request,handler_public,dto,dto_panel,repository_postgres,model,errors}.go`, `migrations/368_order_shipping_zone.sql` | comuna, destino, zona y peso |
| `internal/feature/publicapi/*` (ruta `/comunas`, `Config`) | API pública |
| `internal/platform/audit/actions.go`, `web/lib/audit.ts` | auditoría |
| `internal/feature/ordermail/*`, `internal/feature/webhook/*` | mostrar |
| `docs/contracts/public-api.openapi.yaml`, `docs/openapi.yaml`, `docs/webhooks.md`, `docs/guia-astro.md` | contrato y guías |
| `packages/core/src/{item,checkout,api-types}.ts` | peso, comuna, tipos |
| `packages/widget/src/{api,checkout-machine,dom}.ts`, `ui/DetailsView.tsx`, `texts.ts` | selector de comuna |
| `packages/astro/src/{scan,merge}.ts`, `package.json` | peso |
| `web/pages/Settings/Shipping/*`, `web/lib/settings-nav.ts`, páginas de tienda, catálogo y pedido | panel |
| `web/e2e/shipping.spec.ts`, `examples/astro-basic/` | pruebas |

## Risks / Trade-offs

- **La comuna deja de ser texto libre.** Quien hoy escribe «Stgo Centro» ya
  no puede. Es el precio de poder cobrar por comuna, y además limpia el dato
  para el comerciante.
- **La lista de comunas depende de una descarga que el arquitecto no pudo
  hacer ni revisar** desde su entorno. Las pruebas de cantidad y de códigos
  acotan el error, pero no garantizan la ortografía de cada nombre. La
  revisión del PR comparará una muestra contra la fuente citada.
- **Producto sin peso pesa 0** y cae en el primer tramo. Es simple y
  predecible; un comerciante que cobra por peso debe declarar los pesos. La
  guía lo dice.
- **Una petición más en el paso Datos.** Se hace una vez por visita y la
  respuesta se puede guardar un día.
- **Una sola tarifa por destino.** No hay «normal» y «express». Si hace
  falta, es otro change.
- **Tamaño del widget.** Estimación: 600 a 900 bytes. Si no cabe, el change
  se detiene.
