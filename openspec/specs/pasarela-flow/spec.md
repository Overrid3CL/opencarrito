# pasarela-flow Specification

## Purpose

Define el cobro con Flow: cómo se crea el cobro, cómo se consulta su estado y cómo se traducen los estados de Flow a los de Opencarrito.

Los detalles del protocolo de Flow (rutas, parámetros, firma, códigos) viven en `docs/pasarelas/flow.md`, que se escribe en este change a partir de la documentación oficial. Los escenarios de este archivo se prueban contra un servidor de prueba que imita lo descrito en ese documento.

## Requirements

### Requirement: Documento de la pasarela con fuentes

El repositorio MUST contener `docs/pasarelas/flow.md` con cada dato del protocolo de Flow que el adaptador usa, cada uno con el enlace a la página de la documentación oficial que lo respalda y la fecha de consulta. El adaptador MUST NOT usar ningún dato de Flow que no esté en ese documento.

#### Scenario: Dato sin fuente

- **WHEN** quien revisa encuentra en el adaptador una ruta, un parámetro o un código de Flow que no aparece en `docs/pasarelas/flow.md`
- **THEN** el pull request no se mezcla

### Requirement: Ambiente según el modo

El adaptador MUST usar el ambiente de pruebas de Flow para los pagos en modo de prueba y el ambiente de producción para los pagos en modo real, con las credenciales del modo correspondiente.

#### Scenario: Pago de prueba

- **WHEN** se crea un cobro para un pago con `livemode` falso
- **THEN** la petición sale hacia la URL base del ambiente de pruebas y está firmada con las credenciales de prueba

#### Scenario: Pago real

- **WHEN** se crea un cobro para un pago con `livemode` verdadero
- **THEN** la petición sale hacia la URL base de producción y está firmada con las credenciales reales

### Requirement: Crear el cobro

Al crear un cobro el adaptador MUST enviar a Flow el identificador del pago como orden de comercio, el monto entero en CLP, el correo del comprador, el asunto, la URL de notificación y la URL de retorno, firmados como indica el documento, y MUST devolver la referencia del cobro y la URL a la que redirigir al comprador.

#### Scenario: Cobro creado

- **WHEN** Flow responde con éxito a la creación de un cobro de 29970
- **THEN** el adaptador devuelve una referencia no vacía y una URL de redirección no vacía
- **THEN** la petición que recibió Flow traía el monto `29970`, el identificador del pago y una firma válida

#### Scenario: Flow rechaza la creación

- **WHEN** Flow responde con un error a la creación
- **THEN** el adaptador devuelve un error que incluye el código de error de Flow y no incluye ninguna credencial ni la firma

### Requirement: Consultar el estado

Al consultar un cobro el adaptador MUST traducir el estado de Flow a `pending`, `paid`, `failed` o `cancelled` según la tabla del documento, y MUST informar el monto y la moneda que Flow reporta. Un estado que la tabla no contempla MUST devolver un error, nunca `paid`.

#### Scenario: Estados conocidos

- **WHEN** Flow reporta cada uno de los estados de la tabla del documento
- **THEN** el adaptador devuelve el estado de Opencarrito que la tabla indica

#### Scenario: Estado desconocido

- **WHEN** Flow reporta un estado que no está en la tabla
- **THEN** el adaptador devuelve un error y el pago no cambia de estado

#### Scenario: Monto reportado

- **WHEN** Flow reporta un cobro pagado de 29970 CLP
- **THEN** el adaptador devuelve `paid` con monto 29970 y moneda `CLP`

### Requirement: Fallos de red y respuestas inválidas

El adaptador MUST devolver un error, sin reintentar por su cuenta, cuando Flow no responde dentro del plazo, responde con un código HTTP de error o responde algo que no se puede interpretar.

#### Scenario: Tiempo agotado

- **WHEN** Flow no responde dentro del plazo de la llamada
- **THEN** el adaptador devuelve un error y la reconciliación deja el pago sin cambios

#### Scenario: Respuesta que no es JSON

- **WHEN** Flow responde 200 con un cuerpo que no se puede interpretar
- **THEN** el adaptador devuelve un error

### Requirement: Flow sin modo real hasta la compra de prueba

Hasta que se registre una compra hecha contra el ambiente de pruebas de Flow (change `f1a-12-verificar-flow`), el adaptador de Flow MUST declararse no verificado para cobros reales.

#### Scenario: Habilitar Flow en modo real

- **WHEN** hay credenciales reales de `flow` guardadas y se intenta habilitar `flow` en modo real
- **THEN** la pasarela sigue deshabilitada
- **THEN** `GET /api/public/v1/config` con la clave real no incluye `flow`

#### Scenario: Flow en modo de prueba

- **WHEN** hay credenciales de prueba de `flow` guardadas y se habilita `flow` en modo de prueba
- **THEN** la pasarela queda habilitada en modo de prueba
