# Spec Delta

## ADDED Requirements

### Requirement: Paquete instalable desde npm

`@opencarrito/astro` MUST poder instalarse y usarse en un proyecto Astro que no forma parte de este repositorio, solo con sus dependencias declaradas. El paquete MUST incluir el código compilado a módulos ES y sus tipos, y MUST NOT depender de ningún paquete que no esté publicado.

#### Scenario: Sitio fuera del repositorio

- **WHEN** se instala el archivo que produce `npm pack` junto con `astro` en un directorio fuera del repositorio y se ejecuta `astro build`
- **THEN** la compilación termina bien, el HTML contiene la configuración del widget y se escribe `.opencarrito/catalog.json` con el producto del sitio

#### Scenario: Tipos

- **WHEN** en ese sitio se chequean los tipos de un `astro.config.ts` que usa la integración con una opción mal escrita
- **THEN** el chequeo falla nombrando esa opción, y con las opciones correctas pasa

#### Scenario: Sin paquetes inexistentes

- **WHEN** se inspecciona el archivo empaquetado
- **THEN** ningún archivo de `dist/` nombra `@opencarrito/core` y `dependencies` solo tiene paquetes publicados en npm

#### Scenario: Contenido del paquete

- **WHEN** se lista el archivo empaquetado
- **THEN** contiene solo `package.json`, `README.md`, `LICENSE`, el módulo compilado y los dos archivos de tipos, y no contiene código fuente, tests ni datos de prueba

### Requirement: Publicación por etiqueta

Publicar una versión MUST hacerse desde un flujo de CI que se dispara con una etiqueta `astro-v<versión>`, que ejecuta antes los tests y la prueba del paquete, y que MUST negarse a publicar si la versión de la etiqueta no es la de `package.json`.

#### Scenario: Etiqueta que no coincide

- **WHEN** se empuja la etiqueta `astro-v0.2.0` y `package.json` dice `0.1.0`
- **THEN** el flujo falla antes de publicar

#### Scenario: Paquete roto

- **WHEN** la prueba del paquete falla en el flujo de publicación
- **THEN** no se publica nada

#### Scenario: Pull request

- **WHEN** se abre un pull request, también desde un fork
- **THEN** el flujo de publicación no se ejecuta y el token de npm no queda disponible para ese código

### Requirement: La guía dice la verdad sobre la instalación

La guía de Astro MUST indicar la instalación desde npm solo cuando el paquete esté publicado; hasta entonces MUST decir que aún no lo está.

#### Scenario: Antes de la primera publicación

- **WHEN** el paquete todavía no está en npm
- **THEN** la guía lo dice y explica cómo usarlo desde una copia del repositorio

#### Scenario: Después

- **WHEN** el paquete ya está en npm
- **THEN** el paso de instalación de la guía es `npm install @opencarrito/astro` y seguirlo en un proyecto nuevo funciona
