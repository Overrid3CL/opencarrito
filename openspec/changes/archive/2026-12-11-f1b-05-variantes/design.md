# Design

## Context

- Un producto del catálogo es `id`, `name`, `price`, `url`, `image_url`,
  `description`, `max_quantity`. La sincronización rechaza campos
  desconocidos y compara con `sameProduct` para contar `unchanged`.
- Una línea de la petición es `{id, quantity}`. `pricing` trata dos líneas
  con el mismo `id` como `duplicated`.
- En el navegador, `packages/core` identifica una línea por `id`
  (`addItem`, `setQuantity`, `removeItem`) y `storage.deserialize`
  reconstruye el carrito pasando cada línea guardada por `validateItem`.
- `packages/astro` lee una lista fija de atributos (`scan.ts`) y detecta
  contradicciones de `name`, `price` y `maxQuantity` entre botones del mismo
  producto (`merge.ts`).
- Después de `f1b-04-cotizacion`, todo cálculo pasa por `pricing.Compute` y
  el Resumen del widget muestra la cotización.

Reglas que vienen del
[ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md): puntos
4.1 (precio unitario), 9 (línea = producto + opciones), 10 (el catálogo es la
fuente) y 11 (el pedido guarda lo elegido).

## Goals / Non-Goals

**Goals**

- Declarar opciones una vez (en el botón) y que lleguen al catálogo por la
  sincronización.
- Que el comprador no pueda pagar sin haber elegido.
- Que el pedido muestre lo elegido aunque el catálogo cambie después.

**Non-Goals**

- Texto libre, opciones opcionales, stock o peso por combinación.
- Un selector de opciones en la página del sitio: eso lo construye el
  comerciante y nos avisa con `data-item-selected`.

## Decisions

### Forma de una opción

La misma en todas las capas, con los nombres de la API:

```json
[
  { "name": "Talla", "values": [
      { "name": "S", "price_delta": 0 },
      { "name": "M", "price_delta": 0 },
      { "name": "XL", "price_delta": 2000 } ] },
  { "name": "Estampado", "values": [
      { "name": "Sin estampado", "price_delta": 0 },
      { "name": "Con estampado", "price_delta": 3000 } ] }
]
```

Reglas, iguales en el servidor y en `packages/core`:

- 0 a 5 opciones por producto; 1 a 50 valores por opción.
- `name` de opción y de valor: 1 a 50 caracteres después de recortar
  espacios, sin caracteres de control. Se comparan exactos (mayúsculas y
  tildes cuentan).
- Nombres de opción únicos dentro del producto; nombres de valor únicos
  dentro de la opción.
- `price_delta`: entero, puede ser negativo, entre −999 999 999 999 y
  999 999 999 999. Si falta vale 0.
- Con la combinación más barata el precio unitario debe ser al menos 1, y con
  la más cara no puede superar 999 999 999 999. Se comprueba al sincronizar.
- El orden de las opciones y de los valores es el orden en que se muestran.

### Sintaxis en el HTML

Sintaxis propia, en JSON. No se toma la sintaxis de atributos de ningún otro
producto (ADR-0011).

```html
<button class="opencarrito-add-item"
  data-item-id="poleron-gris" data-item-name="Polerón gris" data-item-price="24990"
  data-item-options='[{"name":"Talla","values":["S","M","L",{"name":"XL","price_delta":2000}]}]'
  data-item-selected='{"Talla":"M"}'>
```

- En `data-item-options`, un valor puede escribirse como cadena (`"S"`,
  modificador 0) o como objeto (`{"name":"XL","price_delta":2000}`). `core`
  lo normaliza a la forma completa.
- `data-item-selected` es un objeto `{opción: valor}`. Puede ser parcial. Un
  nombre de opción o un valor que no existe en `data-item-options` hace el
  botón inválido.
- En Astro se escribe `data-item-options={JSON.stringify(opciones)}`. Probado:
  `node-html-parser`, que usa `scan.ts`, decodifica las comillas escapadas
  (`&quot;`) y el JSON se lee bien.
- Un JSON ilegible o que no cumple las reglas hace el botón inválido, con el
  error de consola que nombra `data-item-options` o `data-item-selected`,
  igual que los demás atributos.

### Catálogo

- Migración `internal/feature/catalog/migrations/355_catalog_options.sql`:

  ```sql
  ALTER TABLE catalog_products
      ADD COLUMN IF NOT EXISTS options JSONB NOT NULL DEFAULT '[]'::jsonb;
  ```

- `catalog.Product` gana `Options []Option` (`Option{Name, Values []OptionValue}`,
  `OptionValue{Name string; PriceDelta int64}`). `PriceDelta` es un `int64` con
  signo (un modificador puede ser negativo; `amount.Minor` no admite
  negativos). La suma con el precio base se hace con comprobación de rango y
  el resultado es un `amount.Minor`.
- `PUT /api/v1/catalog`: `products[i].options` opcional. Errores con la ruta
  del campo: `products[i].options[j].name`,
  `products[i].options[j].values[k].price_delta`, etc. La regla de precio
  mínimo y máximo se informa en `products[i].options`.
- `sameProduct` compara las opciones, incluido el orden: reordenar cuenta
  como `updated`.
- `GET /api/v1/catalog` devuelve `options` (arreglo vacío si no hay).
- `docs/openapi.yaml` se actualiza.
- Panel, página Catálogo: bajo el nombre del producto, una línea por opción
  («Talla: S, M, L, XL (+$2.000)»).

### Petición, cálculo y errores

Ítem de `POST /quotes` y `POST /orders`:

```json
{ "id": "poleron-gris", "quantity": 2, "options": { "Talla": "XL", "Estampado": "Con estampado" } }
```

- `options` es opcional; objeto de hasta 5 cadenas de hasta 50 caracteres.
  Otra forma es `422 validation_failed` con la clave `items[i].options`.
- `pricing.Line` gana `Options map[string]string`. `pricing.PricedLine` gana
  `Options []ChosenOption` (`{Name, Value, PriceDelta}`), en el orden de las
  opciones del producto.
- Precio unitario = `Price` + suma de los `PriceDelta` elegidos.

`pricing.Compute` evalúa cada producto en el orden de su primera aparición:

1. No está en el catálogo → un `not_found`.
2. Por cada línea: falta elegir una opción, sobra una opción o el valor no
   existe → `options_invalid` para esa línea.
3. Dos líneas con las mismas opciones → un `duplicated` (en la primera).
4. Si no hubo problemas antes y la suma de cantidades de sus líneas supera
   `max_quantity` → un `max_quantity_exceeded`.

Cada problema lleva `index`: la posición en `items` de la primera línea
afectada. `error.items` va ordenado por `index`. Un producto sin opciones se
comporta igual que hoy.

### Pedido

- Migración `internal/feature/order/migrations/356_order_item_options.sql`:

  ```sql
  ALTER TABLE order_items
      ADD COLUMN IF NOT EXISTS options JSONB NOT NULL DEFAULT '[]'::jsonb;
  ```

  Guarda `[{"name","value","price_delta"}]`. `unit_price` ya incluye los
  modificadores, así que la restricción `total = unit_price * quantity` no
  cambia.
- `OrderItem` del contrato gana `options` (siempre presente, `[]` si no hay).
  Lo mismo en la cotización y en `error.preview`.

### Contrato público

- Ítem de `QuoteRequest` y `CreateOrderRequest`: propiedad `options`. Se quita
  la frase «No se admite el mismo id dos veces» y se reemplaza por «No se
  admite la misma combinación de `id` y `options` dos veces».
- `OrderItem.options`.
- `CartInvalidError`: `code` gana `options_invalid`; propiedad nueva `index`.
- Descripción de `duplicated` actualizada.

### `packages/core`

- `item.ts`: `Item.options?: ItemOption[]`; `parseItemAttributes` y
  `validateItem` leen `data-item-options` / `options` y
  `data-item-selected` / `selected`, y normalizan los valores escritos como
  cadena.
- `cart.ts`:
  - `Line` gana `selected: Record<string, string>` (vacío si el producto no
    tiene opciones; puede estar incompleto) y `key: string`.
  - `lineKey(id, options, selected)`: el `id` solo si el producto no tiene
    opciones; si tiene, `id + "#" + JSON` del arreglo de valores elegidos en
    el orden de las opciones, con `null` donde falta
    (`poleron-gris#["XL",null]`). `#` no puede aparecer en un `id`.
  - `addItem` busca por clave. `setQuantity` y `removeItem` reciben la clave.
  - `selectOption(cart, key, opción, valor)`: cambia lo elegido. Si la línea
    queda igual a otra, se funden sumando cantidades.
  - Tope: la suma de las líneas de un mismo `id` no puede superar el máximo
    del producto.
  - `unitPrice(line)`: precio base + modificadores de lo elegido. `subtotal`
    lo usa.
  - `isComplete(cart)`: todas las líneas tienen todas sus opciones elegidas.
- `storage.ts`: sin cambio de versión. `deserialize` ya revalida cada línea;
  se extiende para restaurar `options` y `selected`. Un carrito guardado
  antes de este change se lee igual (líneas sin opciones).
- `checkout.ts`: `buildOrderRequest`, la petición de cotización y la huella
  incluyen `options` por línea. `applyPreview` y `applyCartProblems` ubican
  la línea por posición (`index`), no por `id`.

### Widget

- `dom.ts`: lee los dos atributos nuevos.
- `CartView`: bajo el nombre de la línea, un `<select>` por opción con su
  `<label>`. Primera entrada deshabilitada «Elige {opción}» cuando no hay
  nada elegido. Cada valor muestra su modificador si no es 0:
  «XL (+$2.000)», «XS (−$1.000)».
- El precio de la línea usa `unitPrice`.
- «Continuar» con alguna opción sin elegir: no avanza, muestra «Elige las
  opciones de cada producto» y lleva el foco al primer selector pendiente.
- Resumen: cada línea muestra lo elegido («Talla: XL · Estampado: Con
  estampado») debajo del nombre, tomado de la cotización.
- `options_invalid` (el catálogo cambió sus opciones): la línea se marca con
  «Esta combinación ya no está disponible» y «Actualizar carrito» la quita.
- API de JavaScript: `add(producto, cantidad)` acepta `options` y `selected`
  en el producto; `items()` devuelve `key` y `selected` en cada línea;
  `setQuantity` y `remove` reciben la clave de la línea (para un producto sin
  opciones la clave es su `id`, así que nada cambia para quien ya los usa).
- Tamaño: informar antes y después (ADR-0013, punto 13).

### Astro

- `scan.ts`: agrega `data-item-options` a la lista. `data-item-selected` no
  se sincroniza.
- `merge.ts`: nuevo campo de conflicto `options` (comparación profunda de la
  forma normalizada, con orden). El producto sincronizado lleva `options`
  solo si tiene alguna.
- `packages/astro/package.json`: versión `0.2.0`. No se publica en este
  change.
- `docs/guia-astro.md`: sección «Opciones (talla, color)».

### Dónde más se muestra

| Lugar | Qué |
|---|---|
| Panel, detalle del pedido | lo elegido bajo el nombre de cada línea |
| Correos al comprador y al comerciante | «Talla: XL · Estampado: Con estampado» bajo cada línea (texto escapado) |
| Cuerpo de `order.paid` | `options` en cada ítem, después de `quantity`; golden y `docs/webhooks.md` |

### Tienda de ejemplo

Un producto nuevo en `examples/astro-basic/src/data/products.ts` con dos
opciones (una con modificador), su botón con `data-item-options` y una
prueba de punta a punta: elegir en el carrito, pagar, y ver lo elegido en el
detalle del pedido del panel.

### Archivos

| Archivo | Cambio |
|---|---|
| `internal/feature/catalog/{model,service,repository_postgres,dto,handler}.go` | opciones |
| `internal/feature/catalog/migrations/355_catalog_options.sql` | nuevo |
| `internal/feature/order/pricing/pricing.go` | opciones en líneas y problemas |
| `internal/feature/order/{request,service,dto,dto_panel,repository_postgres}.go` | opciones |
| `internal/feature/order/migrations/356_order_item_options.sql` | nuevo |
| `internal/feature/ordermail/*`, `internal/feature/webhook/*` | mostrar lo elegido |
| `docs/contracts/public-api.openapi.yaml`, `docs/openapi.yaml`, `docs/webhooks.md`, `docs/guia-astro.md` | contrato y guías |
| `packages/core/src/{item,cart,storage,checkout,api-types}.ts` | opciones y clave de línea |
| `packages/widget/src/{dom,store,main,checkout-machine}.ts`, `ui/{CartView,ReviewView}.tsx`, `texts.ts` | selectores |
| `packages/astro/src/{scan,merge}.ts`, `package.json` | extracción |
| `web/pages/` (catálogo y detalle del pedido) | mostrar |
| `examples/astro-basic/` | producto y prueba |

## Risks / Trade-offs

- **JSON dentro de un atributo es incómodo de escribir a mano.** Se eligió
  igual: no hay que inventar ni mantener una sintaxis propia de texto, los
  errores son los de JSON y en Astro sale de `JSON.stringify`. La guía trae
  un ejemplo para copiar.
- **El comprador elige dentro del carrito, no en la página.** Es lo que cabe
  sin un componente nuevo. Quien quiera un selector en la página lo hace y
  usa `data-item-selected`.
- **`duplicated` cambia de significado.** Declarado en el ADR-0013, punto 12.
- **Tamaño del widget.** Estimación: 1 000 a 1 500 bytes. Si no cabe, el
  change se detiene.
- **Una opción declarada en el botón pero no sincronizada** (sitio sin la
  integración de Astro, catálogo desactualizado) da `options_invalid` al
  cotizar. Es el comportamiento correcto: el catálogo manda.
