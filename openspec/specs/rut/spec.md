# rut Specification

## Purpose

Define cuándo un RUT chileno es válido y cuál es la única forma en que Opencarrito lo guarda y lo muestra.

## Requirements

### Requirement: Validación del dígito verificador

El sistema MUST aceptar un RUT solo si su dígito verificador coincide con el calculado por el algoritmo de módulo 11 sobre el cuerpo numérico.

#### Scenario: RUT válidos

- **WHEN** se validan `12345678-5`, `11111111-1`, `76086428-5`, `10000013-K`, `10000004-0` y `1-9`
- **THEN** todos son válidos

#### Scenario: Dígito verificador incorrecto

- **WHEN** se validan `12345678-9`, `11111111-2` y `10000013-0`
- **THEN** ninguno es válido

### Requirement: Entrada tolerante

El sistema MUST ignorar puntos, espacios y el guion de la entrada, y MUST aceptar la letra del dígito verificador en mayúscula o minúscula.

#### Scenario: Formatos de entrada equivalentes

- **WHEN** se normalizan `12.345.678-5`, `123456785`, ` 12345678-5 ` y `12 345 678-5`
- **THEN** el resultado de todos es `12345678-5`

#### Scenario: Dígito verificador en minúscula

- **WHEN** se normaliza `10.000.013-k`
- **THEN** el resultado es `10000013-K`

### Requirement: Forma normalizada única

El sistema MUST entregar todo RUT válido en la forma cuerpo, guion y dígito verificador, sin puntos, sin ceros a la izquierda y con la `K` en mayúscula.

#### Scenario: Ceros a la izquierda

- **WHEN** se normaliza `012345678-5`
- **THEN** el resultado es `12345678-5`

### Requirement: Rechazo de entradas que no son un RUT

El sistema MUST rechazar la entrada vacía, la que contiene caracteres distintos de dígitos, `K`, puntos, espacios y guion, la que tiene la `K` fuera de la última posición, y la que tiene un cuerpo de más de 8 dígitos o igual a cero.

#### Scenario: Entradas rechazadas

- **WHEN** se normalizan el texto vacío, `abc`, `1234K678-5`, `123456789-2`, `0-0` y `K`
- **THEN** todas devuelven un error
