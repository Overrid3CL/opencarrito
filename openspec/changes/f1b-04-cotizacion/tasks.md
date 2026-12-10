# Tasks

> Antes de empezar: `f1b-01-acciones-pedido` y `f1b-02-webhook-pedido-pagado`
> deben estar en `main`. Lee el
> [ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md).
> Este change no cambia ningún total: si una prueba existente de totales
> empieza a dar otro número, el error está en el change.

## 0. Dos pruebas intermitentes de `main` (antes de todo lo demás)

Las dos fallan a veces en `main` sin que nadie las haya tocado. Se arreglan
aquí porque este change cambia el paso Datos → Resumen y las volvería más
frecuentes. No se sube ningún reintento ni tiempo de espera, y no se ignora
ningún error: se quita la causa.

- [ ] 0.1 `examples/astro-basic/e2e/helpers.ts`, `fillDetails`: el
      localizador `getByRole('heading', { name: 'Datos' })` encuentra dos
      títulos cuando la configuración ya cargó (el del encabezado del panel
      y el del paso), y Playwright falla por modo estricto. Hoy pasa solo si
      se evalúa mientras el paso todavía dice «Cargando…». Esperar el título
      del paso (`h2.oc-step-title` con el texto «Datos»), que es además lo
      que garantiza que el formulario existe.
      Evidencia: job `e2e-shop` del 2026-12-10 sobre el commit `6b7534d`
      (`order-actions.spec.ts` y `shop.spec.ts`, «resolved to 2 elements»).
- [ ] 0.2 Revisar los demás localizadores de `examples/astro-basic/e2e/` y
      `web/e2e/` que busquen un título del widget por nombre: ninguno puede
      depender de en qué instante se evalúa.
- [ ] 0.3 `packages/widget`: `destroy()` quita `#opencarrito-root` del
      documento pero no desmonta el árbol de Preact (`mountWidget` hace
      `render(...)` y nadie hace `render(null, ...)`). Los efectos
      pendientes siguen vivos y, si corren cuando la prueba ya terminó,
      fallan con `ReferenceError: document is not defined` en
      `src/ui/App.tsx`. `mountWidget` devuelve cómo desmontar y `destroy()`
      lo llama antes de quitar el nodo.
      Evidencia: job `test` del 2026-12-10 sobre el commit `fc01f99`
      (`src/main.test.ts`, «2 errors» con 142 pruebas en verde).
- [ ] 0.4 Prueba en `packages/widget`: con el panel abierto, después de
      `destroy()` ningún efecto ni suscripción del árbol vuelve a ejecutarse
      (un cambio en el store no vuelve a renderizar).
- [ ] 0.5 El arquitecto no pudo reproducir 0.3 en local (12 corridas de
      `src/main.test.ts`, 0 fallos): depende de cuánto tarde en cerrarse el
      entorno. Si después del arreglo el error vuelve a aparecer en CI,
      detenerse y avisar en el issue con el registro.

## 1. Calculadora

- [ ] 1.1 `pricing.Compute(Input) (Result, []ItemProblem, error)` y
      `Totals.DiscountTotal` como dice el diseño.
- [ ] 1.2 Reescribir las pruebas de `CheckCart` y `Total` contra `Compute`,
      conservando cada caso. Ninguna se borra.
- [ ] 1.3 `CheckCart` y `Total` dejan de usarse fuera del paquete.

## 2. Datos

- [ ] 2.1 Migración `350_order_discount.sql` con el SQL del diseño.
- [ ] 2.2 El repositorio escribe y lee `discount_total`.
- [ ] 2.3 Prueba: no se puede insertar un pedido con `discount_total` mayor
      que `subtotal`, ni con `total` 0.

## 3. Cotización en el servidor

- [ ] 3.1 `Service.Quote`; `Create` calcula llamando a `Quote`.
- [ ] 3.2 Prueba de tabla: `Create` con `expected_total` igual al total de
      `Quote` crea el pedido con los mismos totales.
- [ ] 3.3 `parseQuote`, compartiendo la validación de `items` y de
      `shipping.method` con `parseCreate`.
- [ ] 3.4 `PublicHandler.Quote`, la ruta en `publicapi` y el límite
      `PUBLIC_QUOTE_RATE_LIMIT_PER_MIN` (config, `.env.example`).
- [ ] 3.5 Pruebas del handler: cada escenario de `specs/cotizacion`.
- [ ] 3.6 Prueba: después de N cotizaciones el contador de pedidos no avanzó
      y no hay filas nuevas en `orders`.
- [ ] 3.7 Prueba de aislamiento: un producto de otra organización da
      `not_found`.

## 4. Salidas y contrato

- [ ] 4.1 `discount_total` en el pedido público y en `error.preview`.
- [ ] 4.2 `discountTotal` en el DTO del panel y en la vista de los correos
      (sin cambios visibles).
- [ ] 4.3 `discount_total` en el cuerpo de `order.paid`, después de
      `shipping_total`; actualizar el golden y `docs/webhooks.md`.
- [ ] 4.4 Contrato: `OrderTotals.discount_total`, `POST /quotes`,
      `QuoteRequest`, `Quote`; `preview` referencia `Quote`.
- [ ] 4.5 `packages/core/src/api-types.ts` al día con el contrato.

## 5. Widget

- [ ] 5.1 Anotar el tamaño del widget antes de empezar.
- [ ] 5.2 `createQuote` en `api.ts`.
- [ ] 5.3 Máquina: cotizar al pasar a Resumen, huella para no repetir, y los
      tres tratamientos de error del diseño.
- [ ] 5.4 `ReviewView` muestra la cotización; «Calculando el total…»;
      «Reintentar».
- [ ] 5.5 Quitar `expectedTotal` de `packages/core` y sus usos.
- [ ] 5.6 Pruebas de la máquina y de la vista para cada escenario de
      `specs/widget-checkout`.
- [ ] 5.7 Las pruebas existentes de `total_changed` y `cart_invalid` al crear
      el pedido siguen pasando sin relajarlas.
- [ ] 5.8 Anotar el tamaño después. Si supera 25 000 bytes, detenerse y
      avisar.

## 6. De punta a punta

- [ ] 6.1 `examples/astro-basic/e2e`: la compra completa sigue pasando; se
      agrega la comprobación de que el Resumen muestra el total antes de
      pagar y de que se envió `POST /quotes`.

## 7. Listo

- [ ] 7.1 `make lint && make test`.
- [ ] 7.2 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 7.3 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 7.4 E2E del panel y de la tienda de ejemplo.
- [ ] 7.5 En el PR: tamaño del widget antes y después, y una captura del
      Resumen.
- [ ] 7.6 `openspec validate f1b-04-cotizacion --strict`.
- [ ] 7.7 CI en verde.
