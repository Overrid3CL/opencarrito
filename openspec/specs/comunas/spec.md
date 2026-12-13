# comunas Specification

## Purpose

La lista de comunas de Chile, con su código territorial y su región, para validar las direcciones de despacho. El origen de los datos está en el ADR-0011.

## Requirements

### Requirement: Lista oficial de comunas

El sistema MUST ofrecer las 346 comunas de Chile, cada una con su Código Único Territorial de 5 dígitos, su nombre oficial y el código de su región, tomadas de una fuente pública citada, con su fecha de consulta, en el archivo de datos.

#### Scenario: Cantidad y códigos

- **WHEN** se pide la lista completa
- **THEN** tiene 346 comunas, con códigos de 5 dígitos distintos entre sí

#### Scenario: Región de cada comuna

- **WHEN** se pide la comuna de código `13101`
- **THEN** es `Santiago`, de la región `RM`

#### Scenario: Comunas de una región

- **WHEN** se piden las comunas de `AP`
- **THEN** son 4, en orden alfabético, e incluyen `Arica`

#### Scenario: Toda región tiene comunas

- **WHEN** se piden las comunas de cada una de las 16 regiones
- **THEN** ninguna lista está vacía

### Requirement: Búsqueda tolerante por nombre

El sistema MUST encontrar una comuna dentro de una región sin distinguir mayúsculas, tildes, diéresis, `ñ` de `n` ni espacios sobrantes, y MUST devolver su nombre oficial. MUST NOT encontrar una comuna que pertenece a otra región.

#### Scenario: Sin tildes y en minúsculas

- **WHEN** se busca `nunoa` en `RM`
- **THEN** se encuentra `Ñuñoa`

#### Scenario: Espacios sobrantes

- **WHEN** se busca `  Viña   del Mar ` en `VS`
- **THEN** se encuentra `Viña del Mar`

#### Scenario: Otra región

- **WHEN** se busca `Arica` en `RM`
- **THEN** no se encuentra

#### Scenario: Nombre inexistente

- **WHEN** se busca `Santiago Centro` en `RM`
- **THEN** no se encuentra

### Requirement: Comunas en la API pública

`GET /api/public/v1/comunas` MUST devolver las 16 regiones en su orden, cada una con sus comunas (código y nombre) en orden alfabético, MUST exigir la clave publicable y el origen permitido, y MUST indicar con `Cache-Control` que la respuesta se puede guardar un día.

#### Scenario: Respuesta

- **WHEN** se pide la lista con una clave válida
- **THEN** la respuesta es 200 con 16 regiones, la primera es `AP` y entre las comunas de `RM` está `{"code":"13101","name":"Santiago"}`

#### Scenario: Sin clave

- **WHEN** se pide la lista sin clave publicable
- **THEN** la respuesta es 401

#### Scenario: Caché

- **WHEN** se pide la lista
- **THEN** la respuesta trae `Cache-Control: private, max-age=86400`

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

### Requirement: Selector de comuna en el checkout

Con despacho, el paso Datos MUST ofrecer la comuna como una lista que depende de la región elegida, cargada desde `GET /api/public/v1/comunas` una vez por visita. Cambiar la región MUST vaciar la comuna. Si la lista no se puede cargar, el widget MUST ofrecer reintentar y MUST NOT permitir continuar con despacho.

#### Scenario: Elegir región y comuna

- **WHEN** el comprador elige la región «Metropolitana de Santiago»
- **THEN** el selector de comuna ofrece las comunas de esa región, en orden alfabético

#### Scenario: Cambiar de región

- **WHEN** el comprador tenía elegida «Providencia» y cambia la región a «Valparaíso»
- **THEN** la comuna queda sin elegir y el selector ofrece las comunas de Valparaíso

#### Scenario: Una sola carga

- **WHEN** el comprador va y vuelve entre los pasos varias veces
- **THEN** el widget pidió la lista de comunas una sola vez

#### Scenario: La lista no carga

- **WHEN** `GET /comunas` falla
- **THEN** el paso muestra «No pudimos cargar las comunas» y «Reintentar», y «Continuar» no avanza con despacho

#### Scenario: Retiro en tienda

- **WHEN** la tienda solo ofrece retiro
- **THEN** el widget no pide la lista de comunas
