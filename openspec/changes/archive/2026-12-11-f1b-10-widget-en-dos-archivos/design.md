# Design

## Context

- `packages/widget/vite.config.ts` compila `src/main.ts` en modo biblioteca a
  un IIFE, `static/widget/opencarrito.js`, con el CSS dentro.
- `src/ui/App.tsx` dibuja todo dentro de un Shadow DOM: el panel, el paso
  Carrito (`CartView`) y los pasos del checkout (`DetailsView`, `ReviewView`,
  `ResultView`), que maneja `checkout-runner.ts` con `checkout-machine.ts`.
- `src/main.ts` guarda `document.currentScript.src` (`scriptSource`) para
  deducir `apiUrl`.
- `src/return-url.ts` detecta la vuelta desde la pasarela.
- `scripts/check-size.mjs` comprueba un archivo contra un límite; corre al
  final de `bun run build` y por eso en CI.
- El servidor sirve `static/widget/*` con `Cache-Control: public, max-age=300`
  (`internal/platform/server/static.go`).

Las decisiones de fondo están en el
[ADR-0014](../../../docs/adr/0014-widget-en-dos-archivos.md). Este documento
dice cómo se aplican.

## Goals / Non-Goals

**Goals**

- Que una página que no compra descargue solo la entrada.
- Que una diferencia de versión entre los dos archivos termine en un aviso y
  no en un error.
- Que el comprador no note el cambio en el caso normal.

**Non-Goals**

- Cambiar lo que hace o muestra algún paso.
- Dividir más (un archivo por paso), traducir, o cambiar el fragmento de
  instalación.
- Compartir Preact entre archivos.

## Decisions

### Qué va en cada archivo

| Archivo | Contenido |
|---|---|
| `opencarrito.js` (entrada, `src/main.ts`) | `settings`, `session`, `store`, `events`, `dom`, `api` (la API de JavaScript), el panel y su cabecera, `CartView` con los selectores de opciones, la detección de la vuelta de la pasarela, el cargador del checkout y los tres estados nuevos |
| `opencarrito-checkout.js` (`src/checkout-entry.ts`, nuevo) | `checkout-machine`, `checkout-runner`, `http`, `DetailsView`, `ReviewView`, `ResultView`, `Field` y lo que solo ellos usan de `packages/core` (validación de RUT y teléfono, regiones, `buildOrderRequest`, etc.) |

- Los archivos fuente existentes **no se mueven ni se renombran**: se cambia
  quién los importa. Así los changes que vienen después tocan los mismos
  archivos de siempre.
- La entrada MUST NOT importar, ni directa ni indirectamente, ningún módulo
  de la columna del checkout. Una prueba lo comprueba sobre el archivo
  compilado: `opencarrito.js` no contiene los textos «Calculando el total…»
  ni «No pudimos calcular el
  total».
- Los textos (`texts.ts`) y los estilos (`ui/styles.css`) se reparten como
  convenga para cumplir los presupuestos. El checkout puede inyectar sus
  estilos en el mismo shadow root al montarse. No debe verse un cambio de
  estilos al montarlo.

### Compilación

- Dos compilaciones de Vite en modo biblioteca, formato IIFE, cada una
  autocontenida (sin `external`). Puede ser un archivo de configuración con
  dos pasadas o dos archivos; lo que sea más simple con Vite 8.
- `emptyOutDir` solo en la primera pasada. Al terminar, `static/widget/`
  contiene `opencarrito.js`, `opencarrito-checkout.js`, `.gitkeep` y nada más.
- `bun run build` de `packages/widget` sigue siendo el único comando; termina
  comprobando los dos tamaños.

### Contrato

Un módulo nuevo, `src/checkout-contract.ts`, importado por los dos lados solo
por sus **tipos** y una constante:

```ts
export const CHECKOUT_CONTRACT = 1

export type CheckoutDeps = {
  contract: number
  // configuración, lectura y escritura del carrito, emisión de eventos,
  // cerrar el panel, volver al paso Carrito, etc.: lo que hoy recibe el
  // runner y las vistas del checkout desde App.
}

export type CheckoutModule = {
  contract: number
  mount(container: HTMLElement, deps: CheckoutDeps): { unmount(): void /* … */ }
}
```

- El implementador define los campos exactos de `CheckoutDeps` y lo que
  devuelve `mount` a partir de lo que hoy pasa `App` al runner y a las vistas.
  Regla: solo datos, funciones y elementos del DOM. Nada de componentes,
  hooks ni nodos virtuales de Preact cruza el contrato.
- El checkout se registra al ejecutarse en
  `window.__opencarritoCheckout = { contract, mount }`. Es el único nombre
  global nuevo y no es parte de la API pública (no se documenta para
  comerciantes).
- `mount` compara `deps.contract` con `CHECKOUT_CONTRACT`. Si difieren dibuja
  solo el aviso de versión y el botón «Recargar» (`location.reload()`).
- La entrada también compara `module.contract` con el suyo antes de llamar a
  `mount`; si difieren muestra el mismo aviso sin montar nada.

### Cargador

En la entrada, `src/checkout-loader.ts`:

- Dirección: `new URL('opencarrito-checkout.js', scriptSource)`. Si
  `scriptSource` es nulo: `apiUrl + '/static/widget/opencarrito-checkout.js'`.
  Se agrega `?v=` con un identificador de compilación inyectado con `define`
  (sirve contra cachés intermedias; la coherencia la da el contrato).
- `load(): Promise<CheckoutModule>`: inserta un `<script async>` en
  `document.head`; resuelve en `onload` si `window.__opencarritoCheckout`
  existe; rechaza en `onerror` o si no existe. Una carga en curso se
  comparte; una carga fallida se puede reintentar (script nuevo).
- La función que carga es inyectable para las pruebas: las pruebas de
  interfaz existentes montan el checkout importando el módulo directamente.

Cuándo se llama:

1. **Al abrir el panel con al menos una línea**: en segundo plano, sin
   mostrar nada y sin avisar si falla.
2. **«Continuar» en el Carrito**: si ya está, se monta y se pasa a Datos sin
   espera visible. Si está cargando, el botón queda deshabilitado con el
   texto «Cargando…» hasta que termine. Si falla: aviso «No pudimos cargar
   el pago. Revisa tu conexión.» y el botón pasa a «Reintentar».
3. **Vuelta de la pasarela**: la entrada abre el panel, muestra «Cargando…»
   y carga el checkout; al llegar, el checkout muestra el Resultado como hoy.
   Si falla, el mismo aviso con «Reintentar».

`destroy()` desmonta también el árbol del checkout.

### Tamaños

`scripts/check-size.mjs` comprueba los dos archivos:

| Archivo | Límite (gzip) |
|---|---|
| `opencarrito.js` | 18 000 |
| `opencarrito-checkout.js` | 25 000 |

Imprime una línea por archivo y sale con código distinto de 0 si alguno se
pasa. Sigue aceptando `archivo límite` como argumentos (lo usan sus
pruebas).

Si después de separar la entrada no baja de 18 000, el change se detiene y
se informa la medición y qué ocupa el espacio. No se sube el límite.

### Pruebas

- Las pruebas de interfaz y de punta a punta existentes pasan **sin cambiar
  lo que afirman**; solo se admite esperar a que el checkout cargue.
- Nuevas, del cargador: dirección derivada de la entrada; carga compartida;
  fallo y reintento; `scriptSource` nulo.
- Nuevas, de interfaz: continuar mientras carga; fallo con «Reintentar»;
  contrato distinto con «Recargar»; vuelta de la pasarela.
- Compilado: existen los dos archivos y ninguno más; la entrada no contiene
  textos del checkout; cada uno cumple su límite.
- Servidor: `GET /static/widget/opencarrito-checkout.js` responde 200 con
  `Cache-Control: public, max-age=300` (extender `static_test.go`).
- Punta a punta en `examples/astro-basic`: una prueba que comprueba que al
  cargar la página **no** se pidió `opencarrito-checkout.js` y que al abrir
  el carrito con un producto **sí**.

### Documentación

`README.md`, `docs/adr/0010-widget.md` (nota que remite al ADR-0014; el ADR
antiguo no se reescribe) y cualquier guía que diga «un solo archivo». Una
línea en la guía de instalación para quien use política de seguridad de
contenido: el segundo archivo sale del mismo origen.

### Archivos

| Archivo | Cambio |
|---|---|
| `packages/widget/vite.config.ts` (o dos) | dos salidas |
| `packages/widget/src/checkout-contract.ts` | nuevo |
| `packages/widget/src/checkout-loader.ts` | nuevo |
| `packages/widget/src/checkout-entry.ts` | nuevo: registra `window.__opencarritoCheckout` |
| `packages/widget/src/main.ts`, `ui/App.tsx`, `ui/mount.ts` | la entrada ya no importa el checkout |
| `packages/widget/src/texts.ts`, `ui/styles.css` | reparto y tres textos nuevos |
| `packages/widget/scripts/check-size.mjs` y su prueba | dos archivos |
| `internal/platform/server/static_test.go` | segundo archivo |
| `examples/astro-basic/e2e/` | prueba de carga bajo demanda |
| `README.md`, `docs/` | dos archivos |

## Risks / Trade-offs

- **Es una reorganización del widget justo antes de cuatro changes que lo
  tocan.** Por eso no se mueven archivos y los changes siguientes entran
  después.
- **El reparto de `App.tsx`.** Hoy un solo árbol de Preact dibuja el panel y
  los pasos. Después habrá dos árboles en el mismo shadow root: el de la
  entrada (panel, cabecera, Carrito) y el del checkout, montado en un
  contenedor dentro del panel. El foco, el título del diálogo y el indicador
  de pasos deben seguir funcionando igual; las pruebas existentes lo cubren.
- **Quien compra descarga más que hoy** (Preact dos veces). Aceptado en el
  ADR.
- **La estimación de la entrada (12 000 a 15 000 bytes) no está medida.**
