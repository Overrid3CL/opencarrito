# Spec Delta

## Purpose

La configuración pública informa si el despacho tiene costo fijo o se calcula por zona.

## MODIFIED Requirements

### Requirement: Configuración pública de la tienda

`GET /api/public/v1/config` MUST devolver el nombre público, el modo, la moneda, los métodos de entrega con el modo de despacho, su costo fijo y las instrucciones de retiro, y la lista de pasarelas habilitadas en ese modo, con la forma del esquema `Config` del contrato. Con modo de despacho `zones`, `shipping.delivery.cost` MUST ser `null`. El sistema MUST NOT incluir el correo de avisos, los dominios, las zonas, las tarifas ni ningún otro dato de la organización.

#### Scenario: Respuesta completa

- **WHEN** la tienda `Poleras Ñuñoa` tiene despacho con costo fijo 3990 y retiro deshabilitado, y se pide la configuración con la clave de prueba
- **THEN** la respuesta es 200 con `store.name` `Poleras Ñuñoa`, `livemode` `false`, `currency` `CLP`, `shipping.delivery` `{"enabled": true, "mode": "flat", "cost": 3990}`, `shipping.pickup.enabled` `false` y `gateways` `[]`

#### Scenario: No expone datos privados

- **WHEN** se pide la configuración
- **THEN** el cuerpo no contiene el correo de avisos ni la lista de dominios

#### Scenario: Despacho por zonas

- **WHEN** la tienda despacha por zonas
- **THEN** `shipping.delivery` es `{"enabled": true, "mode": "zones", "cost": null}` y el cuerpo no contiene nombres de zonas ni tarifas
