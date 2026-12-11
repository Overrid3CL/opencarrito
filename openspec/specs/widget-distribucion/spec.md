# widget-distribucion Specification

## Purpose

Define cómo se entrega el widget de Opencarrito al sitio del comerciante, qué expone en la página al cargar y qué límites de tamaño cumple.

## Requirements

### Requirement: El servidor sirve el widget

El servidor MUST entregar los dos archivos compilados del widget en `GET /static/widget/opencarrito.js` y `GET /static/widget/opencarrito-checkout.js`, con tipo de contenido JavaScript y la cabecera `Cache-Control: public, max-age=300`.

#### Scenario: Descarga del widget

- **WHEN** se pide `GET /static/widget/opencarrito.js` después de compilar los paquetes
- **THEN** la respuesta es `200` con un `Content-Type` de JavaScript
- **THEN** la cabecera `Cache-Control` es `public, max-age=300`

#### Scenario: Descarga del checkout

- **WHEN** se pide `GET /static/widget/opencarrito-checkout.js` después de compilar los paquetes
- **THEN** la respuesta es `200` con un `Content-Type` de JavaScript
- **THEN** la cabecera `Cache-Control` es `public, max-age=300`

### Requirement: El widget se anuncia al cargar

Al ejecutarse en una página, el widget MUST definir `window.Opencarrito` con una propiedad `version` de tipo texto y MUST emitir una sola vez el evento `opencarrito:ready` sobre `document`.

#### Scenario: Carga en una página

- **WHEN** una página carga `opencarrito.js`
- **THEN** `window.Opencarrito.version` es un texto no vacío
- **THEN** `document` recibe exactamente un evento `opencarrito:ready`

#### Scenario: El script se carga dos veces

- **WHEN** una página carga `opencarrito.js` dos veces
- **THEN** `document` recibe un solo evento `opencarrito:ready`
- **THEN** `window.Opencarrito` es el mismo objeto que dejó la primera carga

### Requirement: Presupuesto de tamaño

Comprimidos con gzip, `opencarrito.js` MUST pesar como máximo 18 000 bytes y `opencarrito-checkout.js` MUST pesar como máximo 25 000 bytes. La comprobación MUST ejecutarse en la integración continua sobre los dos archivos y hacerla fallar si alguno supera su límite.

#### Scenario: Dentro del presupuesto

- **WHEN** se ejecuta la comprobación de tamaño sobre un archivo de 20 000 bytes comprimido con un límite de 25 000
- **THEN** la comprobación termina con código de salida 0

#### Scenario: Fuera del presupuesto

- **WHEN** se ejecuta la comprobación de tamaño sobre un archivo de 30 000 bytes comprimido con un límite de 25 000
- **THEN** la comprobación termina con código de salida distinto de 0 e imprime el tamaño medido y el límite

#### Scenario: La entrada tiene su propio límite

- **WHEN** se ejecuta la comprobación sin argumentos y `opencarrito.js` pesa 19 000 bytes comprimido
- **THEN** la comprobación termina con código de salida distinto de 0 aunque `opencarrito-checkout.js` cumpla el suyo

### Requirement: Dos archivos autocontenidos

La compilación del widget MUST producir exactamente dos archivos JavaScript, cada uno autocontenido. Al ejecutarse, la entrada MUST NOT cargar desde la red ningún script ni hoja de estilo distinto de `opencarrito-checkout.js`, y el checkout MUST NOT cargar ninguno.

#### Scenario: Dos archivos

- **WHEN** se compila `packages/widget`
- **THEN** el directorio `static/widget/` contiene `opencarrito.js`, `opencarrito-checkout.js` y ningún otro archivo JavaScript o CSS

#### Scenario: La entrada no lleva el checkout

- **WHEN** se compila `packages/widget`
- **THEN** `opencarrito.js` no contiene los textos «Calculando el total…» ni «No pudimos calcular el total»

### Requirement: El checkout se carga bajo demanda

La entrada MUST NOT pedir `opencarrito-checkout.js` al cargar la página. MUST pedirlo, desde el mismo directorio del que se cargó la entrada, cuando el panel se abre con al menos un producto, cuando el comprador continúa desde el Carrito y cuando la página es la vuelta desde la pasarela de pago. MUST pedirlo una sola vez mientras la carga no falle.

#### Scenario: Una visita que no compra

- **WHEN** una página carga `https://carrito.ejemplo.cl/static/widget/opencarrito.js` y el visitante no abre el carrito
- **THEN** el navegador no pide `opencarrito-checkout.js`

#### Scenario: Abrir el carrito con un producto

- **WHEN** el visitante agrega un producto y el panel se abre
- **THEN** el navegador pide `https://carrito.ejemplo.cl/static/widget/opencarrito-checkout.js` una vez

#### Scenario: Abrir y cerrar varias veces

- **WHEN** el visitante abre y cierra el panel tres veces
- **THEN** el navegador pidió `opencarrito-checkout.js` una sola vez

#### Scenario: Vuelta de la pasarela

- **WHEN** el comprador vuelve desde la pasarela a la dirección de retorno
- **THEN** la entrada pide `opencarrito-checkout.js` sin esperar a que el comprador haga algo

### Requirement: Contrato entre los dos archivos

Los dos archivos MUST comunicarse solo por un contrato con número de versión. Si el número que envía la entrada no coincide con el que implementa el checkout, el widget MUST NOT montar el checkout y MUST mostrar «Hay una versión nueva del carrito. Recarga la página para continuar.» con el botón «Recargar», que recarga la página.

#### Scenario: Misma versión

- **WHEN** la entrada y el checkout tienen el mismo número de contrato
- **THEN** el checkout se monta y el comprador ve el paso Datos

#### Scenario: Versión distinta

- **WHEN** la entrada tiene el contrato 1 y el checkout descargado implementa el 2
- **THEN** el panel muestra «Hay una versión nueva del carrito. Recarga la página para continuar.» y el botón «Recargar»
- **THEN** el carrito conserva sus productos después de recargar
