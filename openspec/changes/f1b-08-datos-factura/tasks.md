# Tasks

> Antes de empezar: `f1b-09-comunas` debe estar en `main`.
> Este change no toca la calculadora: ningún total cambia.
>
> Presupuesto del widget: desde `f1b-10-widget-en-dos-archivos`
> ([ADR-0014](../../../docs/adr/0014-widget-en-dos-archivos.md)) hay dos
> archivos con su propio límite: la entrada 18 000 bytes y el checkout
> 25 000. `f1b-10` debe estar en `main` antes de empezar.

## 1. Tienda

- [ ] 1.1 Migración `370_store_invoice.sql`; `Store.InvoiceEnabled`;
      repositorio y servicio.
- [ ] 1.2 Casilla y texto en Configuración → Tienda.
- [ ] 1.3 `Config.invoice.enabled` en la API pública y en el contrato.
- [ ] 1.4 Pruebas: «La tienda decide si ofrece factura» y `specs/api-publica`.

## 2. Pedido

- [ ] 2.1 Migración `371_order_invoice.sql`.
- [ ] 2.2 `request.go`: `invoice` con las reglas del diseño, reutilizando
      `rut`, `regioncl` y `comunacl`.
- [ ] 2.3 `CreateInput.Invoice`, `Order.Invoice`; rechazo si la tienda no
      ofrece factura; repositorio.
- [ ] 2.4 Contrato público: `CreateOrderRequest.invoice`.
- [ ] 2.5 Pruebas del handler: «Datos de factura en el pedido» y
      «Validación de los datos de factura».
- [ ] 2.6 Prueba: los totales con y sin `invoice` son iguales.
- [ ] 2.7 Prueba: la respuesta pública del pedido no contiene los datos.
- [ ] 2.8 Prueba de registros: capturar el log durante una creación fallida
      y una correcta, y comprobar que no contiene la razón social ni el RUT.

## 3. Panel

- [ ] 3.1 Detalle del pedido: tarjeta «Datos de factura».
- [ ] 3.2 Lista: etiqueta «Factura» y filtro «Con factura», combinado con
      los demás.
- [ ] 3.3 Pruebas de handler (incluido el aislamiento) y de las páginas.

## 4. Widget

- [ ] 4.1 Anotar el tamaño antes de empezar.
- [ ] 4.2 `core`: validación de los datos de factura, `invoice` en
      `buildOrderRequest` y en la huella; tipos.
- [ ] 4.3 `DetailsView`: casilla y seis campos con etiqueta y error.
- [ ] 4.4 Carga de comunas al marcar la casilla con retiro.
- [ ] 4.5 Errores `invoice.*` del servidor en su campo; rechazo por tienda
      sin factura.
- [ ] 4.6 Pruebas: cada escenario de «Factura en el checkout del widget».
- [ ] 4.7 Anotar el tamaño de cada archivo después. Si alguno supera su
      límite (ADR-0014), detenerse y avisar.

## 5. Mostrar

- [ ] 5.1 Correo al comerciante: bloque «Datos de factura».
- [ ] 5.2 Correo al comprador: la línea de confirmación.
- [ ] 5.3 Prueba de escapado en ambos correos.
- [ ] 5.4 Cuerpo de `order.paid`: `invoice`; golden y `docs/webhooks.md`.

## 6. De punta a punta

- [ ] 6.1 Panel: activar la opción en la tienda.
- [ ] 6.2 Tienda de ejemplo: comprar marcando «Necesito factura» y ver los
      datos en el detalle del pedido y el filtro en la lista.

## 7. Listo

- [ ] 7.1 `make lint && make test`.
- [ ] 7.2 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [ ] 7.3 `cd web && bun run lint && bunx tsc -b && bun run test && bun run build`.
- [ ] 7.4 E2E del panel y de la tienda de ejemplo.
- [ ] 7.5 En el PR: tamaño del widget antes y después; capturas de la
      casilla en la tienda, del paso Datos con los campos, del detalle del
      pedido y de la lista filtrada.
- [ ] 7.6 `openspec validate f1b-08-datos-factura --strict`.
- [ ] 7.7 CI en verde.
