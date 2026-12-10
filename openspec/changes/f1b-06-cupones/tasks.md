# Tasks

> Antes de empezar: `f1b-05-variantes` debe estar en `main`. Lee el
> [ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md),
> puntos 4, 5, 7, 8 y 11.

## 1. Feature `coupon`

- [ ] 1.1 Migración `360_coupons.sql` con el SQL del diseño.
- [ ] 1.2 Modelo, repositorio (toda consulta con `org_id`) y servicio:
      crear, editar, habilitar, deshabilitar, listar, buscar por código,
      leer con bloqueo dentro de una transacción.
- [ ] 1.3 Normalización y validación del código y de los campos.
- [ ] 1.4 Registrar la feature y sus migraciones donde se registran las
      demás.
- [ ] 1.5 Pruebas del servicio y prueba de aislamiento entre organizaciones.

## 2. Cálculo

- [ ] 2.1 `pricing.Input.Coupon` y `pricing.Result.Coupon`; las cuatro
      reglas del diseño.
- [ ] 2.2 Pruebas de tabla: cada escenario de «Descuento del cupón» y de
      «Cupón que no se aplica», más: 1 %, 100 % con despacho, subtotal 1.

## 3. Cotización y pedido

- [ ] 3.1 Migración `361_order_coupon.sql`.
- [ ] 3.2 Repositorio de `order`: contar usos; guardar y leer `coupon_id` y
      `coupon_code`.
- [ ] 3.3 `couponReader` en `order`; `Service.Quote` evalúa si el cupón está
      disponible y lo pasa a `Compute`.
- [ ] 3.4 `Create` con cupón: bloqueo, conteo, cálculo, comparación e
      inserción en una sola transacción.
- [ ] 3.5 `request.go`: campo `coupon` en pedidos y cotizaciones.
- [ ] 3.6 `coupon_invalid` en `writeCreateError`, en el orden del diseño.
- [ ] 3.7 `coupon` en el pedido público y en la cotización.
- [ ] 3.8 Contrato público actualizado.
- [ ] 3.9 Pruebas del handler: cada escenario de `specs/cupones` que pasa
      por la API pública y los de `specs/pedidos`.
- [ ] 3.10 Prueba de concurrencia: tope 1, dos `Create` a la vez contra la
      base real; uno crea y el otro recibe `coupon_invalid`. Se corre con
      `-race` y se repite al menos 20 veces dentro de la prueba.
- [ ] 3.11 Pruebas del tope: pedido vencido, pedido cancelado, modo de
      prueba.

## 4. Panel

- [ ] 4.1 Permiso `coupon.manage` en `legacyAdminKeys`; prueba de permisos.
- [ ] 4.2 Rutas, handlers y DTO de la lista, el alta, la edición y
      habilitar o deshabilitar.
- [ ] 4.3 `usageReader`: usos por cupón en modo real y de prueba.
- [ ] 4.4 Páginas `web/pages/Coupons/` y entrada «Cupones» en la navegación.
- [ ] 4.5 Auditoría con `RecordTx`; constantes y etiquetas.
- [ ] 4.6 Detalle del pedido: fila «Descuento».
- [ ] 4.7 Pruebas de handler y de las páginas.

## 5. Widget

- [ ] 5.1 Anotar el tamaño antes de empezar.
- [ ] 5.2 `core`: `coupon` en la petición de cotización, en el pedido y en
      la huella; tipos.
- [ ] 5.3 Máquina: aplicar, quitar, cupón que deja de aplicar al cambiar el
      carrito, `coupon_invalid` al crear el pedido.
- [ ] 5.4 `ReviewView`: enlace, campo con etiqueta, «Aplicar», fila
      «Descuento», «Quitar», mensajes.
- [ ] 5.5 Pruebas de cada escenario de «Cupón en el Resumen del widget».
- [ ] 5.6 Anotar el tamaño después. Si supera 25 000 bytes, detenerse y
      avisar.

## 6. Mostrar el descuento

- [ ] 6.1 Correos al comprador y al comerciante: fila «Descuento», solo si
      hay.
- [ ] 6.2 Cuerpo de `order.paid`: `coupon`; golden y `docs/webhooks.md`.

## 7. De punta a punta

- [ ] 7.1 `web/e2e/coupons.spec.ts`: crear un cupón, verlo en la lista,
      deshabilitarlo.
- [ ] 7.2 Tienda de ejemplo: comprar con un cupón y ver el descuento en el
      Resumen y en el detalle del pedido del panel.

## 8. Listo

- [ ] 8.1 `make lint && make test`.
- [ ] 8.2 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 8.3 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 8.4 E2E del panel y de la tienda de ejemplo.
- [ ] 8.5 En el PR: tamaño del widget antes y después; capturas de la lista
      de cupones, del formulario, del Resumen con descuento y del detalle
      del pedido.
- [ ] 8.6 `openspec validate f1b-06-cupones --strict`.
- [ ] 8.7 CI en verde.
