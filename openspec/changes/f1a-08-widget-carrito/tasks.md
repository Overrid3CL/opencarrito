# Tasks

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
- [ ] 2.4 `src/store.ts` y test: escenarios de «Persistencia en el navegador»
      (simular el evento `storage` y un `localStorage` que lanza).
- [ ] 2.5 `src/api.ts` y test: requisitos «Lectura del carrito», «Modificación
      del carrito» y «Abrir y cerrar el panel».

## 3. Página

- [ ] 3.1 `src/dom.ts` y test: escenarios de «Botón de compra declarado con
      atributos» y «Elementos del sitio que el widget actualiza».
- [ ] 3.2 `src/main.ts`: arranque idempotente. Tests «Doble carga», «Un solo
      contenedor» y que los escenarios de `f0-03` (`version`, un solo
      `opencarrito:ready`) siguen pasando.

## 4. Interfaz

- [ ] 4.1 `src/texts.ts`.
- [ ] 4.2 `src/ui/styles.css` y `src/ui/mount.ts`. Test de la primera regla y de
      las seis variables `--oc-*`.
- [ ] 4.3 `src/ui/CartView.tsx` y `src/ui/App.tsx`. Tests de «Panel del carrito».
- [ ] 4.4 `src/ui/focus.ts`. Tests de «Accesibilidad del panel».
- [ ] 4.5 Test «Sin peticiones al cargar»: espiar `fetch` y `XMLHttpRequest`.

## 5. Listo

- [ ] 5.1 Desde la raíz: `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 5.2 Pegar en el PR la línea que imprime `check-size.mjs`. Debe ser ≤ 14 000.
- [ ] 5.3 `make test` (el servidor sigue sirviendo el widget).
- [ ] 5.4 Comprobación manual: página HTML suelta con tres botones, abierta con el
      servidor local. Captura del panel con productos y captura navegando solo con teclado.
- [ ] 5.5 `grep -rniE "snipcart" packages/` no devuelve nada.
- [ ] 5.6 `openspec validate f1a-08-widget-carrito --strict`.
- [ ] 5.7 CI en verde.
