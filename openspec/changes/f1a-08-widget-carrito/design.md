# Design

## Context

`f0-03-workspace-js` dejó `packages/core` (TypeScript sin `lib: dom`) y
`packages/widget` (Vite, un IIFE en `static/widget/opencarrito.js`, límite de
25 000 bytes gzip, `window.Opencarrito = { version }` y el evento
`opencarrito:ready`). Este change llena ambos paquetes.

Todo el código, los estilos y los textos se escriben desde cero para este
proyecto. No se toma nada de otros carritos (ADR-0011).

## Goals / Non-Goals

**Goals:**
- Reglas del carrito y de los atributos en `core`, probadas sin navegador y
  reutilizables por la integración de Astro.
- Un widget que funcione en sitios con navegación del lado del cliente sin
  volver a inicializarse.

**Non-Goals:**
- Llamadas al servidor.
- Animaciones elaboradas, temas, modo oscuro automático.

## Decisions

### `packages/core/src/`

```
index.ts          reexporta todo
item.ts           parseItemAttributes, validateItem
cart.ts           operaciones puras sobre Cart
money.ts          formatCLP
storage.ts        serialize / deserialize
item.test.ts  cart.test.ts  money.test.ts  storage.test.ts
```

```ts
// item.ts
export type Item = {
  id: string
  name: string
  price: number        // entero, pesos
  url?: string         // tal como viene; quien llama resuelve URLs relativas
  image?: string
  description?: string
  maxQuantity?: number
}

export type ItemProblem = { field: string; attribute: string; message: string }

export type ParseResult =
  | { ok: true; item: Item; quantity: number }
  | { ok: false; problems: ItemProblem[] }

/** attrs: { 'data-item-id': '…', … }. Valores ausentes = undefined. */
export function parseItemAttributes(attrs: Record<string, string | undefined>): ParseResult

/** Misma validación para un objeto ya armado (API JavaScript). */
export function validateItem(input: unknown, quantity?: unknown): ParseResult

export const ITEM_ID_PATTERN = /^[A-Za-z0-9._:-]{1,100}$/
export const MAX_QUANTITY = 999
export const MAX_PRICE = 999_999_999_999
export const MAX_LINES = 100
```

Tabla de atributos:

| Atributo | Campo | Regla |
|---|---|---|
| `data-item-id` | `id` | obligatorio; `ITEM_ID_PATTERN` |
| `data-item-name` | `name` | obligatorio; recortado; 1 a 200 |
| `data-item-price` | `price` | obligatorio; `^[0-9]{1,12}$`; valor ≥ 1 |
| `data-item-url` | `url` | opcional; ≤ 2000 |
| `data-item-image` | `image` | opcional; ≤ 2000 |
| `data-item-description` | `description` | opcional; recortado; ≤ 1000 |
| `data-item-quantity` | `quantity` | opcional; `^[0-9]{1,3}$`; 1 a 999; por defecto 1 |
| `data-item-max-quantity` | `maxQuantity` | opcional; `^[0-9]{1,3}$`; 1 a 999 |

Estas reglas coinciden con las del catálogo del servidor (`f1a-02`). Si cambian
en un lado, cambian en el otro.

```ts
// cart.ts
export type Line = Item & { quantity: number }
export type Cart = { lines: Line[] }
export type CartResult = { cart: Cart; capped?: { id: string; max: number }; full?: true }

export const emptyCart: Cart
export function addItem(cart: Cart, item: Item, quantity: number): CartResult
export function setQuantity(cart: Cart, id: string, quantity: number): CartResult
export function removeItem(cart: Cart, id: string): Cart
export function count(cart: Cart): number
export function subtotal(cart: Cart): number

// money.ts
export function formatCLP(amount: number): string   // 12990 → "$12.990"

// storage.ts
export const STORAGE_VERSION = 1
export function storageKey(publicKey: string): string   // "opencarrito:cart:v1:<publicKey>"
export function serialize(cart: Cart): string
export function deserialize(raw: string | null): Cart   // nunca lanza; descarta líneas inválidas
```

Todas las funciones de `cart.ts` devuelven objetos nuevos; no mutan su entrada.
`formatCLP` no usa `Intl` (su salida varía entre motores): arma el texto a mano.

### `packages/widget/src/`

```
main.ts            arranque; idempotente
settings.ts        lectura y validación de OpencarritoSettings
store.ts           estado del carrito + persistencia + sincronización entre pestañas
events.ts          emisor de eventos
api.ts             construcción de window.Opencarrito
dom.ts             delegación de clics, contadores, MutationObserver
texts.ts           todos los textos visibles, en español de Chile
ui/mount.ts        #opencarrito-root, shadow root, estilos
ui/App.tsx         panel (Preact)
ui/CartView.tsx    lista de líneas y subtotal
ui/focus.ts        foco atrapado, Escape, devolver foco
ui/styles.css      importado como texto (?inline) e inyectado en el shadow root
```

**Arranque (`main.ts`):**

1. Si `window.Opencarrito?.cart` ya existe → no hacer nada (segunda carga).
2. Leer la configuración. `apiUrl` por defecto:
   `new URL(document.currentScript.src).origin` (capturar `currentScript` de
   forma síncrona al inicio del archivo).
3. Si la clave no cumple `^pk_(test|live)_[A-Za-z0-9]{24}$` →
   `console.error('[opencarrito] …')`, `window.Opencarrito = { version, ready: false }`,
   emitir `opencarrito:ready` y terminar.
4. Crear el store, la API, montar la interfaz (cerrada), activar `dom.ts`,
   dejar `ready: true` y emitir `opencarrito:ready`.

**Store:**

- Estado: `{ cart: Cart, open: boolean, notice?: string }`.
- Cada cambio: guardar con `serialize` (dentro de `try`/`catch`), emitir
  eventos, volver a dibujar y actualizar contadores.
- Escucha `window.addEventListener('storage', …)` filtrando por la clave; al
  recibirlo recarga el carrito y emite solo `cart.changed`.
- Si `localStorage` lanza al leer o escribir → modo memoria, sin más intentos.

**Delegación (`dom.ts`):**

- Un solo `document.addEventListener('click', …)`.
  `event.target.closest('.opencarrito-add-item')` → leer atributos con
  `getAttribute` → `parseItemAttributes`. Si el elemento es `<a>` o está dentro
  de un `<form>`, `event.preventDefault()`.
- `url` e `image` relativas se resuelven con `new URL(valor, location.href).href`.
- `closest('.opencarrito-checkout')` → abrir el panel.
- Contadores: `querySelectorAll` al cambiar el carrito; y un `MutationObserver`
  sobre `document.body` (`childList`, `subtree`) que, agrupado con
  `requestAnimationFrame`, vuelve a escribirlos cuando el sitio inserta nodos.
  Solo se escribe `textContent` cuando el valor cambió, para no provocar
  nuevas mutaciones.

**Interfaz:**

- `ui/mount.ts`: crea `<div id="opencarrito-root">` al final de `<body>` si no
  existe, le pone `style.setProperty('all', 'initial', 'important')`,
  `attachShadow({ mode: 'open' })`, inserta `<style>` con `styles.css` y monta
  Preact dentro de un contenedor `<div class="oc-root">`.
- **Aislamiento en dos capas.** `:host { all: initial; }` sigue siendo la
  primera regla, pero **no alcanza**: una regla del sitio que llegue al `div`
  anfitrión (por ejemplo `* { font-size: 40px }`) le gana a `:host`, y el panel
  hereda ese valor. Por eso:
  1. El anfitrión lleva `all: initial !important` en línea (lo pone `mount.ts`).
     Un estilo en línea con `!important` le gana a cualquier regla del sitio,
     incluido `div { display: none !important }`.
  2. La segunda regla de la hoja es
     `.oc-root { all: initial; display: block; color: var(--oc-color-text, #111827); font-family: var(--oc-font-family, system-ui, sans-serif); font-size: 16px; line-height: 1.45; }`.
     Los selectores del sitio no entran al shadow root, así que nada puede
     pisar esta regla, y `all: initial` corta lo que venga heredado del anfitrión.
     Las propiedades tipográficas que antes iban en `:host` van aquí.
- **Sin `rem`.** `rem` se mide contra el `font-size` de `<html>` del sitio
  (`html { font-size: 62.5% }` es habitual) y deforma el panel. La hoja usa
  `px`, o `em` relativos a los 16 px de `.oc-root`.
- Las variables `--oc-*` se leen con `var(--oc-color-primary, #111827)` etc.,
  de modo que el sitio las define en `:root` o en `#opencarrito-root`
  (`all: initial` no borra las propiedades personalizadas).
- Panel lateral derecho, ancho máximo 420 px, 100 % en pantallas angostas, con
  un velo detrás. `role="dialog"`, `aria-modal="true"`, `aria-label="Carrito de compras"`.
- Al abrir: guardar `document.activeElement`, `document.documentElement.style.overflow = 'hidden'`,
  foco al botón «Cerrar». Al cerrar: restaurar ambos.
- Sin imágenes propias: los iconos son SVG en línea dibujados para este
  proyecto (cerrar, más, menos, basurero). La imagen del producto se muestra si
  `image` existe, con `loading="lazy"` y `alt=""`.
- «Continuar» emite `checkout.started`. En este change no hace nada más;
  `f1a-09` conecta el checkout en ese punto mediante una función interna
  `store.startCheckout()` que aquí queda vacía.

**API (`api.ts`):**

```ts
type OpencarritoAPI = {
  version: string
  ready: boolean
  cart: {
    items(): Line[]
    count(): number
    subtotal(): number
    add(item: Item, quantity?: number): void   // no abre el panel
    setQuantity(id: string, quantity: number): void
    remove(id: string): void
    clear(): void
    open(): void
    close(): void
  }
  events: { on(name: EventName, fn: (payload: unknown) => void): () => void }
}
```

Los eventos se entregan dentro de `try`/`catch` por cada función; el error se
escribe con `console.error('[opencarrito] error en un manejador de eventos', e)`.

**Textos (`texts.ts`):** un objeto `es` con todas las cadenas. Ningún
componente lleva texto literal. Lista mínima: «Carrito de compras», «Cerrar»,
«Tu carrito está vacío», «Subtotal», «Continuar», «Modo de prueba»,
«Máximo {n} unidades», «No caben más productos en el carrito», «Aumentar
cantidad de {nombre}», «Disminuir cantidad de {nombre}», «Quitar {nombre}».

### Pruebas

- `core`: vitest sin DOM. Tablas con todos los escenarios de «Validación de los
  atributos» y «Operaciones del carrito».
- `widget`: vitest con jsdom y `@testing-library/preact`. Para consultar dentro
  del shadow root usar `document.getElementById('opencarrito-root')!.shadowRoot!`.
  jsdom no aplica CSS: los escenarios «Estilos agresivos del sitio» y «Color de
  marca» se prueban en `f1a-10` con Playwright; aquí se comprueba que la primera
  regla de la hoja es `:host { all: initial`, que existe la regla `.oc-root`
  y empieza por `all: initial`, que la hoja no contiene la unidad `rem`, que
  los colores usan `var(--oc-…)`, que el contenedor montado tiene la clase
  `oc-root` y que el anfitrión tiene `all: initial` en línea con prioridad
  `important` (`host.style.getPropertyPriority('all')`).

### Tamaño

Presupuesto del change: `opencarrito.js` ≤ 14 000 bytes gzip, para dejar espacio
al checkout. `check-size.mjs` sigue con el límite global de 25 000; el número
medido se informa en el PR.

### Archivos

- **Crea:** los listados arriba y sus tests.
- **Modifica:** `packages/core/src/index.ts`, `packages/widget/src/main.ts`,
  `packages/widget/package.json` (dependencias), `bun.lock`.
- **No modifica:** nada fuera de `packages/`.

## Risks / Trade-offs

- **`all: initial`** en el anfitrión y en `.oc-root` corta la herencia, incluida
  la tipografía del sitio. El comerciante la recupera con `--oc-font-family`.
- **El aislamiento se comprobó en Chromium** con el CSS del escenario «Estilos
  agresivos del sitio» y con uno más duro (`* { font-size: 40px !important;
  text-transform: uppercase !important }`, `div { display: none !important }`,
  `html` a 40 px): con las dos capas y sin `rem` el panel mide lo mismo que en
  una página limpia. Solo con `:host { all: initial }` el botón «Continuar»
  pasaba de 47 a 82 px de alto.
- **`MutationObserver` en todo el documento** tiene costo en sitios que mutan
  mucho. Se agrupa por cuadro y solo consulta dos selectores.
- **El precio mostrado es el del HTML**, que puede no coincidir con el
  catálogo. El servidor decide (ADR-0005) y el checkout lo muestra (`f1a-09`).
- **`localStorage` es por origen:** `www.tienda.cl` y `tienda.cl` tienen
  carritos distintos. El comerciante debe redirigir a un solo host.
