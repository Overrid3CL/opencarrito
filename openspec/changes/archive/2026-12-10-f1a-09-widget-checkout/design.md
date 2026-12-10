# Design

## Context

`f1a-08` dejó el store del carrito, el panel, la API JavaScript y un punto de
conexión vacío (`store.startCheckout()`), que se llama al pulsar «Continuar».
El servidor expone el contrato completo de
`docs/contracts/public-api.openapi.yaml` desde `f1a-04`.

Los nombres de campos y los códigos de error se copian del contrato, no de
este documento. Si difieren, manda el contrato y se avisa en el issue.

## Goals / Non-Goals

**Goals:**
- Una máquina de estados explícita: cada respuesta del servidor lleva a un
  estado con un mensaje y una acción.
- Nunca crear dos pedidos por un doble clic o un reintento.
- Nunca perder el carrito ni lo que el comprador escribió.

**Non-Goals:**
- Guardar datos del comprador entre visitas.
- Validar en el cliente todo lo que valida el servidor: se validan los errores
  frecuentes; el resto llega por `validation_failed`.

## Decisions

### `packages/core`

```
rut.ts          normalizeRut(input): string | null     (módulo 11, igual que en Go)
regions.ts      REGIONS: readonly { code: string; name: string }[]   (16, norte a sur)
api-types.ts    tipos de las respuestas y peticiones del contrato
checkout.ts     funciones puras del checkout
```

- `rut.test.ts` usa los mismos vectores que `specs/rut/spec.md` de `f0-04`.
- `regions.test.ts` lee `docs/contracts/public-api.openapi.yaml` como texto,
  extrae con una expresión regular la línea `enum: [AP, TA, …]` del esquema
  `Region` y comprueba que los códigos de `REGIONS` son los mismos y en el mismo orden.
- `api-types.ts` se escribe a mano a partir del contrato: `Config`,
  `CreateOrderRequest`, `Order`, `CreatedOrder`, `PaymentSession`,
  `ErrorBody`, `CartInvalidItem`, `OrderPreview`. Sin generador de código.

```ts
// checkout.ts
export type Customer = { email: string; name: string; phone: string; rut: string }
export type Shipping =
  | { method: 'delivery'; line1: string; line2: string; comuna: string; region: string }
  | { method: 'pickup' }

export type FieldErrors = Record<string, string>   // clave = ruta del contrato: "customer.email"

/** Validación local del paso Datos. Devuelve {} si todo está bien. */
export function validateCheckout(customer: Customer, shipping: Shipping): FieldErrors

/** Total que el widget muestra y envía como expected_total. */
export function expectedTotal(cart: Cart, config: Config, method: 'delivery' | 'pickup'): number

/** Cuerpo exacto de POST /orders. Nunca incluye precios. */
export function buildOrderRequest(cart: Cart, customer: Customer, shipping: Shipping, total: number): CreateOrderRequest

/** Huella de lo que define un pedido; si no cambia, se reutiliza el pedido ya creado. */
export function orderFingerprint(cart: Cart, customer: Customer, shipping: Shipping): string

/** Aplica error.preview al carrito: actualiza nombre y precio de cada línea. */
export function applyPreview(cart: Cart, preview: OrderPreview): Cart

/** Aplica error.items: quita not_found, ajusta max_quantity_exceeded. */
export function applyCartProblems(cart: Cart, items: CartInvalidItem[]): Cart

/** true si el valor tiene la forma de un token de pedido (43 caracteres base64url). */
export function isOrderToken(value: string): boolean
```

Reglas de `validateCheckout` (mensajes en `texts.ts` del widget; aquí solo las claves):

| Clave | Regla |
|---|---|
| `customer.email` | obligatorio; `^[^\s@]+@[^\s@]+\.[^\s@]+$`; ≤ 254 |
| `customer.name` | obligatorio tras recortar; ≤ 120 |
| `customer.phone` | opcional; sin espacios debe cumplir `^\+?[0-9]{8,15}$` |
| `customer.rut` | opcional; `normalizeRut` no nulo |
| `shipping.address.line1` | con despacho: obligatorio; ≤ 200 |
| `shipping.address.line2` | ≤ 200 |
| `shipping.address.comuna` | con despacho: obligatorio; ≤ 80 |
| `shipping.address.region` | con despacho: uno de `REGIONS` |

`buildOrderRequest` omite `phone`, `rut` y `line2` cuando están vacíos, y
`address` con retiro.

### Cliente HTTP: `packages/widget/src/http.ts`

```ts
export type ApiError =
  | { kind: 'api'; status: number; code: string; message: string; body: ErrorBody }
  | { kind: 'network' }
  | { kind: 'timeout' }

export type ApiResult<T> = { ok: true; status: number; data: T } | { ok: false; error: ApiError }

export function createClient(apiUrl: string, publicKey: string): {
  getConfig(): Promise<ApiResult<Config>>
  createOrder(body: CreateOrderRequest): Promise<ApiResult<CreatedOrder>>
  getOrder(token: string): Promise<ApiResult<Order>>
  createPayment(token: string, gateway: string, returnUrl: string): Promise<ApiResult<PaymentSession>>
}
```

- `fetch` con `mode: 'cors'`, `credentials: 'omit'`, cabeceras
  `X-Opencarrito-Key` y, con cuerpo, `Content-Type: application/json`.
- `AbortController` a los 20 segundos → `timeout`.
- Nunca lanza: todo error se devuelve como `ApiResult`.
- Una respuesta de error cuyo cuerpo no es el sobre esperado se convierte en
  `{ kind: 'api', code: 'unknown' }`.
- El token del pedido no se escribe en la consola.

### Máquina de estados: `packages/widget/src/checkout-machine.ts`

Función pura `reduce(state, event): { state, effects }`, sin `fetch` ni DOM. Un
intérprete pequeño (`checkout-runner.ts`) ejecuta los efectos y devuelve eventos.

Estados (`state.step`):

| Paso | Qué se ve |
|---|---|
| `cart` | El carrito de `f1a-08` |
| `loading-config` | «Cargando…» |
| `details` | Formulario de datos |
| `review` | Resumen y botón «Pagar» |
| `submitting` | Resumen con el botón en «Procesando…» |
| `total-changed` | Aviso, líneas nuevas, «Confirmar y pagar» |
| `cart-invalid` | Carrito con las líneas marcadas y «Actualizar carrito» |
| `redirecting` | «Te estamos llevando al medio de pago…» |
| `result-loading` | «Consultando tu pedido…» |
| `result-paid` / `result-failed` / `result-pending` / `result-timeout` / `result-expired` | Resultado |
| `blocked` | «Esta tienda no está disponible en este momento» |

Efectos: `fetchConfig`, `createOrder`, `createPayment`, `fetchOrder`,
`wait(ms)`, `navigate(url)`, `clearCart`, `saveSession`, `clearPendingOrder`,
`emit(evento, datos)`, `focusTitle`, `consoleError`.

Transiciones por respuesta (resumen; la tabla completa va en los tests):

| En | Llega | Va a | Efectos |
|---|---|---|---|
| `cart` | «Continuar» | `loading-config` o `details` si ya hay config | `fetchConfig` |
| `loading-config` | config | `details` | |
| `loading-config` | 401 / 403 | `blocked` | `consoleError` |
| `details` | «Continuar» válido | `review` | `saveSession` |
| `review` | «Pagar», hay pedido con la misma huella | `submitting` | `createPayment` |
| `review` | «Pagar», no lo hay | `submitting` | `createOrder` |
| `submitting` | pedido creado | `submitting` | `saveSession`, `emit(order.created)`, `createPayment` |
| `submitting` | `total_changed` | `total-changed` | carrito ← `applyPreview` |
| `submitting` | `cart_invalid` | `cart-invalid` | |
| `submitting` | `validation_failed` | `details` con errores | |
| `submitting` | `shipping_method_unavailable` | `loading-config` → `details` con aviso | `fetchConfig` |
| `submitting` | pago creado | `redirecting` | `navigate(redirect_url)` |
| `submitting` | `order_not_payable` | `review` con aviso | `clearPendingOrder` |
| `submitting` | `payment_in_progress` (1.ª vez) | `submitting` | `wait(1500)`, `createPayment` |
| `submitting` | `payment_in_progress` (2.ª vez) | `review` con aviso | |
| `submitting` | `gateway_unavailable` | `loading-config` → `review` | `fetchConfig` |
| `submitting` | `gateway_error`, red, tiempo, 429, otro | `review` con el mensaje | |
| `cart-invalid` | «Actualizar carrito» | `cart` | carrito ← `applyCartProblems`, `clearPendingOrder` |
| `total-changed` | «Confirmar y pagar» | `submitting` | `createOrder` con el total nuevo |
| (carga) | `opencarrito_order` válido | `result-loading` | `fetchOrder` |
| `result-loading` / `result-pending` | pedido `paid` | `result-paid` | `clearCart`, `clearPendingOrder`, `emit(order.paid)` |
| `result-loading` | `pending_payment` + pago `failed`/`cancelled`/`expired` | `result-failed` | `emit(order.failed)` |
| `result-loading` / `result-pending` | `pending_payment` + pago `pending`/`created` o sin pago | `result-pending` | `wait(3000)`, `fetchOrder` (hasta 20) |
| `result-pending` | 20 consultas | `result-timeout` | |
| `result-loading` | `expired` o `cancelled` | `result-expired` | `clearPendingOrder` |
| `result-loading` | 404 | `cart`, panel cerrado | |
| `result-failed` | «Intentar de nuevo», hay configuración | `review` | (reutiliza el pedido si sigue igual) |
| `result-failed` | «Intentar de nuevo», no hay configuración | `loading-config` → `review` | `fetchConfig` |
| `loading-config` (reintento) | la configuración falla | `result-failed` con aviso de conexión | |

En `submitting` se ignora todo clic en «Pagar» (requisito «Doble clic»).

«Intentar de nuevo» nunca inicia el pago por sí solo: lleva al Resumen y el
comprador pulsa «Pagar». Al volver de la pasarela la página se cargó de nuevo,
así que la configuración no está en memoria y hay que pedirla antes de mostrar
el Resumen. La primera versión de esta tabla no lo decía.

### Arranque

El script puede cargarse de forma síncrona en `<head>`, con `defer`, al final
de `<body>` o insertado por otro script. En el primer caso `document.body`
todavía no existe. El arranque tiene dos tiempos: quitar `opencarrito_order` de
la URL ocurre al evaluar el script; montar el panel, activar los botones y
publicar `window.Opencarrito` ocurre cuando existe `document.body`.

### Validación del formulario

El `<form>` del paso Datos lleva `noValidate`. La validación la hace
`validateCheckout`, con mensajes propios junto a cada campo; la del navegador
los taparía con globos en su idioma y solo para algunos campos.

### Lo que se guarda y dónde

| Dato | Dónde | Clave |
|---|---|---|
| Carrito | `localStorage` | la de `f1a-08` |
| Datos del comprador, entrega, pasarela elegida | `sessionStorage` | `opencarrito:checkout:v1:<publicKey>` |
| Pedido pendiente `{ token, number, total, fingerprint }` | `sessionStorage` | la misma, campo `order` |
| Tokens de resultados ya mostrados | `sessionStorage` | la misma, campo `seen` |

`sessionStorage` se borra al cerrar la pestaña (requisito «Los datos no quedan
en el navegador»). Si no está disponible, todo vive en memoria.

### Vuelta de la pasarela

En `main.ts`, después del arranque:

1. `new URL(location.href).searchParams.get('opencarrito_order')`.
2. Si existe: quitarlo con `history.replaceState(history.state, '', urlSinParametro)`
   **antes** de cualquier otra cosa, para que no quede en el historial ni en
   herramientas de analítica que se carguen después.
3. Si `isOrderToken(valor)` y no está en `seen` → evento de carga a la máquina.
4. Al llegar a `result-paid`, agregar el token a `seen` (requisito «Recarga de la
   página de resultado»).

`return_url`: `location.href` sin `opencarrito_order` y sin fragmento.

### Interfaz

Componentes nuevos en `packages/widget/src/ui/`: `Steps.tsx` (indicador
«Carrito · Datos · Resumen»), `DetailsView.tsx`, `ReviewView.tsx`,
`ResultView.tsx`, `Field.tsx` (etiqueta, control, error con
`aria-describedby` e `aria-invalid`), `Notice.tsx` (`role="alert"`).

- Cada paso tiene un `<h2 tabindex="-1">`; el efecto `focusTitle` lo enfoca.
- Formulario: `autocomplete` correcto en cada campo (`email`, `name`, `tel`,
  `address-line1`, `address-line2`, `address-level2` para la comuna),
  `inputmode="email"` / `"tel"`. La región es un `<select>`.
- Todos los textos nuevos van a `texts.ts`. Los mensajes del servidor
  (`error.message` y `error.fields`) se muestran tal como llegan: ya vienen en español.
- Con una sola pasarela no hay selector; se muestra «Pagarás con {label}».

### Eventos nuevos

| Evento | Datos |
|---|---|
| `order.created` | `{ number, total }` |
| `order.paid` | `{ number, total }` |
| `order.failed` | `{ number, reason }` (`reason` = `last_payment_status`) |

El token del pedido **no** se incluye en ningún evento: el sitio no lo necesita
y cualquier script de terceros en la página podría leerlo.

### Pruebas

- `core/checkout.test.ts`: tablas para cada función.
- `widget/checkout-machine.test.ts`: una fila de test por fila de la tabla de
  transiciones, más «Doble clic» y «Reintento sin duplicar el pedido».
- `widget/http.test.ts`: `fetch` simulado; cabeceras, tiempo agotado, cuerpo
  de error inesperado.
- `widget/ui/*.test.tsx`: cada escenario del spec que describe lo que se ve,
  con `fetch` simulado respondiendo según el contrato.
- La prueba contra un servidor real es de `f1a-10`.

### Archivos

- **Crea:** `packages/core/src/{rut,regions,api-types,checkout}.ts` y sus tests;
  `packages/widget/src/{http,checkout-machine,checkout-runner,session}.ts` y sus
  tests; `packages/widget/src/ui/{Steps,DetailsView,ReviewView,ResultView,Field,Notice}.tsx`
  y sus tests.
- **Modifica:** `packages/core/src/index.ts`,
  `packages/widget/src/{main,store,api,events,texts}.ts`,
  `packages/widget/src/ui/{App.tsx,styles.css}`.
- **No modifica:** nada fuera de `packages/`.

## Risks / Trade-offs

- **El token viaja en la URL de retorno** del sitio del comerciante. Se quita de
  inmediato, pero un script de analítica que se ejecute antes que el widget
  podría verlo. Con él solo se puede ver ese pedido e iniciar su pago. Se
  recomienda cargar el widget en `<head>`.
- **`sessionStorage` es por pestaña:** si la pasarela devuelve al comprador en
  otra pestaña, no están sus datos ni el pedido pendiente. El resultado se
  muestra igual, porque depende solo del token de la URL.
- **Validación duplicada** entre cliente y servidor: la del cliente es un
  subconjunto; el servidor decide.
- **Tamaño:** el checkout es la parte más grande del widget. Si supera los
  25 000 bytes, se avisa en el issue antes de recortar funciones o subir el límite.
