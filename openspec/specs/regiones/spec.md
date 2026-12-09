# regiones Specification

## Purpose

Define el catálogo de regiones de Chile que Opencarrito usa en direcciones, con sus códigos estables y sus nombres para mostrar.

## Requirements

### Requirement: Dieciséis regiones con código estable

El sistema MUST ofrecer exactamente dieciséis regiones, cada una con un código de dos letras tomado de ISO 3166-2:CL sin el prefijo `CL-` y un nombre en español, ordenadas de norte a sur.

#### Scenario: Lista completa y ordenada

- **WHEN** se pide la lista de regiones
- **THEN** los códigos son, en este orden, `AP`, `TA`, `AN`, `AT`, `CO`, `VS`, `RM`, `LI`, `ML`, `NB`, `BI`, `AR`, `LR`, `LL`, `AI`, `MA`

#### Scenario: Nombres

- **WHEN** se pide el nombre de `RM`, `NB` y `MA`
- **THEN** los nombres son `Metropolitana de Santiago`, `Ñuble` y `Magallanes y de la Antártica Chilena`

### Requirement: Validación de código

El sistema MUST aceptar un código de región solo si coincide exactamente, en mayúsculas, con uno de los dieciséis.

#### Scenario: Código válido

- **WHEN** se valida `VS`
- **THEN** es válido

#### Scenario: Códigos inválidos

- **WHEN** se validan `vs`, `CL-VS`, `XX` y el texto vacío
- **THEN** ninguno es válido
