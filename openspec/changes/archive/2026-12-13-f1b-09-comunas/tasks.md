# Tasks

> Antes de empezar: `f1b-04-cotizacion` debe estar en `main`. Lee el
> [ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md),
> puntos 12 y 13, y el
> [ADR-0011](../../../docs/adr/0011-procedencia-del-codigo.md) sobre datos de
> referencia. Este change no usa migraciones.
>
> Presupuesto del widget: desde `f1b-10-widget-en-dos-archivos`
> ([ADR-0014](../../../docs/adr/0014-widget-en-dos-archivos.md)) hay dos
> archivos con su propio límite: la entrada 18 000 bytes y el checkout
> 25 000. `f1b-10` debe estar en `main` antes de empezar.

## 1. Comunas

- [x] 1.1 Usar la lista que entrega el arquitecto (ver «Origen de los
      datos» en el diseño) y anotar en el archivo el repositorio de origen,
      el commit, la licencia y la fecha de consulta. No descargar nada ni
      copiar código de ese repositorio.
- [x] 1.2 `internal/platform/comunacl` con las funciones del diseño.
- [x] 1.3 Pruebas del diseño (cantidad, códigos, regiones, nombres plegados
      únicos por región, cantidad por región). Si una cantidad por región no
      coincide con la lista entregada, detenerse y avisar.
- [x] 1.4 Pruebas de `Find` y `Fold`: cada escenario de «Búsqueda tolerante
      por nombre».
- [x] 1.5 Ruta `GET /api/public/v1/comunas`, con su prueba y en el contrato.

## 2. Comuna en los pedidos

- [x] 2.1 `request.go`: la comuna se resuelve con `comunacl.Find`; se guarda
      el nombre oficial y `comuna_code`.
- [x] 2.2 Pruebas: cada escenario de «La comuna de un despacho pertenece a
      su región».
- [x] 2.3 Revisar las pruebas y los datos de ejemplo existentes que usan una
      comuna inventada y cambiarlos por una real de su región. No se relaja
      ninguna comprobación.
- [x] 2.4 Contrato público actualizado (`comuna_code`, la regla de la
      comuna).

## 3. Widget

- [x] 3.1 Anotar el tamaño antes de empezar.
- [x] 3.2 `api.ts`: `getComunas`. Carga única por visita, reutilizable.
- [x] 3.3 `DetailsView`: selector de comuna dependiente de la región, con
      etiqueta; estados de carga y de error.
- [x] 3.4 Pruebas: cada escenario de «Selector de comuna en el checkout».
- [x] 3.5 Anotar el tamaño de cada archivo después. Si alguno supera su
      límite (ADR-0014), detenerse y avisar.

## 4. Mostrar

- [x] 4.1 Cuerpo de `order.paid`: `shipping_address.comuna_code`; golden y
      `docs/webhooks.md`.

## 5. De punta a punta

- [x] 5.1 Tienda de ejemplo y E2E del panel: las compras eligen la comuna
      del selector.

## 6. Listo

- [x] 6.1 `make lint && make test`.
- [x] 6.2 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [x] 6.3 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [x] 6.4 E2E del panel y de la tienda de ejemplo.
- [ ] 6.5 En el PR: origen, commit y fecha de la lista de comunas; tamaño del
      widget antes y después; captura del paso Datos con el selector.
      (Origen, commit, fecha y tamaños quedaron en el PR 87; la captura no
      se adjuntó: el selector se comprobó en navegador y el resultado está
      descrito en el PR.)
- [x] 6.6 `openspec validate f1b-09-comunas --strict`.
- [x] 6.7 CI en verde.
