# claves-publicables Specification

## Purpose

Define las claves publicables con las que el widget identifica a la tienda y elige entre el modo de prueba y el modo real.

## Requirements

### Requirement: Formato de la clave

Una clave publicable MUST ser el prefijo `pk_test_` o `pk_live_` seguido de 24 caracteres aleatorios de los conjuntos `a-z`, `A-Z` y `0-9`, generados con una fuente criptográfica.

#### Scenario: Claves generadas

- **WHEN** se crea una tienda
- **THEN** su clave de prueba cumple `^pk_test_[A-Za-z0-9]{24}$` y su clave real cumple `^pk_live_[A-Za-z0-9]{24}$`

### Requirement: Una clave activa por modo

El sistema MUST mantener exactamente una clave activa de prueba y una clave activa real por tienda.

#### Scenario: Rotar una clave

- **WHEN** un usuario con `store.manage` rota la clave de prueba
- **THEN** existe una clave de prueba nueva y distinta
- **THEN** la clave anterior deja de ser válida de inmediato
- **THEN** la clave real no cambia

### Requirement: La clave decide el modo

El sistema MUST tratar como modo real toda petición hecha con una clave `pk_live_` y como modo de prueba toda petición hecha con una clave `pk_test_`.

#### Scenario: Modo según la clave

- **WHEN** se pide `GET /api/public/v1/config` con la clave de prueba y luego con la clave real de la misma tienda
- **THEN** la primera respuesta trae `"livemode": false` y la segunda `"livemode": true`
