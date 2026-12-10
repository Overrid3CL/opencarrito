# Tasks

Ten abierto `docs/contracts/public-api.openapi.yaml` mientras trabajas. Todo
nombre de campo y código de error sale de ahí.

## 1. Núcleo puro (`packages/core`)

- [x] 1.1 `src/rut.ts` y test con los vectores de
      `openspec/changes/f0-04-primitivas-comercio/specs/rut/spec.md` (o de
      `openspec/specs/rut/spec.md` si ya está archivado).
- [x] 1.2 `src/regions.ts` y test que compara con el contrato.
- [x] 1.3 `src/api-types.ts`.
- [x] 1.4 `src/checkout.ts` y test: cada función con sus casos, incluido que
      `buildOrderRequest` no produce ninguna clave `price`, `unit_price` ni `total`
      dentro de `items`.

## 2. Comunicación y estado (`packages/widget`)

- [x] 2.1 `src/http.ts` y test.
- [x] 2.2 `src/session.ts` (lectura y escritura de `sessionStorage` con respaldo
      en memoria) y test.
- [x] 2.3 `src/checkout-machine.ts` y test con la tabla completa de transiciones
      de `design.md`.
- [x] 2.4 `src/checkout-runner.ts` y test: ejecuta efectos y alimenta la máquina.
- [x] 2.5 Conectar `store.startCheckout()` y la detección de `opencarrito_order`
      en `main.ts`. Tests de «Token desconocido o mal formado» y «Recarga de la
      página de resultado».

## 3. Interfaz

- [x] 3.1 `texts.ts`: todos los textos nuevos del spec.
- [ ] 3.2 `ui/Field.tsx`, `ui/Notice.tsx`, `ui/Steps.tsx`.
- [ ] 3.3 `ui/DetailsView.tsx`. Tests de «Configuración de la tienda» y «Datos
      del comprador».
- [ ] 3.4 `ui/ReviewView.tsx`. Tests de «Resumen antes de pagar», «Crear el
      pedido e iniciar el pago», «El total cambió», «El carrito no se puede
      vender», «Datos rechazados por el servidor», «Errores al iniciar el pago» y
      «Errores de red y de límite».
- [ ] 3.5 `ui/ResultView.tsx`. Tests de «Resultado al volver de la pasarela» con
      temporizadores simulados (`vi.useFakeTimers`).
- [ ] 3.6 Tests de «Navegación entre pasos».
- [ ] 3.7 Eventos `order.created`, `order.paid`, `order.failed` en `events.ts`,
      con test de que ningún evento incluye el token.
- [ ] 3.8 `ui/styles.css`: agregar `direction: ltr` a la regla `.oc-root`.
      `all: initial` no restablece `direction` (CSS la excluye de `all`), así
      que un sitio con `direction: rtl` invierte el panel. En la prueba hecha
      en Chromium (26 propiedades sobre los 51 elementos del panel) fue la única
      que entró desde el sitio. En el test «Estilos agresivos del sitio»,
      comprobar que la regla `.oc-root` la contiene. Las
      reglas nuevas de este change no usan `rem` (ese test ya lo impide).

## 4. Listo

- [ ] 4.1 Desde la raíz: `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 4.2 Pegar en el PR la línea de `check-size.mjs` (≤ 25 000).
- [ ] 4.3 Comprobación manual contra el servidor local con la pasarela simulada:
      una compra aprobada, una rechazada con reintento, y una con el precio
      cambiado a mano en el HTML. Capturas de cada pantalla de resultado en el PR.
- [ ] 4.4 `grep -rniE "snipcart" packages/` no devuelve nada.
- [ ] 4.5 `openspec validate f1a-09-widget-checkout --strict`.
- [ ] 4.6 CI en verde.
