# Tasks

> Antes de empezar: `f1b-04-cotizacion` debe estar en `main`. Lee el
> [ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md),
> puntos 4, 9, 10, 11 y 13.

## 0. Arrastre de la revisión de `f1b-04-cotizacion`

Dos huecos del Resumen que la revisión de `f1b-04` encontró probando en el
navegador. No bloquearon la mezcla porque el servidor protege el cobro con
`409 total_changed`, pero el requisito «Cuándo se vuelve a cotizar» de
`widget-checkout` ya los exige.

- [ ] 0.1 Si el carrito cambia mientras el comprador está en el Resumen
      (otra pestaña o `Opencarrito.cart.add()` desde el sitio), el widget
      MUST descartar la cotización y pedir una nueva. Hoy deja en pantalla el
      total anterior y el comprador se entera con «Los precios cambiaron»
      al pagar.
- [ ] 0.2 Mientras no hay cotización (error de red, 429, 5xx o carrito
      inválido) el Resumen MUST NOT mostrar precios, subtotal ni envío
      calculados con datos locales: lista los productos con su cantidad y
      nada más. Hoy muestra el precio del botón del sitio (`$1 × 2`) y, con
      carrito inválido, un subtotal y un envío locales.
- [ ] 0.3 Pruebas de la máquina y del Resumen para 0.1 y 0.2.

## 1. Catálogo

- [ ] 1.1 Migración `355_catalog_options.sql`.
- [ ] 1.2 `catalog.Option` y `OptionValue`; lectura y escritura en el
      repositorio.
- [ ] 1.3 Validación de `options` en la sincronización, con las rutas de
      campo del diseño, incluida la regla de precio mínimo y máximo.
- [ ] 1.4 `sameProduct` compara opciones con orden.
- [ ] 1.5 `GET /api/v1/catalog` devuelve `options`; `docs/openapi.yaml`.
- [ ] 1.6 Pruebas: cada escenario de `specs/catalogo`.
- [ ] 1.7 Panel: opciones bajo el nombre en la página Catálogo.

## 2. Cálculo y pedido

- [ ] 2.1 `pricing.Line.Options`, `PricedLine.Options`, precio unitario con
      modificadores y comprobación de rango.
- [ ] 2.2 Las cuatro reglas de `Compute` en el orden del diseño, con `index`.
- [ ] 2.3 Pruebas de tabla de `Compute`: cada escenario de `specs/pedidos` y
      de «Precio con modificadores».
- [ ] 2.4 `request.go`: `items[i].options` en pedidos y cotizaciones.
- [ ] 2.5 Migración `356_order_item_options.sql`; el repositorio guarda y lee
      las opciones de cada línea.
- [ ] 2.6 `options` en el pedido público, la cotización y `error.preview`;
      `index` y `options_invalid` en `cart_invalid`.
- [ ] 2.7 Contrato público actualizado como dice el diseño.
- [ ] 2.8 Prueba: cambiar el catálogo después no altera el pedido.

## 3. `packages/core`

- [ ] 3.1 `item.ts`: leer y validar `options` y `selected`, normalizando los
      valores escritos como cadena.
- [ ] 3.2 `cart.ts`: `key`, `selected`, `lineKey`, `selectOption`, fusión de
      líneas, tope por producto, `unitPrice`, `isComplete`.
- [ ] 3.3 `storage.ts`: restaurar `options` y `selected`; un carrito anterior
      se lee igual.
- [ ] 3.4 `checkout.ts`: `options` en la petición, en la cotización y en la
      huella; `applyPreview` y `applyCartProblems` por posición.
- [ ] 3.5 `api-types.ts` al día.
- [ ] 3.6 Pruebas de cada función, incluidos un nombre con comillas y uno con
      `&`.

## 4. Widget

- [ ] 4.1 Anotar el tamaño antes de empezar.
- [ ] 4.2 `dom.ts` lee los dos atributos.
- [ ] 4.3 `CartView`: selectores con etiqueta, modificador visible, precio de
      la línea.
- [ ] 4.4 «Continuar» bloqueado con opciones pendientes; mensaje y foco.
- [ ] 4.5 `ReviewView`: lo elegido bajo cada línea.
- [ ] 4.6 `options_invalid`: mensaje y «Actualizar carrito».
- [ ] 4.7 API de JavaScript: `add` con opciones, `key` y `selected` en
      `items()`, `setQuantity` y `remove` por clave.
- [ ] 4.8 Pruebas de cada escenario de `specs/variantes` que toca al widget.
- [ ] 4.9 Anotar el tamaño después. Si supera 25 000 bytes, detenerse y
      avisar.

## 5. Astro

- [ ] 5.1 `scan.ts` lee `data-item-options`.
- [ ] 5.2 `merge.ts`: conflicto `options`; `options` en el producto.
- [ ] 5.3 Pruebas: cada escenario de `specs/integracion-astro`.
- [ ] 5.4 Versión `0.2.0`; `docs/guia-astro.md` con la sección de opciones.
- [ ] 5.5 `bun run pack:smoke` sigue pasando.

## 6. Mostrar lo elegido

- [ ] 6.1 Panel: detalle del pedido.
- [ ] 6.2 Correos al comprador y al comerciante, con prueba de escapado.
- [ ] 6.3 Cuerpo de `order.paid`: `options` por ítem; golden y
      `docs/webhooks.md`.

## 7. De punta a punta

- [ ] 7.1 Producto con dos opciones en `examples/astro-basic`.
- [ ] 7.2 Prueba: agregar, elegir en el carrito, pagar con la pasarela
      simulada y ver lo elegido en el detalle del pedido del panel.
- [ ] 7.3 Prueba: «Continuar» no avanza con una opción sin elegir.

## 8. Listo

- [ ] 8.1 `make lint && make test`.
- [ ] 8.2 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 8.3 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 8.4 E2E del panel y de la tienda de ejemplo.
- [ ] 8.5 En el PR: tamaño del widget antes y después; capturas del carrito
      con selectores, del Resumen y del detalle del pedido.
- [ ] 8.6 `openspec validate f1b-05-variantes --strict`.
- [ ] 8.7 CI en verde.
