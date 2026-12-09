# pasarela-simulada Specification

## Purpose

Define una pasarela de pago simulada que permite recorrer el flujo completo de compra en desarrollo, en pruebas automáticas y en CI sin depender de un servicio externo.

## Requirements

### Requirement: Solo fuera de producción y en modo de prueba

La pasarela `fake` MUST estar disponible únicamente cuando el entorno no es producción y la petición usa una clave de prueba. En producción MUST NOT registrarse ni montar ninguna de sus rutas.

#### Scenario: Producción

- **WHEN** el servidor arranca con `APP_ENV=production`
- **THEN** `GET /api/dev/fake-gateway/cualquier-id` responde 404 y `fake` no aparece en ninguna configuración

#### Scenario: Clave real en desarrollo

- **WHEN** en desarrollo se pide pagar con `fake` usando la clave real
- **THEN** la respuesta es 422 `gateway_unavailable`

### Requirement: Página para elegir el resultado

La pasarela MUST redirigir al comprador a una página propia que muestre el monto y el número del pedido y ofrezca tres resultados: aprobar, rechazar y cancelar. Al elegir, MUST registrar ese resultado como estado del cobro y devolver el navegador a la ruta de retorno del pago.

#### Scenario: Aprobar

- **WHEN** en la página de un cobro de 29970 se elige «Aprobar»
- **THEN** la consulta de estado de ese cobro dice `paid` con monto 29970 y moneda `CLP`
- **THEN** el navegador recibe una redirección 303 a la ruta de retorno del pago

#### Scenario: Rechazar y cancelar

- **WHEN** se elige «Rechazar» o «Cancelar»
- **THEN** la consulta de estado dice `failed` o `cancelled` respectivamente

#### Scenario: Antes de elegir

- **WHEN** se consulta el estado de un cobro recién creado
- **THEN** dice `pending`

#### Scenario: Cobro inexistente

- **WHEN** se abre la página con una referencia que no existe
- **THEN** la respuesta es 404

### Requirement: Resultados programables en pruebas

La pasarela MUST permitir que un test en Go fije el estado, el monto y un error para un cobro, para probar los casos que la página no ofrece.

#### Scenario: Monto distinto

- **WHEN** un test fija para un cobro el estado `paid` con monto 1000
- **THEN** la consulta de estado devuelve `paid` con monto 1000
