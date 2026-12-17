# Webhooks salientes

Opencarrito puede avisar a tu sistema cuando un pedido queda pagado: un `POST`
firmado a la dirección que configures en **Configuración → Webhooks**.

Decisiones: [ADR-0012](adr/0012-webhooks-salientes.md). Entrega: canal
`webhook` del [outbox](outbox.md).

## Configurar

1. En el panel, abre **Configuración → Webhooks**.
2. Elige el modo (prueba o real) y pega la URL `https` de tu receptor.
3. Guarda. La primera vez verás el secreto (`whsec_…`) **una sola vez**:
   cópialo. Regenerarlo invalida el anterior al instante.
4. Marca **Habilitado** para que los pedidos pagados de ese modo disparen el
   aviso.
5. Usa **Enviar evento de prueba** para comprobar la conexión sin pasar por el
   outbox.

Un pedido de prueba solo avisa al destino de prueba; uno real, al de real.

## Cuerpo de `order.paid`

```json
{
  "id": "evt_…",
  "type": "order.paid",
  "created_at": "2026-12-10T15:00:00Z",
  "livemode": false,
  "data": {
    "order": {
      "id": "…",
      "number": 12,
      "status": "paid",
      "currency": "CLP",
      "subtotal": 19990,
      "shipping_total": 3990,
      "discount_total": 0,
      "total": 23980,
      "tax_included": 3829,
      "coupon": null,
      "created_at": "2026-12-10T14:58:11Z",
      "paid_at": "2026-12-10T15:00:00Z",
      "customer": {
        "name": "Ana Pérez",
        "email": "ana@example.com",
        "phone": "+56912345678",
        "rut": "12345678-5"
      },
      "invoice": null,
      "shipping_method": "delivery",
      "shipping_address": {
        "line1": "Av. Siempre Viva 742",
        "line2": "",
        "comuna": "Providencia",
        "comuna_code": "13123",
        "region": "RM"
      },
      "items": [
        {
          "id": "polera-negra",
          "name": "Polera negra",
          "unit_price": 9995,
          "quantity": 2,
          "options": [],
          "total": 19990,
          "url": "https://…",
          "image_url": "https://…"
        }
      ],
      "payment": { "id": "…", "gateway": "flow", "amount": 23980 },
      "shipping_zone": "Santiago",
      "shipping_weight_grams": 500
    }
  }
}
```

| Campo | Notas |
|---|---|
| `id` | Identificador del evento (`evt_` + UUID). Igual en todos los reintentos. |
| `type` | Hoy solo `order.paid` (y `webhook.test` en el evento de prueba). |
| `created_at` / fechas del pedido | RFC 3339 en UTC. |
| Montos | Enteros en pesos chilenos (sin decimales). |
| `discount_total` / `coupon` | Con cupón, el descuento en pesos y `{"code": "VERANO10"}`; sin cupón, `0` y `null`. El código es el del cupón al crear el pedido: editarlo después no cambia pedidos ya creados. |
| `shipping_address` | `null` en retiro en tienda. `comuna` es el nombre de la comuna en la lista de Opencarrito y `comuna_code` su código territorial de 5 dígitos; `comuna_code` es `""` en los pedidos creados antes de que existiera la lista de comunas. |
| `shipping_zone` / `shipping_weight_grams` | Nombre de la zona de despacho aplicada al pedido (`""` con costo fijo o retiro en tienda) y peso total del pedido en gramos (`0` en retiro o si los productos no tienen peso). Son los valores guardados al crear el pedido: cambiar o borrar la zona después no los modifica. |
| `invoice` | `null` si el pedido va con boleta, porque el comprador eligió «Boleta» o porque la tienda no ofrece factura; Opencarrito tampoco emite la boleta. Si eligió «Factura»: `{"business_name": "Comercial Los Aromos SpA", "rut": "77777777-7", "activity": "Venta al por menor de prendas de vestir", "address": {"line1": "Av. Providencia 1234, of. 56", "comuna": "Providencia", "comuna_code": "13123", "region": "RM"}}`. El RUT llega sin puntos y con guion y la comuna con su nombre en la lista de Opencarrito y su código. Opencarrito no emite la factura: son los datos para que la emitas. |
| `phone` / `rut` | `""` si el comprador no los dio. El RUT llega sin puntos y con guion (`12345678-5`). |
| `items[].options` | Lo elegido en la línea, en el orden de las opciones del producto: `[{"name":"Talla","value":"XL","price_delta":2000}]`. `[]` si el producto no tiene opciones. `unit_price` ya incluye los `price_delta`. |
| `url` / `image_url` | En pedidos muy grandes (cuerpo > 200 KiB) llegan vacíos. |

No incluye el token del pedido, `origin_host`, `needs_review` ni la referencia
de la pasarela. Se pueden agregar campos; quitar o renombrar uno rompe el
contrato.

El evento de prueba (`type: "webhook.test"`) lleva `data: {}`.

## Cabeceras y firma

Cada petición lleva:

| Cabecera | Valor |
|---|---|
| `Content-Type` | `application/json` |
| `User-Agent` | `Opencarrito-Webhooks/1` |
| `webhook-id` | Igual al `id` del cuerpo |
| `webhook-timestamp` | Segundos Unix del momento del envío |
| `webhook-signature` | `v1,` + HMAC-SHA256 en base64 |

La firma es HMAC-SHA256 del texto `<webhook-id>.<webhook-timestamp>.<cuerpo>`
con el secreto en bruto (los bytes detrás de `whsec_`), según
[Standard Webhooks](https://www.standardwebhooks.com/).

### Verificar con una librería

Usa cualquier implementación oficial de Standard Webhooks con tu `whsec_…`.

### Verificar a mano (menos de 20 líneas)

Este ejemplo coincide con el vector de prueba del change y con
`internal/feature/webhook/sign_test.go`:

```go
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

func main() {
	secret, _ := base64.StdEncoding.DecodeString("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	id := "evt_01JEXAMPLE0000000000000000"
	ts := "1796914800"
	body := []byte(`{"id":"evt_01JEXAMPLE0000000000000000","type":"order.paid","created_at":"2026-12-10T15:00:00Z","livemode":false,"data":{"order":{"number":12}}}`)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(id + "." + ts + "."))
	mac.Write(body)
	fmt.Println("v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	// v1,pJ/ifOJk2EA9JxD3IRYEnS02B/9k4Ahi5U6xkXEDfjk=
}
```

Rechaza marcas de tiempo con más de 5 minutos de diferencia respecto a tu
reloj. Reconoce duplicados por `webhook-id` (la entrega es al menos una vez).

## Responder

Devuelve un 2xx en menos de 10 segundos y procesa el evento después. Cualquier
otra respuesta (incluido un 3xx) y los errores de red se reintentan con la
política del outbox (por defecto 5 intentos en unos 8 minutos). Después puedes
reenviar a mano desde el panel. Opencarrito no sigue redirecciones.

## Quien hospeda

- `WEBHOOK_ALLOW_PRIVATE_HOSTS=true` permite destinos `http` e IPs privadas
  (por ejemplo un servicio en la misma red). Fuera de producción ya se
  permiten. En producción, por defecto, la URL debe ser `https` y la IP
  resuelta al conectar no puede ser local ni privada.
- Si tu instalación solo sale a Internet por un proxy HTTP, los webhooks no
  funcionan: el cliente de entrega no usa proxy (`Proxy: nil`).
