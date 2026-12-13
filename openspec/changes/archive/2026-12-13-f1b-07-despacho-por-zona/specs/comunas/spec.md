# Spec Delta

## Purpose

La cotización también recibe el destino del despacho y lo valida igual que el pedido.

## MODIFIED Requirements

### Requirement: La comuna de un despacho pertenece a su región

En un pedido y en una cotización con despacho, `shipping.address.comuna` MUST corresponder a una comuna de `shipping.address.region`; si no, la respuesta MUST ser 422 `validation_failed` con la clave `shipping.address.comuna`. El pedido MUST guardar el nombre oficial y el código de la comuna.

#### Scenario: Comuna válida escrita distinto

- **WHEN** se crea un pedido con región `RM` y comuna `providencia`
- **THEN** el pedido se crea y guarda la comuna `Providencia` con su código

#### Scenario: Comuna de otra región

- **WHEN** se envía región `RM` y comuna `Arica`
- **THEN** la respuesta es 422 `validation_failed` con la clave `shipping.address.comuna`

#### Scenario: Texto libre

- **WHEN** se envía región `RM` y comuna `Stgo Centro`
- **THEN** la respuesta es 422 `validation_failed` con la clave `shipping.address.comuna`

#### Scenario: Cotización sin dirección

- **WHEN** se cotiza con `shipping.method` `delivery` y sin `shipping.address`
- **THEN** la respuesta es 422 `validation_failed` con la clave `shipping.address`

#### Scenario: Retiro

- **WHEN** se cotiza o se crea un pedido con `pickup`
- **THEN** no se exige comuna
