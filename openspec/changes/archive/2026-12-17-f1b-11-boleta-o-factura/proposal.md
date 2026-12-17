# Proposal

## Why

En Chile una venta lleva boleta (personas) o factura (empresas). El checkout
solo nombra la factura: muestra la casilla «Necesito factura» y nunca dice
qué documento recibe quien no la marca. El comprador no ve la alternativa y
el comerciante que lee el webhook encuentra `invoice: null` sin que la
documentación diga que eso es una boleta.

## What Changes

- **Selector «Tipo de documento» en el paso Datos**: dos opciones
  excluyentes, «Boleta» (elegida al entrar) y «Factura», en lugar de la
  casilla «Necesito factura». Con «Factura» aparecen los mismos seis campos
  de hoy.
- **Documentación**: `docs/webhooks.md` y `docs/pedidos.md` dicen que un
  pedido sin `invoice` es un pedido con boleta.

No cambia nada más: ni el modelo de datos, ni la API pública, ni el contrato,
ni lo que el widget guarda de la visita, ni el panel, ni los correos.
Opencarrito sigue sin emitir boletas ni facturas.

**Fuera de alcance:** un campo `document_type` en el pedido o en el webhook
(repetiría lo que ya dice `invoice`); mostrar «Boleta» en el panel o en los
correos; pedir datos adicionales para la boleta; cambiar la opción de la
tienda «Ofrecer factura en el checkout».

**Depende de:** `f1b-08-datos-factura` (ya en `main`).
