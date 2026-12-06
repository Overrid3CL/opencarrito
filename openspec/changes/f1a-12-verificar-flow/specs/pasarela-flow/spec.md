# Spec Delta

## REMOVED Requirements

### Requirement: Flow sin modo real hasta la compra de prueba

**Reason**: La compra contra el ambiente de pruebas de Flow ya se hizo y quedó registrada.

**Migration**: Ninguna. Las tiendas con credenciales reales guardadas pueden habilitar Flow en modo real desde Configuración → Pagos.

## ADDED Requirements

### Requirement: Compra de prueba registrada

`docs/pasarelas/flow.md` MUST registrar, en la sección «Estado de verificación», una compra completa hecha contra el ambiente de pruebas de Flow: fecha, monto, estado final del pedido, la vía por la que se completó y las diferencias encontradas. El registro MUST NOT contener credenciales ni datos personales.

#### Scenario: Registro incompleto

- **WHEN** quien revisa abre `docs/pasarelas/flow.md` y falta la fecha, el monto, el estado final o la vía de la compra de prueba
- **THEN** el pull request no se mezcla

### Requirement: Flow disponible en modo real

El adaptador de Flow MUST poder habilitarse en modo real cuando la tienda tiene guardadas sus credenciales reales.

#### Scenario: Habilitar Flow en modo real

- **WHEN** hay credenciales reales de `flow` guardadas y se habilita `flow` en modo real
- **THEN** `GET /api/public/v1/config` con la clave real incluye `{"id":"flow","label":"Flow"}`

#### Scenario: Aviso retirado del panel

- **WHEN** un usuario abre Configuración → Pagos
- **THEN** las propiedades de la página traen `liveAvailable` verdadero para `flow`
