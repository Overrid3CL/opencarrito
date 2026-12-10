# Design

## Context

- El pedido guarda al comprador (`customer_email`, `customer_name`,
  `customer_phone`, `customer_rut`) y la dirección de despacho como JSON.
- La respuesta pública de un pedido (`Order`) trae totales, líneas y estado.
  **No** trae datos del comprador ni la dirección.
- `internal/platform/rut` valida y normaliza un RUT. Después de
  `f1b-07-despacho-por-zona`, `internal/platform/comunacl` resuelve una
  comuna dentro de su región y el widget tiene un selector de comuna
  alimentado por `GET /comunas`.
- El paso Datos del widget guarda lo que escribe el comprador durante la
  visita y no lo deja en `localStorage`.
- El filtro de la lista de pedidos lo extendió `f1b-01-acciones-pedido`.

Este change no toca la calculadora: los datos de factura no cambian el
total.

## Goals / Non-Goals

**Goals**

- Que el comerciante reciba, junto con el pedido, todo lo que necesita para
  emitir una factura.
- Que una tienda que no factura no muestre nada de esto.

**Non-Goals**

- Emitir el documento.
- Editar los datos después de crear el pedido.

## Decisions

### Datos

`internal/feature/store/migrations/370_store_invoice.sql`:

```sql
ALTER TABLE stores
    ADD COLUMN IF NOT EXISTS invoice_enabled BOOLEAN NOT NULL DEFAULT FALSE;
```

`internal/feature/order/migrations/371_order_invoice.sql`:

```sql
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS invoice JSONB;

CREATE INDEX IF NOT EXISTS idx_orders_invoice
    ON orders(org_id, livemode, created_at DESC) WHERE invoice IS NOT NULL;
```

`invoice` es nulo cuando el comprador no pidió factura. Cuando la pidió:

```json
{
  "business_name": "Comercial Los Aromos SpA",
  "rut": "77777777-7",
  "activity": "Venta al por menor de prendas de vestir",
  "address": { "line1": "Av. Providencia 1234, of. 56", "comuna": "Providencia", "comuna_code": "13123", "region": "RM" }
}
```

(El RUT del ejemplo es válido y a propósito artificial. El código de comuna lo anotó el arquitecto de
memoria: vale el que entregue `comunacl`.)

### Reglas de los campos

| Campo | Regla |
|---|---|
| `business_name` | 1 a 200 caracteres después de recortar |
| `rut` | válido según `internal/platform/rut`; se guarda normalizado |
| `activity` (giro) | 1 a 100 caracteres después de recortar |
| `address.line1` | 1 a 200 caracteres |
| `address.region` | código de `regioncl` |
| `address.comuna` | comuna de esa región según `comunacl.Find`; se guarda el nombre oficial y el código |

Todos son obligatorios cuando viene `invoice`. Las mismas reglas valen en
`packages/core` para el widget.

### API pública

- `Config.invoice`: `{ "enabled": true }`. Siempre presente.
- `CreateOrderRequest.invoice`: objeto opcional con la forma de arriba (sin
  `comuna_code`, que lo pone el servidor). Campos desconocidos se rechazan,
  como en el resto del cuerpo.
- Errores, todos `422 validation_failed` con la ruta del campo:
  `invoice.business_name`, `invoice.rut`, `invoice.activity`,
  `invoice.address.line1`, `invoice.address.region`,
  `invoice.address.comuna`.
- Si la tienda no ofrece factura y llega `invoice`: `422 validation_failed`
  con la clave `invoice` y el mensaje «La tienda no ofrece factura.». Esta
  comprobación necesita leer la tienda, así que ocurre junto con la del
  método de entrega; el resto de las validaciones de formato sigue antes.
- La cotización **no** recibe `invoice`.
- La respuesta pública del pedido no cambia.

### Servicio

- `order.CreateInput` gana `Invoice *Invoice`. `Order` gana `Invoice *Invoice`.
- `Create` rechaza `Invoice != nil` si `store.InvoiceEnabled` es falso.
- El repositorio guarda y lee la columna. El listado del panel acepta el
  filtro «con factura».
- Los datos de factura **no** se escriben en los registros (`log`), igual
  que los demás datos del comprador.

### Panel

- **Configuración → Tienda**: casilla «Ofrecer factura en el checkout», con
  el texto «Opencarrito no emite documentos tributarios. Guarda los datos
  para que emitas la factura en tu sistema.». Usa el permiso y el formulario
  que ya existen.
- **Detalle del pedido**: tarjeta «Datos de factura» con razón social, RUT
  (con puntos y guion), giro y dirección completa. Solo si el pedido la
  pidió.
- **Lista de pedidos**: etiqueta «Factura» junto al número de los pedidos
  que la pidieron, y un filtro «Con factura» (`invoice=1` en la URL) que se
  combina con los demás.

### Widget

- Paso Datos: si `config.invoice.enabled`, casilla «Necesito factura». Al
  marcarla aparecen los campos «Razón social», «RUT de la empresa», «Giro»,
  «Dirección», «Región» y «Comuna», con las etiquetas y los mensajes de
  error junto a cada campo, como los demás.
- Región y comuna reutilizan el selector y la lista de comunas del despacho.
  Si el comprador eligió retiro, la lista se pide al marcar la casilla.
- Los datos se conservan durante la visita junto a los demás datos del
  comprador y no quedan en `localStorage`.
- `buildOrderRequest` agrega `invoice` solo si la casilla está marcada. La
  huella del pedido lo incluye: cambiarlo después de un pedido fallido crea
  un pedido nuevo.
- Errores del servidor en campos `invoice.*`: se muestran en su campo, como
  los demás `validation_failed`.
- Si la tienda deja de ofrecer factura mientras el comprador está en el
  checkout y el servidor rechaza `invoice`, el widget recarga la
  configuración y vuelve al paso Datos sin la casilla.
- Tamaño: informar antes y después (ADR-0013, punto 13).

### Dónde más se muestra

| Lugar | Qué |
|---|---|
| Correo al comerciante | bloque «Datos de factura» con todos los campos |
| Correo al comprador | una línea: «Pediste factura a nombre de Comercial Los Aromos SpA (RUT 77.777.777-7).» |
| Cuerpo de `order.paid` | `invoice` (objeto como el guardado, o `null`), después de `customer`; golden y `docs/webhooks.md` |

Todo el texto que escribió el comprador va escapado en los correos.

### Archivos

| Archivo | Cambio |
|---|---|
| `internal/feature/store/*`, `migrations/370_store_invoice.sql` | casilla de la tienda |
| `internal/feature/order/{request,service,model,repository_postgres,dto_panel,list}.go`, `migrations/371_order_invoice.sql` | datos de factura y filtro |
| `internal/feature/publicapi/*` (`Config`) | `invoice.enabled` |
| `internal/feature/ordermail/*`, `internal/feature/webhook/*` | mostrar |
| `docs/contracts/public-api.openapi.yaml`, `docs/webhooks.md` | contrato |
| `packages/core/src/{checkout,api-types}.ts` | validación, petición, huella |
| `packages/widget/src/checkout-machine.ts`, `ui/DetailsView.tsx`, `texts.ts` | casilla y campos |
| páginas de tienda, lista y detalle de pedidos en `web/pages/` | panel |
| `web/e2e/`, `examples/astro-basic/e2e/` | pruebas |

## Risks / Trade-offs

- **Seis campos más en el checkout.** Solo los ve quien marca la casilla, y
  solo en tiendas que la activaron.
- **El RUT se valida por su dígito verificador, nada más.** No se comprueba
  que la empresa exista ni que el giro corresponda.
- **Los datos no se pueden corregir después.** Si el comprador se equivoca,
  el comerciante lo resuelve por fuera, como hoy.
- **Datos personales.** Una persona natural con giro también pide factura:
  su RUT y dirección quedan en el pedido. Se tratan como los demás datos del
  comprador: no van a registros ni a la respuesta pública.
- **Tamaño del widget.** Estimación: 600 a 800 bytes. Es el último de la
  tanda y el que más riesgo tiene de no caber. Si no cabe, el change se
  detiene (ADR-0013, punto 13).
