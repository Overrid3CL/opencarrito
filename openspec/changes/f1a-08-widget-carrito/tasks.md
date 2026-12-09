# Tasks

## 0. Aislamiento de estilos (corrección del diseño, después de la sección 4)

- [x] 0.1 `src/ui/mount.ts`: `all: initial !important` en línea sobre
      `#opencarrito-root` y contenedor `<div class="oc-root">`, según «Interfaz»
      de `design.md`.
- [ ] 0.2 `src/ui/styles.css`: regla `.oc-root` como segunda regla, con la
      tipografía que estaba en `:host`; ninguna unidad `rem`.
- [ ] 0.3 Tests de `design.md` → «Pruebas»: regla `.oc-root`, hoja sin `rem`,
      clase del contenedor y prioridad `important` del estilo en línea.
- [ ] 0.4 Volver a medir el tamaño y pegar la línea de `check-size.mjs` en el PR.

## 1. Núcleo puro (`packages/core`)

- [x] 1.1 `src/money.ts` y test: `0`, `990`, `12990`, `1234567`, `999999999999`.
- [x] 1.2 `src/item.ts` y test: `parseItemAttributes` y `validateItem` con la
      tabla de `design.md` y los escenarios de «Validación de los atributos».
- [x] 1.3 `src/cart.ts` y test: los cinco escenarios de «Operaciones del carrito»
      y que ninguna función muta su entrada (congelar con `Object.freeze`).
- [x] 1.4 `src/storage.ts` y test: ida y vuelta, JSON corrupto, versión
      desconocida, líneas inválidas descartadas.
- [x] 1.5 `src/index.ts` reexporta todo. `tsc --noEmit` pasa sin `lib: dom`.

## 2. Estado y API (`packages/widget`)

- [x] 2.1 Agregar `preact` y `@testing-library/preact`. Configurar JSX de Preact
      en `tsconfig.json` y `vite.config.ts`.
- [x] 2.2 `src/settings.ts` y test: escenarios de «Configuración del widget».
- [x] 2.3 `src/events.ts` y test: registro, cancelación, función que lanza,
      nombre desconocido.
- [x] 2.4 `src/store.ts` y test: escenarios de «Persistencia en el navegador»
      (simular el evento `storage` y un `localStorage` que lanza).
- [x] 2.5 `src/api.ts` y test: requisitos «Lectura del carrito», «Modificación
      del carrito» y «Abrir y cerrar el panel».

## 3. Página

- [x] 3.1 `src/dom.ts` y test: escenarios de «Botón de compra declarado con
      atributos» y «Elementos del sitio que el widget actualiza».
- [x] 3.2 `src/main.ts`: arranque idempotente. Tests «Doble carga», «Un solo
      contenedor» y que los escenarios de `f0-03` (`version`, un solo
      `opencarrito:ready`) siguen pasando.

## 4. Interfaz

- [x] 4.1 `src/texts.ts`.
- [x] 4.2 `src/ui/styles.css` y `src/ui/mount.ts`. Test de la primera regla y de
      las seis variables `--oc-*`.
- [x] 4.3 `src/ui/CartView.tsx` y `src/ui/App.tsx`. Tests de «Panel del carrito».
- [x] 4.4 `src/ui/focus.ts`. Tests de «Accesibilidad del panel».
- [x] 4.5 Test «Sin peticiones al cargar»: espiar `fetch` y `XMLHttpRequest`.

## 5. Listo

- [x] 5.1 Desde la raíz: `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [x] 5.2 Pegar en el PR la línea que imprime `check-size.mjs`. Debe ser ≤ 14 000.
- [x] 5.3 `make test` (el servidor sigue sirviendo el widget).
- [x] 5.4 Comprobación manual: página HTML suelta con tres botones, abierta con el
      servidor local. Captura del panel con productos y captura navegando solo con teclado.
- [x] 5.5 `grep -rniE "snipcart" packages/` no devuelve nada.
- [x] 5.6 `openspec validate f1a-08-widget-carrito --strict`.
- [x] 5.7 CI en verde.
