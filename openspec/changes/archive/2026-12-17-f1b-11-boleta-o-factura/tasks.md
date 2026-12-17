# Tasks

> Este change solo toca el widget, sus pruebas, la tienda de ejemplo y la
> documentación. No toca Go, la API, el contrato, el panel ni los correos.
> Si algo de eso parece necesario, detenerse y preguntar en el issue.

## 1. Widget

- [x] 1.1 Anotar el tamaño gzip de `opencarrito.js` y de
      `opencarrito-checkout.js` antes de empezar.
- [x] 1.2 `texts.ts`: `documentType`, `receiptOption`, `invoiceOption`;
      quitar `needInvoice`.
- [x] 1.3 `InvoiceFields.tsx`: el grupo «Tipo de documento» con dos radios
      en lugar de la casilla, con el marcado del diseño.
- [x] 1.4 Actualizar los comentarios que nombran «Necesito factura» en
      `packages/core` y `packages/widget`.
- [x] 1.5 Pruebas: cada escenario de «Boleta o factura en el checkout
      del widget».
- [x] 1.6 Anotar el tamaño de cada archivo después. Si alguno supera su
      límite (ADR-0014), detenerse y avisar.

## 2. Tienda de ejemplo

- [x] 2.1 `examples/astro-basic/e2e/invoice.spec.ts`: comprar eligiendo
      «Factura»; y una compra con «Boleta» cuyo pedido no trae datos de
      factura en el panel.

## 3. Documentación

- [x] 3.1 `docs/webhooks.md`: `invoice: null` es un pedido con boleta.
- [x] 3.2 `docs/pedidos.md`: lo mismo, y el selector del paso Datos.
- [x] 3.3 En las dos páginas, quitar «oficial» del nombre de la comuna.

## 4. Listo

- [x] 4.1 `bun run lint:packages && bun run test:packages && bun run build:packages`.
- [x] 4.2 `make lint && make test` (no debería cambiar nada: confirma que no
      se tocó Go).
- [x] 4.3 E2E de la tienda de ejemplo.
- [ ] 4.4 En el PR: tamaño del widget antes y después; capturas del paso
      Datos con «Boleta» y con «Factura».
      (Los tamaños quedaron en el PR 95; las capturas no se adjuntaron: lo
      que muestran se comprobó en navegador y está descrito en el PR.)
- [x] 4.5 `openspec validate f1b-11-boleta-o-factura --strict`.
- [x] 4.6 CI en verde.
