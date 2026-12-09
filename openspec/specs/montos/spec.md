# montos Specification

## Purpose

Define cómo Opencarrito representa el dinero y cómo calcula el IVA contenido en un total, de modo que ningún cálculo use números con decimales.

## Requirements

### Requirement: Montos enteros no negativos

El sistema MUST representar todo monto como un entero de pesos chilenos entre 0 y 999 999 999 999. Una operación cuyo resultado quede fuera de ese rango MUST devolver un error en lugar de un valor.

#### Scenario: Multiplicación por cantidad

- **WHEN** se multiplica el monto 12990 por la cantidad 3
- **THEN** el resultado es 38970

#### Scenario: Resultado fuera de rango

- **WHEN** se multiplica el monto 999999999999 por la cantidad 2
- **THEN** la operación devuelve un error y ningún monto

#### Scenario: Cantidad no positiva

- **WHEN** se multiplica cualquier monto por la cantidad 0 o por -1
- **THEN** la operación devuelve un error

#### Scenario: Suma

- **WHEN** se suman los montos 1000, 2500 y 0
- **THEN** el resultado es 3500

### Requirement: Lectura de montos desde texto

El sistema MUST aceptar como monto un texto formado solo por dígitos, sin signo, espacios, separadores ni decimales, y MUST rechazar cualquier otro texto.

#### Scenario: Texto válido

- **WHEN** se lee el texto `12990`
- **THEN** el monto es 12990

#### Scenario: Textos rechazados

- **WHEN** se lee cualquiera de los textos `12.990`, `12990.00`, `-5`, `1e3`, ` 12990`, `$100` o el texto vacío
- **THEN** la lectura devuelve un error

### Requirement: IVA incluido en el total

El sistema MUST calcular el monto neto de un total con IVA incluido como el total multiplicado por 100 y dividido por 119, redondeado al entero más cercano con la mitad hacia arriba, y el IVA como el total menos el neto.

#### Scenario: Valores de referencia

- **WHEN** se calcula el IVA incluido de los totales 1190, 1000, 19990, 1 y 0
- **THEN** los netos son 1000, 840, 16798, 1 y 0
- **THEN** los IVA son 190, 160, 3192, 0 y 0

#### Scenario: Neto más IVA es el total

- **WHEN** se calcula el IVA incluido de cualquier total entre 0 y 999 999 999 999
- **THEN** la suma del neto y el IVA es exactamente el total

### Requirement: Formato para personas

El sistema MUST mostrar un monto como el signo `$` seguido del número con punto como separador de miles y sin decimales.

#### Scenario: Formato

- **WHEN** se da formato a los montos 0, 990, 12990 y 1234567
- **THEN** los textos son `$0`, `$990`, `$12.990` y `$1.234.567`
