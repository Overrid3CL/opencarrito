# Design

## Context

- `shipping.address.comuna` es texto libre de hasta 80 caracteres. La región
  se valida con `internal/platform/regioncl` (16 códigos ISO 3166-2:CL).
- El widget muestra la región como selector y la comuna como campo de texto.
- Después de `f1b-04-cotizacion`, `parseCreate` y `parseQuote` comparten la
  validación de `items` y de `shipping.method`. La cotización todavía no
  recibe dirección: eso llega con `f1b-07-despacho-por-zona`.

Reglas que vienen del
[ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md): puntos
12 (la comuna deja de ser texto libre) y 13 (presupuesto del widget), y del
[ADR-0011](../../../docs/adr/0011-procedencia-del-codigo.md) sobre datos de
referencia.

## Goals / Non-Goals

**Goals**

- Que la comuna de un pedido sea siempre una comuna real de la región.
- Que la lista de comunas no engorde el widget.
- Que `f1b-07` y `f1b-08` puedan usar la lista sin depender uno del otro.

**Non-Goals**

- Cobrar distinto según la comuna (`f1b-07`).
- La dirección en la cotización (`f1b-07`).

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

### La comuna en los pedidos

- `shipping.address.comuna` de un pedido con despacho debe corresponder, con
  `comunacl.Find`, a una comuna de `shipping.address.region`. Si no:
  `422 validation_failed` con la clave `shipping.address.comuna` y el mensaje
  «La comuna no pertenece a la región.».
- Se guarda el nombre oficial y el código. `order.Address` gana
  `ComunaCode string` (`json:"comuna_code"`); la dirección ya se guarda como
  JSON, no hace falta migración. Los pedidos anteriores quedan sin código.
- La validación va en el mismo lugar que hoy valida la región, de modo que
  `f1b-07` pueda reutilizarla para la dirección de la cotización.
- Con `pickup` no se exige comuna, como hoy.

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
- La carga de la lista se deja como una función reutilizable del widget:
  `f1b-08` la usará para la comuna de la factura.
- Tamaño: informar antes y después (ADR-0013, punto 13).

### Dónde más se muestra

| Lugar | Qué |
|---|---|
| Cuerpo de `order.paid` | `shipping_address.comuna_code` (`""` en pedidos anteriores); golden y `docs/webhooks.md` |
| Panel, detalle del pedido | nada nuevo: sigue mostrando el nombre de la comuna |

### Archivos

| Archivo | Cambio |
|---|---|
| `internal/platform/comunacl/*` | paquete nuevo |
| `internal/feature/order/{request,model,dto,dto_panel}.go` | comuna validada y `comuna_code` |
| `internal/feature/publicapi/*` (ruta `/comunas`) | API pública |
| `internal/feature/webhook/*` | `comuna_code` en el cuerpo |
| `docs/contracts/public-api.openapi.yaml`, `docs/openapi.yaml`, `docs/webhooks.md` | contrato y guías |
| `packages/core/src/{checkout,api-types}.ts` | comuna, tipos |
| `packages/widget/src/{api,checkout-machine}.ts`, `ui/DetailsView.tsx`, `texts.ts` | selector de comuna |
| `examples/astro-basic/e2e/*`, `web/e2e/*` | pruebas que hoy escriben la comuna a mano |

## Risks / Trade-offs

- **La comuna deja de ser texto libre.** Quien hoy escribe «Stgo Centro» ya
  no puede. Es el precio de un dato limpio, y la base para cobrar por comuna.
- **La lista de comunas depende de una descarga que el arquitecto no pudo
  hacer ni revisar** al escribir este diseño. Las pruebas de cantidad y de
  códigos acotan el error, pero no garantizan la ortografía de cada nombre.
  La revisión del PR comparará una muestra contra la fuente citada.
- **Una petición más en el paso Datos.** Se hace una vez por visita y la
  respuesta se puede guardar un día.
- **Tamaño del widget.** Estimación: 600 a 900 bytes, sin medir. Si no cabe,
  el change se detiene.
- **Pruebas existentes con comunas inventadas.** Hay que cambiarlas por
  comunas reales de su región; no se relaja ninguna comprobación.
