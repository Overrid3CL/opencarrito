# Tasks

> Antes de empezar: `f1b-06-cupones` y `f1b-09-comunas` deben estar en
> `main`. Lee el
> [ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md),
> puntos 4, 10, 11, 12 y 13. La lista de comunas, su validación en el pedido
> y el selector del widget ya existen: este change no los vuelve a hacer.
>
> Presupuesto del widget: desde `f1b-10-widget-en-dos-archivos`
> ([ADR-0014](../../../docs/adr/0014-widget-en-dos-archivos.md)) hay dos
> archivos con su propio límite: la entrada 18 000 bytes y el checkout
> 25 000. `f1b-10` debe estar en `main` antes de empezar.

## 1. El destino en la cotización

- [x] 1.1 `QuoteRequest.shipping.address {region, comuna}`, validado con la
      misma función que usa el pedido.
- [x] 1.2 Pruebas: cada escenario de «La comuna de un despacho pertenece a
      su región» que habla de la cotización.

## 2. Peso

- [x] 2.1 Migración `367_catalog_weight.sql`; modelo, repositorio,
      validación, `sameProduct`, `GET`, `docs/openapi.yaml`.
- [x] 2.2 `core`: `data-item-weight` e `Item.weight`.
- [x] 2.3 Astro: `scan.ts`, `merge.ts` (conflicto `weight`), versión menor,
      guía.
- [x] 2.4 Pruebas: cada escenario de «Peso de los productos».
- [x] 2.5 Panel: peso en la página Catálogo.

## 3. Zonas

- [x] 3.1 Migraciones `365_store_shipping_mode.sql` y
      `366_shipping_zones.sql`.
- [x] 3.2 Feature `internal/feature/shipping`: modelo, repositorio (toda
      consulta con `org_id`), servicio (crear, editar, eliminar, listar,
      resolver destino), validaciones y límites.
- [x] 3.3 Modo de despacho en la tienda, con sus dos reglas.
- [x] 3.4 Pruebas del servicio: cada escenario de «Zonas de despacho»,
      «Modo de despacho de la tienda» y «Zona de un destino»; aislamiento.
- [x] 3.5 Registrar la feature y sus migraciones.

## 4. Cálculo

- [x] 4.1 `pricing.Shipping` con modo y zona; peso; elección de tarifa;
      `WeightGrams` y `ZoneName` en el resultado.
- [x] 4.2 Pruebas de tabla: cada escenario de «Tarifa por peso», más el
      límite exacto de cada tramo y un carrito de varias líneas.
- [x] 4.3 `zoneReader` en `order`; `Service.Quote` resuelve la zona.
- [x] 4.4 `shipping_destination_unavailable` en la cotización y en el
      pedido, en el orden del diseño.
- [x] 4.5 Migración `368_order_shipping_zone.sql`; guardar y leer zona y
      peso.
- [x] 4.6 `Config.shipping.delivery {enabled, mode, cost}`.
- [x] 4.7 Contrato público actualizado.
- [x] 4.8 Pruebas del handler: `specs/pedidos` y `specs/api-publica`.

## 5. Panel

- [x] 5.1 `/settings/shipping`: modo, lista de zonas, formulario de zona,
      eliminar. Entrada en `settings-nav.ts`.
- [x] 5.2 Nota en el costo fijo de la página Tienda.
- [x] 5.3 Auditoría: constantes, `RecordTx`, etiquetas.
- [x] 5.4 Detalle del pedido: zona y peso.
- [x] 5.5 Pruebas de handler y de las páginas.

## 6. Widget

- [x] 6.1 Anotar el tamaño antes de empezar.
- [x] 6.2 Etiqueta del método en modo por zonas.
- [x] 6.3 Cotización con región y comuna; huella.
- [x] 6.4 `shipping_destination_unavailable`: volver a Datos con el mensaje.
- [x] 6.5 Pruebas: «Despacho por zona en el widget».
- [x] 6.6 Anotar el tamaño de cada archivo después. Si alguno supera su
      límite (ADR-0014), detenerse y avisar.

## 7. Mostrar

- [x] 7.1 Correo al comerciante: zona y peso.
- [x] 7.2 Cuerpo de `order.paid`: `shipping_zone` y
      `shipping_weight_grams`; golden y `docs/webhooks.md`.

## 8. De punta a punta

- [x] 8.1 `web/e2e/shipping.spec.ts`: crear dos zonas, activar el modo,
      intentar repetir una comuna.
- [x] 8.2 Tienda de ejemplo: pesos en los productos; compra a una comuna con
      zona y ver el costo en el Resumen; comuna sin zona.

## 9. Listo

- [x] 9.1 `make lint && make test`.
- [x] 9.2 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [x] 9.3 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [x] 9.4 E2E del panel y de la tienda de ejemplo.
- [ ] 9.5 En el PR: tamaño del widget antes y después; capturas de la
      página Despacho, del formulario de zona y del Resumen.
      (Los tamaños quedaron en el PR 91; las capturas no se adjuntaron: lo
      que muestran se comprobó en navegador y está descrito en el PR.)
- [x] 9.6 `openspec validate f1b-07-despacho-por-zona --strict`.
- [x] 9.7 CI en verde.
