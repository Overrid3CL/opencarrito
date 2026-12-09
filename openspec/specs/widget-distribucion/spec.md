# widget-distribucion Specification

## Purpose

Define cómo se entrega el widget de Opencarrito al sitio del comerciante, qué expone en la página al cargar y qué límites de tamaño cumple.

## Requirements

### Requirement: El servidor sirve el widget

El servidor MUST entregar el widget compilado en `GET /static/widget/opencarrito.js` con tipo de contenido JavaScript y la cabecera `Cache-Control: public, max-age=300`.

#### Scenario: Descarga del widget

- **WHEN** se pide `GET /static/widget/opencarrito.js` después de compilar los paquetes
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

El archivo `opencarrito.js` MUST pesar como máximo 25 000 bytes comprimido con gzip. La comprobación MUST ejecutarse en la integración continua y hacerla fallar si se supera.

#### Scenario: Dentro del presupuesto

- **WHEN** se ejecuta la comprobación de tamaño sobre un widget de 20 000 bytes comprimido
- **THEN** la comprobación termina con código de salida 0

#### Scenario: Fuera del presupuesto

- **WHEN** se ejecuta la comprobación de tamaño sobre un archivo de 30 000 bytes comprimido
- **THEN** la comprobación termina con código de salida distinto de 0 e imprime el tamaño medido y el límite

### Requirement: El widget no depende del panel

La compilación del widget MUST producir un único archivo autocontenido que no cargue otros scripts ni hojas de estilo desde la red al ejecutarse.

#### Scenario: Archivo único

- **WHEN** se compila `packages/widget`
- **THEN** el directorio `static/widget/` contiene `opencarrito.js` y ningún otro archivo JavaScript o CSS
