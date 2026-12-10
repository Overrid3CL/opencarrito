# Tasks

> Antes de empezar: `f1b-06-cupones` debe estar en `main`. Lee el
> [ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md),
> puntos 4, 10, 11, 12 y 13, y el
> [ADR-0011](../../../docs/adr/0011-procedencia-del-codigo.md) sobre datos de
> referencia.

## 1. Comunas

- [ ] 1.1 Obtener la lista de una fuente oficial pública y anotar en el
      archivo la fuente, la URL y la fecha. Si no se puede alcanzar ninguna,
      detenerse y avisar. No copiar la lista de otro repositorio o paquete.
- [ ] 1.2 `internal/platform/comunacl` con las funciones del diseño.
- [ ] 1.3 Pruebas del diseño (cantidad, códigos, regiones, nombres plegados
      únicos por región, cantidad por región). Si una cantidad por región no
      coincide con la fuente, vale la fuente: se corrige la prueba y se
      informa en el PR.
- [ ] 1.4 Pruebas de `Find` y `Fold`: cada escenario de «Búsqueda tolerante
      por nombre».
- [ ] 1.5 Ruta `GET /api/public/v1/comunas`, con su prueba y en el contrato.

## 2. Comuna en pedidos y cotizaciones

- [ ] 2.1 `request.go`: la comuna se resuelve con `comunacl.Find`; se guarda
      el nombre oficial y `comuna_code`.
- [ ] 2.2 `QuoteRequest.shipping.address {region, comuna}`.
- [ ] 2.3 Pruebas: cada escenario de «La comuna de un despacho pertenece a
      su región».
- [ ] 2.4 Revisar las pruebas y los datos de ejemplo existentes que usan una
      comuna inventada y cambiarlos por una real de su región. No se relaja
      ninguna comprobación.

## 3. Peso

- [ ] 3.1 Migración `367_catalog_weight.sql`; modelo, repositorio,
      validación, `sameProduct`, `GET`, `docs/openapi.yaml`.
- [ ] 3.2 `core`: `data-item-weight` e `Item.weight`.
- [ ] 3.3 Astro: `scan.ts`, `merge.ts` (conflicto `weight`), versión menor,
      guía.
- [ ] 3.4 Pruebas: cada escenario de «Peso de los productos».
- [ ] 3.5 Panel: peso en la página Catálogo.

## 4. Zonas

- [ ] 4.1 Migraciones `365_store_shipping_mode.sql` y
      `366_shipping_zones.sql`.
- [ ] 4.2 Feature `internal/feature/shipping`: modelo, repositorio (toda
      consulta con `org_id`), servicio (crear, editar, eliminar, listar,
      resolver destino), validaciones y límites.
- [ ] 4.3 Modo de despacho en la tienda, con sus dos reglas.
- [ ] 4.4 Pruebas del servicio: cada escenario de «Zonas de despacho»,
      «Modo de despacho de la tienda» y «Zona de un destino»; aislamiento.
- [ ] 4.5 Registrar la feature y sus migraciones.

## 5. Cálculo

- [ ] 5.1 `pricing.Shipping` con modo y zona; peso; elección de tarifa;
      `WeightGrams` y `ZoneName` en el resultado.
- [ ] 5.2 Pruebas de tabla: cada escenario de «Tarifa por peso», más el
      límite exacto de cada tramo y un carrito de varias líneas.
- [ ] 5.3 `zoneReader` en `order`; `Service.Quote` resuelve la zona.
- [ ] 5.4 `shipping_destination_unavailable` en la cotización y en el
      pedido, en el orden del diseño.
- [ ] 5.5 Migración `368_order_shipping_zone.sql`; guardar y leer zona y
      peso.
- [ ] 5.6 `Config.shipping.delivery {enabled, mode, cost}`.
- [ ] 5.7 Contrato público actualizado.
- [ ] 5.8 Pruebas del handler: `specs/pedidos` y `specs/api-publica`.

## 6. Panel

- [ ] 6.1 `/settings/shipping`: modo, lista de zonas, formulario de zona,
      eliminar. Entrada en `settings-nav.ts`.
- [ ] 6.2 Nota en el costo fijo de la página Tienda.
- [ ] 6.3 Auditoría: constantes, `RecordTx`, etiquetas.
- [ ] 6.4 Detalle del pedido: zona y peso.
- [ ] 6.5 Pruebas de handler y de las páginas.

## 7. Widget

- [ ] 7.1 Anotar el tamaño antes de empezar.
- [ ] 7.2 `api.ts`: `getComunas`. Carga única por visita.
- [ ] 7.3 `DetailsView`: selector de comuna dependiente de la región, con
      etiqueta; estados de carga y de error.
- [ ] 7.4 Etiqueta del método en modo por zonas.
- [ ] 7.5 Cotización con región y comuna; huella.
- [ ] 7.6 `shipping_destination_unavailable`: volver a Datos con el mensaje.
- [ ] 7.7 Pruebas: «Selector de comuna en el checkout» y «Despacho por zona
      en el widget».
- [ ] 7.8 Anotar el tamaño después. Si supera 25 000 bytes, detenerse y
      avisar.

## 8. Mostrar

- [ ] 8.1 Correo al comerciante: zona y peso.
- [ ] 8.2 Cuerpo de `order.paid`: `shipping_zone`, `shipping_weight_grams`,
      `shipping_address.comuna_code`; golden y `docs/webhooks.md`.

## 9. De punta a punta

- [ ] 9.1 `web/e2e/shipping.spec.ts`: crear dos zonas, activar el modo,
      intentar repetir una comuna.
- [ ] 9.2 Tienda de ejemplo: pesos en los productos; compra a una comuna con
      zona y ver el costo en el Resumen; comuna sin zona.

## 10. Listo

- [ ] 10.1 `make lint && make test`.
- [ ] 10.2 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 10.3 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 10.4 E2E del panel y de la tienda de ejemplo.
- [ ] 10.5 En el PR: fuente y fecha de la lista de comunas; tamaño del
      widget antes y después; capturas de la página Despacho, del formulario
      de zona, del paso Datos con el selector y del Resumen.
- [ ] 10.6 `openspec validate f1b-07-despacho-por-zona --strict`.
- [ ] 10.7 CI en verde.
