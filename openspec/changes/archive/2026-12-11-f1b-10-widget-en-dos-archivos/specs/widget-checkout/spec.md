# Spec Delta

## Purpose

Qué ve el comprador mientras el checkout se descarga y cuando no se puede descargar.

## ADDED Requirements

### Requirement: Continuar mientras el checkout carga

Al continuar desde el Carrito el widget MUST pasar a Datos sin espera visible si el checkout ya está cargado. Si todavía se descarga, el botón MUST quedar deshabilitado con el texto «Cargando…» y el widget MUST pasar a Datos cuando termine. Si la descarga falla MUST mostrar «No pudimos cargar el pago. Revisa tu conexión.» y el botón «Reintentar», y el paso Carrito MUST seguir funcionando.

#### Scenario: Ya estaba cargado

- **WHEN** el checkout terminó de cargar y el comprador pulsa «Continuar»
- **THEN** el panel muestra el paso Datos

#### Scenario: Todavía carga

- **WHEN** el comprador pulsa «Continuar» antes de que el checkout termine de cargar
- **THEN** el botón queda deshabilitado con el texto «Cargando…»
- **THEN** al terminar la carga el panel muestra el paso Datos sin otro clic

#### Scenario: No se pudo cargar

- **WHEN** la descarga del checkout falla y el comprador pulsa «Continuar»
- **THEN** el panel muestra «No pudimos cargar el pago. Revisa tu conexión.» y el botón «Reintentar»
- **THEN** el comprador puede seguir cambiando cantidades en el Carrito

#### Scenario: Reintentar

- **WHEN** el comprador pulsa «Reintentar» y la descarga ahora funciona
- **THEN** el panel muestra el paso Datos

### Requirement: Vuelta de la pasarela con el checkout por cargar

Al volver de la pasarela el widget MUST abrir el panel con el texto «Cargando…» hasta que el checkout cargue y MUST mostrar entonces el Resultado. Si la descarga falla MUST mostrar «No pudimos cargar el pago. Revisa tu conexión.» y «Reintentar».

#### Scenario: Vuelta con pago aprobado

- **WHEN** el comprador vuelve de la pasarela con un pago aprobado
- **THEN** el panel se abre, muestra «Cargando…» y luego «¡Gracias por tu compra!»

#### Scenario: Vuelta sin red

- **WHEN** el comprador vuelve de la pasarela y la descarga del checkout falla
- **THEN** el panel muestra «No pudimos cargar el pago. Revisa tu conexión.» y «Reintentar»
