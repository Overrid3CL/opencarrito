# Design

## Context

Hoy el total se calcula en dos lugares:

- **Servidor**: `order.Service.Create` lee la tienda y el catálogo, llama a
  `pricing.CheckCart` y `pricing.Total`, compara con `expected_total` y, si
  coincide, abre la transacción que numera e inserta el pedido.
- **Widget**: `expectedTotal(cart, config, method)` de `packages/core` suma el
  subtotal local y `config.shipping.delivery.cost`. `ReviewView` muestra ese
  número y la máquina del checkout lo envía como `expected_total`.

La tabla `orders` tiene la restricción `orders_check`:
`total = subtotal + shipping_total`.

El [ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md) decide
que el total lo calcula solo el servidor y que el widget lo pregunta. Este
change hace ese movimiento **sin cambiar ningún número**: todo pedido que hoy
se crea, se sigue creando con el mismo total.

## Goals / Non-Goals

**Goals**

- Un punto de entrada de cálculo, usado por la cotización y por el pedido.
- `POST /quotes` montado, documentado en el contrato y con su límite.
- `discount_total` presente (en 0) en todas las salidas que traen totales.
- El Resumen del widget muestra los números del servidor.

**Non-Goals**

- Cualquier regla de precio nueva.
- Mostrar descuentos en el panel, los correos o el widget.
- Guardar la cotización o devolver un identificador de cotización.

## Decisions

### Calculadora: `internal/feature/order/pricing`

```go
type Shipping struct {
	Method   string       // "delivery" | "pickup"
	FlatCost amount.Minor // costo fijo de la tienda; se ignora con pickup
}

type Input struct {
	Lines    []Line
	Products map[string]catalog.Product // lo que devolvió FindActive
	Shipping Shipping
}

type Result struct {
	Lines  []PricedLine
	Totals Totals
}

// Compute valida el carrito y calcula líneas y totales. Si hay problemas de
// carrito devuelve los problemas y un Result vacío. error solo es
// amount.ErrOutOfRange.
func Compute(in Input) (Result, []ItemProblem, error)
```

- `Totals` gana `DiscountTotal amount.Minor`. En este change siempre es 0.
- El total se arma como dice el ADR: `Subtotal − DiscountTotal + ShippingTotal`.
- `CheckCart` y `Total` dejan de ser exportadas (o desaparecen dentro de
  `Compute`). Sus pruebas **no se borran**: se reescriben contra `Compute` y
  conservan cada caso.
- El paquete sigue sin tocar la base ni HTTP.

### Servicio: un camino para cotizar y para crear

```go
type QuoteInput struct {
	Items          []pricing.Line
	ShippingMethod string
}

func (s *Service) Quote(ctx context.Context, p publicapi.Principal, in QuoteInput) (pricing.Result, error)
```

`Quote` hace lo que hoy hace la primera mitad de `Create`: lee la tienda,
comprueba que el método de entrega esté habilitado, lee los productos con
`FindActive` y llama a `pricing.Compute`. Devuelve los mismos errores:
`ErrShippingUnavailable` y `*CartError`.

`Create` pasa a llamar a `Quote` con los datos del pedido y después compara
`expected_total`. No queda ninguna llamada a la calculadora fuera de `Quote`.
Una prueba lo fija: para una tabla de carritos, `Create` con
`expected_total = Quote(...).Totals.Total` crea el pedido y sus totales son
iguales a los de la cotización.

`Quote` no abre transacción, no numera y no escribe.

### Ruta `POST /api/public/v1/quotes`

Cuerpo (`QuoteRequest`), con campos desconocidos rechazados igual que en los
pedidos:

```json
{ "items": [{ "id": "polera-negra", "quantity": 2 }], "shipping": { "method": "delivery" } }
```

- `items`: mismas reglas que `CreateOrderRequest.items` (1 a 100, `id` de 1 a
  100 caracteres, `quantity` de 1 a 999).
- `shipping.method`: `delivery` o `pickup`. La cotización todavía no recibe
  dirección; la agrega `f1b-07-despacho-por-zona`.

Respuesta `200` (`Quote`): los campos de `OrderTotals` más `items`, con la
misma forma que `error.preview` de `total_changed`:

```json
{
  "currency": "CLP",
  "subtotal": 25980,
  "discount_total": 0,
  "shipping_total": 3990,
  "total": 29970,
  "tax_included": 4785,
  "items": [
    { "id": "polera-negra", "name": "Polera negra", "unit_price": 12990, "quantity": 2, "total": 25980 }
  ]
}
```

Las líneas van en el mismo orden que `items` de la petición.

Errores, con los mismos códigos y cuerpos que `POST /orders` y evaluados en el
mismo orden: `422 validation_failed`, `422 shipping_method_unavailable`,
`422 cart_invalid`. Además los comunes de la API pública (clave, origen,
`429`).

Implementación:

- `request.go`: `parseQuote`. La validación de `items` y de `shipping.method`
  se extrae a funciones que usan `parseCreate` y `parseQuote`; no se copia.
  Mismo tope de cuerpo (64 KiB).
- `handler_public.go`: `PublicHandler.Quote`. Reutiliza `writeCreateError`.
- `publicapi`: campo `Routes.CreateQuote`, montado dentro del grupo
  autenticado y con origen autorizado, con un límite propio:
  `cfg.PublicQuoteRateLimitPerMin`, variable
  `PUBLIC_QUOTE_RATE_LIMIT_PER_MIN`, por defecto 60 por IP y minuto. Se
  declara igual que `PublicOrderRateLimitPerMin` y se agrega a
  `.env.example`.
- La prueba que compara las rutas montadas con el contrato debe seguir
  pasando: la ruta se agrega a los dos lados.

### Datos: migración 350

`internal/feature/order/migrations/350_order_discount.sql`. Probada sobre una
copia de la base de pruebas: aplica, se puede aplicar dos veces y deja una
sola restricción.

```sql
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS discount_total BIGINT NOT NULL DEFAULT 0;

ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_check;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_totals_check;
ALTER TABLE orders ADD CONSTRAINT orders_totals_check CHECK (
    discount_total BETWEEN 0 AND subtotal
    AND total = subtotal - discount_total + shipping_total
    AND total >= 1
);
```

`orders_check` es el nombre que PostgreSQL le dio a la restricción de
`320_orders.sql`. **No se edita `320`.** El repositorio escribe y lee
`discount_total` en todas las consultas de pedidos.

### Salidas que traen totales

Se agrega `discount_total` (o `discountTotal` donde la salida ya usa
camelCase), siempre presente:

| Salida | Archivo |
|---|---|
| Pedido público y `error.preview` | `internal/feature/order/dto.go` |
| Pedido en el panel | `internal/feature/order/dto_panel.go` |
| Datos de los correos | `internal/feature/ordermail/view.go` |
| Cuerpo de `order.paid` | `internal/feature/webhook` (después de `shipping_total`; se actualiza el archivo golden y `docs/webhooks.md`) |

Ninguna pantalla ni plantilla de correo muestra todavía el descuento.

### Contrato público

En `docs/contracts/public-api.openapi.yaml`:

- `OrderTotals`: propiedad `discount_total` (`Money`), agregada a `required`.
  Descripción: «Descuento aplicado al subtotal. 0 si no hay.»
- Ruta `POST /quotes` con los esquemas `QuoteRequest` y `Quote`. `Quote` se
  define como `allOf` de `OrderTotals` y `{ items: OrderItem[] }`, y
  `TotalChangedError.preview` pasa a referenciar `Quote` (misma forma, un solo
  esquema).

`packages/core/src/api-types.ts` se actualiza a mano igual que hoy: tipo
`Quote`, `QuoteRequest`, y `discount_total` en los totales.

### Widget

- `packages/widget/src/api.ts`: `createQuote(body)`.
- Máquina del checkout: al pasar de Datos a Resumen el widget pide la
  cotización. Mientras espera, el Resumen muestra «Calculando el total…» y el
  botón de pagar está deshabilitado. Con la respuesta, el Resumen muestra las
  líneas y los totales de la cotización, y «Pagar» envía `expected_total`
  igual a `quote.total`.
- La cotización se guarda en el estado junto con una huella de lo que se
  cotizó (productos, cantidades y método). Al volver al Resumen con la misma
  huella no se pide otra vez; si la huella cambió, se pide de nuevo.
- Errores de la cotización:
  - `cart_invalid` → el mismo tratamiento que hoy tiene al crear el pedido
    (paso del carrito con las líneas marcadas y «Actualizar carrito»);
  - `shipping_method_unavailable` → el mismo tratamiento que hoy (recargar la
    configuración y volver a Datos);
  - red, `429` o `5xx` → en el Resumen, «No pudimos calcular el total. Revisa
    tu conexión.» con el botón «Reintentar». No se puede pagar.
- `total_changed` al crear el pedido se mantiene igual: muestra el detalle
  nuevo y pide confirmación.
- `expectedTotal` desaparece de `packages/core` junto con sus pruebas (la
  función deja de existir; no es una prueba que se salta). `ReviewView` deja
  de leer `config.shipping.delivery.cost` para el total. El texto del método
  de entrega en el paso Datos («Despacho a domicilio ($3.990)») sigue saliendo
  de la configuración.
- Textos nuevos en `texts.ts`. Se informa el tamaño del widget antes y
  después (ADR-0013, punto 13).

### Archivos

| Archivo | Cambio |
|---|---|
| `internal/feature/order/pricing/pricing.go` y su prueba | `Compute`, `DiscountTotal` |
| `internal/feature/order/service.go`, `request.go`, `handler_public.go`, `dto.go`, `dto_panel.go`, `repository_postgres.go`, `model.go` | cotización y `discount_total` |
| `internal/feature/order/migrations/350_order_discount.sql` | nuevo |
| `internal/feature/publicapi/routes.go` (y donde se arma `Routes`) | ruta y límite |
| `internal/platform/config/config.go`, `.env.example` | variable nueva |
| `internal/feature/ordermail/view.go`, `internal/feature/webhook/*` | campo nuevo |
| `docs/contracts/public-api.openapi.yaml`, `docs/webhooks.md` | contrato y documentación |
| `packages/core/src/api-types.ts`, `checkout.ts` | tipos; se va `expectedTotal` |
| `packages/widget/src/api.ts`, `checkout-machine.ts`, `checkout-runner.ts`, `ui/ReviewView.tsx`, `texts.ts` | cotización en el Resumen |
| `examples/astro-basic/e2e/` | la compra de punta a punta sigue pasando |

## Risks / Trade-offs

- **Una petición más antes de pagar.** Es el costo de que el total sea uno
  solo. La huella evita repetirla al ir y volver entre pasos.
- **Cotización y pedido pueden discrepar** si el catálogo cambia entre las dos
  peticiones. Para eso sigue existiendo `total_changed`.
- **Restricción nueva `total >= 1`.** Hoy se cumple siempre (precio mínimo 1,
  cantidad mínima 1). Si la migración fallara en una base existente, hay un
  pedido con total 0 que no debería existir: no se relaja la restricción, se
  informa.
- **`discount_total` obligatorio en el contrato.** Quien valide las respuestas
  contra el esquema anterior con propiedades adicionales prohibidas fallaría.
  No hay integraciones en producción.
