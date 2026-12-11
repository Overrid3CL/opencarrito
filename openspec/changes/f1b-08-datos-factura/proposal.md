# Proposal

## Why

Una parte de los compradores de cualquier tienda chilena son empresas que
necesitan factura. Hoy el comprador no tiene dónde pedirla y el comerciante
termina preguntando los datos por correo después de la venta. El PRD lo pide
para F1b («datos de factura»).

## What Changes

- **La tienda decide si ofrece factura** (Configuración → Tienda). Por
  defecto no.
- **«Necesito factura» en el checkout**: razón social, RUT, giro y dirección
  de la empresa (dirección, región y comuna).
- **El pedido guarda esos datos** y el comerciante los ve en el detalle del
  pedido, en su correo y en el webhook. La lista de pedidos marca y filtra
  los que piden factura.

Opencarrito **no emite** boletas ni facturas: guarda los datos para que el
comerciante emita el documento en su sistema.

**Fuera de alcance:** emitir documentos tributarios o conectarse con un
emisor; validar el RUT contra un registro externo; exigir factura sobre
cierto monto; guardar los datos de factura de un comprador para la próxima
compra; cambiar los datos de factura de un pedido ya creado.

**Depende de:** `f1b-09-comunas` (usa la lista de comunas). No depende de
variantes, cupones ni zonas: no toca la calculadora.

## Capabilities

### New Capabilities

- `datos-factura`: pedir, validar, guardar y mostrar los datos de factura de
  un pedido.

### Modified Capabilities

- `api-publica`: la configuración pública informa si la tienda ofrece
  factura.

## Impact

- **Contrato público**: `invoice` en `Config` y en `CreateOrderRequest`.
  Aditivo. La respuesta pública del pedido no cambia: no expone datos del
  comprador.
- **Base de datos**: migración `370` (`stores.invoice_enabled`) y `371`
  (`orders.invoice`).
- **Widget**: una casilla y seis campos más en el paso Datos.
- **Cuerpo del webhook**: `invoice` en el pedido.
- **No cambia ningún total.**
- **Sin dependencias nuevas.**
