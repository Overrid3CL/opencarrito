# Tasks

Ten abierto `docs/contracts/public-api.openapi.yaml` mientras trabajas. Todo
nombre de campo y código de error sale de ahí.

## 0. Correcciones de la revisión

La revisión ejecutó el widget en Chromium contra el servidor local con la
pasarela simulada. Funcionan: compra aprobada, doble clic (un solo pedido y un
solo pago), precio cambiado en el HTML, carrito inválido, retiro en tienda,
anulación, errores de red, 429, 500, `gateway_error`, clave inválida, eventos y
el aislamiento de estilos (65 elementos del paso Datos y 34 del Resumen
idénticos en una página limpia y en una hostil con `dir="rtl"`). Fallan cuatro
cosas; cada arreglo de abajo se probó en el navegador antes de escribirlo. Los
135 tests actuales siguen pasando con los cuatro defectos presentes: ninguno
los cubre, por eso cada tarea pide su test.

- [x] 0.1 Mezclar `main` en la rama.
- [x] 0.2 **El widget no arranca si su script se carga en `<head>`** (lo que
      recomienda `design.md`): `Cannot read properties of null (reading
      'appendChild')` en `ui/mount.ts`, y `dom.ts` haría lo mismo con
      `observer.observe(document.body, …)`. No hay panel, ni
      `opencarrito:ready`, ni `window.Opencarrito`. En `main.ts`:
      `takeOrderTokenFromUrl()` se sigue ejecutando de inmediato (el token
      MUST salir de la URL antes que cualquier otro script) y el resto del
      arranque espera a que exista `document.body` (`DOMContentLoaded`, una
      sola vez). La guarda contra la doble carga se evalúa otra vez al
      arrancar de verdad. Test en `main.test.ts`: con `document.body` nulo no
      lanza, quita el token de la URL y, tras `DOMContentLoaded`, monta y
      emite `opencarrito:ready`.
- [x] 0.3 **«Intentar de nuevo» tras un pago rechazado deja el panel vacío.**
      Al volver de la pasarela la página es nueva y `state.config` es `null`;
      `RETRY_PAY` pasa a `review` y llama a `PAY`, que sale sin hacer nada
      porque no hay configuración, y `App` no dibuja el Resumen sin ella.
      `RETRY_PAY` MUST seguir la tabla de `design.md`: lleva a `review` y
      **no** inicia el pago solo. Si no hay configuración: `loading-config`
      con `reloadConfigReason: 'retry'` y `fetchConfig`; al llegar, `review`
      con `normalizeShipping` y `defaultGateway`. Si la configuración falla,
      vuelve a `result-failed` con el aviso de conexión (que `ResultView` MUST
      mostrar). `RETRY_PAY` fuera de `result-failed` no hace nada.
- [x] 0.4 `CONFIG_FAILED` MUST dejar `reloadConfigReason` en `null`. Hoy queda
      puesto y la siguiente configuración que llega se interpreta con el
      motivo viejo.
- [x] 0.5 Tests de 0.3 y 0.4 en `checkout-machine.test.ts`, partiendo de
      `initialCheckoutState` **sin** `config` y con pedido pendiente:
      `LOAD_RESULT` → pedido `pending_payment` con pago `failed` →
      `RETRY_PAY` → efecto `fetchConfig` → `CONFIG_LOADED` → `review` con
      configuración → `PAY` produce `createPayment` y no `createOrder`. Otro
      con `CONFIG_FAILED`. Y uno en `checkout-ui.test.tsx` que pulse «Intentar
      de nuevo» y encuentre las líneas y el botón «Pagar».
- [x] 0.6 **Los mensajes de error propios no aparecen con un correo como
      `ana@`.** El `<form>` de `DetailsView` usa la validación nativa del
      navegador: `type="email"` bloquea el envío, sale el globo del navegador
      en su idioma y `validateCheckout` no llega a ejecutarse, así que tampoco
      se ven los errores de teléfono, RUT o nombre. Agregar `noValidate` al
      `<form>`. Test: con `ana@` se muestra «El correo no es válido».
- [x] 0.7 **El foco no va al primer campo con error** (escenario «Campos
      obligatorios vacíos»). `focusFirstError` tiene dos fallas: lee
      `fieldErrors` de antes del envío y usa `document.getElementById`, que no
      ve dentro del shadow root. Reemplazarla por un efecto que, cuando
      cambia `fieldErrors` y hay errores, enfoca el primer
      `[aria-invalid="true"]` buscado desde el propio `<form>` (con `ref`).
      Test con el componente montado dentro de un shadow root.
- [x] 0.8 Las etiquetas de Teléfono y RUT dicen «(opcional)», igual que
      Complemento.
- [x] 0.9 La tarea 4.3 la hizo la revisión (por eso se conocen estos
      defectos) y se repite al revisar de nuevo. Márcala con esa nota; no
      hace falta Postgres en tu máquina.
- [ ] 0.10 Repetir 4.1, 4.2 y 4.6.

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
- [x] 3.2 `ui/Field.tsx`, `ui/Notice.tsx`, `ui/Steps.tsx`.
- [x] 3.3 `ui/DetailsView.tsx`. Tests de «Configuración de la tienda» y «Datos
      del comprador».
- [x] 3.4 `ui/ReviewView.tsx`. Tests de «Resumen antes de pagar», «Crear el
      pedido e iniciar el pago», «El total cambió», «El carrito no se puede
      vender», «Datos rechazados por el servidor», «Errores al iniciar el pago» y
      «Errores de red y de límite».
- [x] 3.5 `ui/ResultView.tsx`. Tests de «Resultado al volver de la pasarela» con
      temporizadores simulados (`vi.useFakeTimers`).
- [x] 3.6 Tests de «Navegación entre pasos».
- [x] 3.7 Eventos `order.created`, `order.paid`, `order.failed` en `events.ts`,
      con test de que ningún evento incluye el token.
- [x] 3.8 `ui/styles.css`: agregar `direction: ltr` a la regla `.oc-root`.
      `all: initial` no restablece `direction` (CSS la excluye de `all`), así
      que un sitio con `direction: rtl` invierte el panel. En la prueba hecha
      en Chromium (26 propiedades sobre los 51 elementos del panel) fue la única
      que entró desde el sitio. En el test «Estilos agresivos del sitio»,
      comprobar que la regla `.oc-root` la contiene. Las
      reglas nuevas de este change no usan `rem` (ese test ya lo impide).

## 4. Listo

- [x] 4.1 Desde la raíz: `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [x] 4.2 Pegar en el PR la línea de `check-size.mjs` (≤ 25 000).
- [x] 4.3 Comprobación manual contra el servidor local con la pasarela simulada:
      una compra aprobada, una rechazada con reintento, y una con el precio
      cambiado a mano en el HTML. Capturas de cada pantalla de resultado en el PR.
      (Hecha por la revisión del PR; se repite al revisar de nuevo.)
- [x] 4.4 `grep -rniE "snipcart" packages/` no devuelve nada.
- [x] 4.5 `openspec validate f1a-09-widget-checkout --strict`.
- [x] 4.6 CI en verde.
