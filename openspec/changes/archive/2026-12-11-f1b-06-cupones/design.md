# Design

## Context

Después de `f1b-04-cotizacion`:

- `pricing.Compute` es el único cálculo y `Totals` ya trae `DiscountTotal`
  (siempre 0).
- `orders.discount_total` existe, con la restricción
  `discount_total BETWEEN 0 AND subtotal`, `total = subtotal − discount_total
  + shipping_total` y `total >= 1`.
- `order.Service.Quote` es el camino común de la cotización y del pedido.
- El Resumen del widget muestra la cotización y vuelve a cotizar cuando
  cambia su huella.

Reglas que vienen del
[ADR-0013](../../../docs/adr/0013-calculo-del-total-y-cotizacion.md): puntos
4.4 (el descuento se aplica al subtotal), 5 (enteros, redondeo hacia abajo),
7 (no hay total 0), 8 (un cupón) y 11 (el pedido guarda el código y el
descuento).

Un pedido sin pagar vence a las 2 horas (`order.TTL`); `ExpireDue` lo marca
`expired`. Un pedido se puede cancelar desde `f1b-01-acciones-pedido`.

## Goals / Non-Goals

**Goals**

- Que el comerciante cree un código en un minuto.
- Que el comprador vea el descuento antes de pagar.
- Que un cupón con tope no se pueda usar más veces que el tope, ni con
  compras simultáneas.

**Non-Goals**

- Reglas de promoción (por producto, por comprador, acumulables).
- Que un código sea secreto. Se puede probar con la cotización; lo protegen
  el límite de peticiones y el tope de usos.

## Decisions

### Datos

`internal/feature/coupon/migrations/360_coupons.sql`:

```sql
CREATE TABLE IF NOT EXISTS coupons (
    id           TEXT        PRIMARY KEY,
    org_id       TEXT        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    code         TEXT        NOT NULL CHECK (code ~ '^[A-Z0-9_-]{3,40}$'),
    kind         TEXT        NOT NULL CHECK (kind IN ('percent', 'fixed')),
    value        BIGINT      NOT NULL CHECK (value BETWEEN 1 AND 999999999999),
    min_subtotal BIGINT      NOT NULL DEFAULT 0
                 CHECK (min_subtotal BETWEEN 0 AND 999999999999),
    max_uses     INTEGER     CHECK (max_uses >= 1),
    starts_at    TIMESTAMPTZ,
    ends_at      TIMESTAMPTZ,
    enabled      BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL,
    UNIQUE (org_id, code),
    CHECK (kind <> 'percent' OR value <= 100),
    CHECK (starts_at IS NULL OR ends_at IS NULL OR starts_at < ends_at)
);
```

`internal/feature/order/migrations/361_order_coupon.sql`:

```sql
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS coupon_id   TEXT REFERENCES coupons(id),
    ADD COLUMN IF NOT EXISTS coupon_code TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_orders_coupon
    ON orders(org_id, coupon_id) WHERE coupon_id IS NOT NULL;

ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_coupon_check;
ALTER TABLE orders ADD CONSTRAINT orders_coupon_check
    CHECK (discount_total = 0 OR coupon_id IS NOT NULL);
```

- Los cupones no se borran; se deshabilitan. Por eso la referencia no
  necesita `ON DELETE`. Probado: borrar la organización borra en cascada sus
  cupones y sus pedidos sin que la referencia entre ambos lo impida.
- Un cupón vale para el modo de prueba y para el modo real. Los usos se
  cuentan por modo.

### Código

- Se normaliza al guardar y al recibir: recortar espacios y pasar a
  mayúsculas. Debe cumplir `^[A-Z0-9_-]{3,40}$`.
- Único por organización. El código no se puede cambiar después de creado.

### Cuándo un cupón está disponible

En el instante `now` y en el modo `livemode`, un cupón está disponible si:

1. existe en la organización y `enabled`;
2. `starts_at` es nulo o `starts_at <= now`;
3. `ends_at` es nulo o `now < ends_at`;
4. `max_uses` es nulo o `usos < max_uses`.

**Usos** = pedidos de ese cupón y ese modo con estado `paid`, o con estado
`pending_payment` y `expires_at > now`. No hay contador que mantener: un
pedido que vence o se cancela deja de contar solo.

```sql
SELECT count(*) FROM orders
 WHERE org_id = $1 AND coupon_id = $2 AND livemode = $3
   AND (status = 'paid' OR (status = 'pending_payment' AND expires_at > $4));
```

Esa consulta vive en el repositorio de `order` (la tabla es suya).

### Cálculo

`pricing.Input` gana `Coupon *Coupon` (`{Code, Kind, Value, MinSubtotal}`),
que llega solo si el cupón está disponible. `pricing.Result` gana
`Coupon *CouponResult` (`{Code, Applied, Reason, MinSubtotal}`).

Con cupón, después de calcular el subtotal y el despacho:

1. `subtotal < MinSubtotal` → no se aplica, `Reason` `min_subtotal`.
2. Descuento: `percent` → `subtotal × Value / 100` (división entera);
   `fixed` → `Value`. Si supera el subtotal, vale el subtotal.
3. Si `subtotal − descuento + shipping` es 0 → no se aplica, `Reason`
   `invalid`.
4. Si no, `DiscountTotal` = descuento y `Applied` = verdadero.

Un cupón que no está disponible (regla anterior) llega al resultado como no
aplicado con `Reason` `invalid`, sin distinguir por qué.

### Cotización

- `QuoteRequest.coupon`: cadena opcional de 1 a 40 caracteres. Otra forma es
  `422 validation_failed` con la clave `coupon`. Una cadena que no cumple el
  patrón después de normalizar se trata como un código que no existe.
- `Service.Quote` busca el cupón, evalúa si está disponible (sin bloqueo) y
  lo pasa a `Compute`.
- `Quote.coupon`: `null` si no se envió código; si se envió,

  ```json
  { "code": "VERANO10", "applied": true }
  { "code": "VERANO10", "applied": false, "reason": "min_subtotal", "min_subtotal": 30000 }
  { "code": "NOEXISTE", "applied": false, "reason": "invalid" }
  ```

  La cotización responde 200 aunque el cupón no se aplique: los totales
  vienen sin descuento.

### Pedido

- `CreateOrderRequest.coupon`: igual que en la cotización.
- Orden de las validaciones: formato y campos, método de entrega, carrito
  contra catálogo, **cupón**, total esperado.
- Cupón no aplicable → `422 coupon_invalid`, con `error.reason` y, si
  corresponde, `error.min_subtotal`. No se crea el pedido. El pedido **no**
  se crea sin descuento por su cuenta.
- Con cupón, todo ocurre dentro de la transacción que crea el pedido:
  1. `SELECT … FROM coupons WHERE org_id = $1 AND code = $2 FOR UPDATE`;
  2. contar los usos;
  3. evaluar si está disponible y calcular con ese cupón;
  4. comparar `expected_total`;
  5. numerar e insertar con `coupon_id`, `coupon_code` y `discount_total`.

  El bloqueo de la fila hace que dos compras simultáneas del último uso se
  atiendan una tras otra: la segunda ve el uso de la primera y recibe
  `coupon_invalid`. Dentro de la transacción no hay llamadas externas.
- Sin cupón, `Create` sigue como está.
- `Order.coupon` en el contrato: `null` o `{ "code": "VERANO10" }`.

### Paquete `internal/feature/coupon`

Feature nueva, con la estructura de las demás (`coupon.go`, `model.go`,
`repository.go`, `repository_postgres.go`, `service.go`, `handler.go`,
`routes.go`, `permissions.go`, `dto.go`, `migrations/`). Toda consulta filtra
por `org_id`.

- `order` necesita leer cupones: interfaz `couponReader` en `order`, como
  `storeReader` y `catalogReader`, con una lectura simple y una con bloqueo
  dentro de una transacción.
- `coupon` necesita los usos para su listado: interfaz `usageReader` en
  `coupon`, que implementa el servicio de `order`. Se conectan donde se arman
  las features. No hay importación circular: `order` importa `coupon` (tipos)
  y `coupon` solo conoce su interfaz.

### Panel

- Permiso `coupon.manage`, agregado a `legacyAdminKeys`.
- Navegación: entrada «Cupones» después de «Catálogo», visible con el
  permiso.
- `GET /coupons`: tabla con código, descuento («10 %» o «$5.000»), compra
  mínima, vigencia, usos y estado. Usos: «3 de 100» o «3» si no hay tope,
  en modo real; debajo, en texto secundario, los de prueba si hay alguno.
  Estado: «Activo», «Deshabilitado», «Programado» (aún no empieza),
  «Vencido», «Agotado».
- `GET /coupons/new` y `POST /coupons`: código, tipo, valor, compra mínima
  (opcional), tope de usos (opcional), desde y hasta (opcionales).
- `GET /coupons/{id}/edit` y `POST /coupons/{id}`: todo menos el código.
  Cambiar un cupón no altera los pedidos ya creados.
- `POST /coupons/{id}/enable` y `POST /coupons/{id}/disable`.
- Validación con `inertia.ValidationError`, mensajes por campo en español:
  código repetido («Ya existe un cupón con ese código»), porcentaje fuera de
  1 a 100, monto fuera de rango, fechas invertidas.
- Las fechas se ingresan y se muestran en la zona horaria que ya usa el panel
  para las fechas de los pedidos. Si el panel no tiene una regla, se usa
  `America/Santiago` y se anota en «Dudas y supuestos» del PR.
- Detalle del pedido: fila «Descuento (VERANO10)» con `−$2.598`, entre el
  subtotal y el envío, solo si hay descuento.
- Auditoría con `RecordTx` en la misma transacción que el cambio:
  `coupon.created`, `coupon.updated`, `coupon.enabled`, `coupon.disabled`,
  con el código en los metadatos. Constantes en
  `internal/platform/audit/actions.go` y etiquetas en `web/lib/audit.ts`.

### Widget

- Resumen: enlace «¿Tienes un cupón?». Al pulsarlo aparece el campo «Código
  de cupón» y el botón «Aplicar».
- «Aplicar» vuelve a cotizar con el código. El código entra en la huella de
  la cotización.
- Aplicado: fila «Descuento (VERANO10)» con `−$2.598` entre el subtotal y el
  envío, y el enlace «Quitar».
- No aplicado: bajo el campo, «El cupón no es válido o ya no está
  disponible» (`invalid`) o «Este cupón requiere una compra mínima de
  $30.000» (`min_subtotal`). El código no queda guardado.
- El código aplicado se conserva junto a los datos del comprador, con el
  mismo mecanismo y la misma duración (no queda en `localStorage`). Si el
  carrito cambia y la nueva cotización ya no lo aplica, se muestra el
  mensaje y se quita.
- «Pagar» envía `coupon` con el pedido. Ante `coupon_invalid` el widget
  vuelve al Resumen, quita el cupón, muestra el mensaje y cotiza de nuevo.
- Tamaño: informar antes y después (ADR-0013, punto 13).

### Dónde más se muestra

| Lugar | Qué |
|---|---|
| Correos al comprador y al comerciante | fila «Descuento (VERANO10)» cuando hay descuento |
| Cuerpo de `order.paid` | `"coupon": {"code": "VERANO10"}` o `null`, después de `tax_included`; golden y `docs/webhooks.md` |

### Archivos

| Archivo | Cambio |
|---|---|
| `internal/feature/coupon/*` | feature nueva |
| `internal/feature/order/pricing/pricing.go` | descuento |
| `internal/feature/order/{service,request,handler_public,dto,dto_panel,repository_postgres,model,errors}.go` | cupón en cotización y pedido |
| `internal/feature/order/migrations/361_order_coupon.sql` | nuevo |
| `internal/platform/permission/legacy.go`, `internal/platform/audit/actions.go` | permiso y acciones |
| donde se registran las features y sus migraciones | feature nueva |
| `internal/feature/ordermail/*`, `internal/feature/webhook/*` | fila y campo |
| `docs/contracts/public-api.openapi.yaml`, `docs/webhooks.md` | contrato |
| `packages/core/src/{api-types,checkout}.ts` | tipos, petición, huella |
| `packages/widget/src/{checkout-machine,api}.ts`, `ui/ReviewView.tsx`, `texts.ts` | cupón en el Resumen |
| `web/pages/Coupons/*`, navegación, `web/lib/audit.ts`, detalle del pedido | panel |
| `web/e2e/coupons.spec.ts`, `examples/astro-basic/e2e/` | pruebas |

## Risks / Trade-offs

- **Un pedido sin pagar reserva un uso hasta 2 horas.** Con un tope bajo, un
  comprador que no paga bloquea el cupón ese tiempo. Es preferible a vender
  más usos que el tope.
- **Se puede adivinar un código** probando en la cotización, hasta el límite
  de peticiones. Un código corto y obvio se adivina igual por otros medios.
- **Redondeo hacia abajo.** El comprador puede recibir hasta $1 menos de
  descuento que con redondeo al más cercano. Es una sola regla y está en el
  ADR.
- **Sin borrado.** La lista de cupones solo crece. Si molesta, se agrega un
  archivo después.
- **Tamaño del widget.** Estimación: 500 a 700 bytes. Si no cabe, el change
  se detiene.
