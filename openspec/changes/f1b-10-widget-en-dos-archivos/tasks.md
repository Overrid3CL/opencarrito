# Tasks

> Antes de empezar: `f1b-05-variantes` debe estar en `main`. Lee el
> [ADR-0014](../../../docs/adr/0014-widget-en-dos-archivos.md) y el
> [ADR-0010](../../../docs/adr/0010-widget.md).
>
> No muevas ni renombres archivos fuente existentes del widget.

## 1. Medir

- [x] 1.1 Anotar el tamaño de `opencarrito.js` antes, con
      `node scripts/check-size.mjs`.

## 2. Contrato y checkout

- [x] 2.1 `src/checkout-contract.ts`: `CHECKOUT_CONTRACT`, `CheckoutDeps`,
      `CheckoutModule`. Solo datos, funciones y elementos del DOM.
- [x] 2.2 `src/checkout-entry.ts`: monta los pasos Datos, Resumen y
      Resultado con su runner en el contenedor recibido; compara el
      contrato; se registra en `window.__opencarritoCheckout`.
- [x] 2.3 Aviso de versión distinta con «Recargar».

## 3. Entrada

- [x] 3.1 `src/checkout-loader.ts` con la dirección derivada de la entrada,
      carga compartida, reintento y función de carga inyectable.
- [x] 3.2 `main.ts`, `ui/App.tsx`, `ui/mount.ts`: la entrada deja de
      importar el checkout; el panel reserva el contenedor donde se monta.
- [x] 3.3 Carga en segundo plano al abrir el panel con productos.
- [x] 3.4 «Continuar»: cargado, cargando («Cargando…») y fallo
      («Reintentar»).
- [x] 3.5 Vuelta de la pasarela: «Cargando…», Resultado, fallo.
- [x] 3.6 `destroy()` desmonta también el checkout.
- [x] 3.7 Foco, título del diálogo e indicador de pasos igual que antes.

## 4. Compilación y tamaños

- [x] 4.1 Dos salidas IIFE autocontenidas; `static/widget/` queda con los
      dos archivos y `.gitkeep`.
- [x] 4.2 `check-size.mjs`: los dos archivos con sus límites (18 000 y
      25 000); conserva la forma `archivo límite`.
- [x] 4.3 Reparto de textos y estilos para cumplir los límites.
- [x] 4.4 Anotar los dos tamaños después. Si la entrada supera 18 000,
      detenerse e informar qué ocupa el espacio.

## 5. Pruebas

- [x] 5.1 Las pruebas de interfaz existentes pasan sin cambiar lo que
      afirman.
- [x] 5.2 Cargador: dirección, carga compartida, fallo y reintento,
      `scriptSource` nulo.
- [x] 5.3 Interfaz: cada escenario de `specs/widget-checkout` y de
      «Contrato entre los dos archivos».
- [x] 5.4 Compilado: dos archivos y ninguno más; la entrada no contiene
      textos del checkout; límites.
- [x] 5.5 `internal/platform/server/static_test.go`: el segundo archivo.
- [x] 5.6 Punta a punta en `examples/astro-basic`: no se pide el checkout
      al cargar la página; sí al abrir el carrito con un producto; una sola
      vez.
- [x] 5.7 El montaje real de `/static/` aplica las cabeceras de caché (arreglo
      de `StripPrefix`).

## 6. Documentación

- [x] 6.1 `README.md` y guías que digan «un solo archivo».
- [x] 6.2 Nota en `docs/adr/0010-widget.md` que remite al ADR-0014.
- [x] 6.3 Línea sobre política de seguridad de contenido en la guía de
      instalación.

## 7. Listo

- [x] 7.1 `make lint && make test`.
- [x] 7.2 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [x] 7.3 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [x] 7.4 E2E del panel y de la tienda de ejemplo.
- [x] 7.5 `openspec validate f1b-10-widget-en-dos-archivos --strict`.
- [x] 7.6 En el PR: tamaño antes; tamaños después de los dos archivos;
      campos finales de `CheckoutDeps`.
- [ ] 7.7 CI en verde.
