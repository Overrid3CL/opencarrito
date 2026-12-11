# catalogo Specification

## Purpose

Define el catálogo de productos de una tienda: la única fuente de nombres y precios que el servidor usa para crear pedidos, y cómo el comerciante lo sincroniza desde su sitio.

## Requirements

### Requirement: Sincronización completa del catálogo

`PUT /api/v1/catalog` MUST reemplazar el catálogo activo de la organización de la API key por la lista recibida: crear los productos nuevos, actualizar los existentes y archivar los que no vienen. La respuesta MUST informar cuántos productos se crearon, actualizaron, quedaron sin cambios y se archivaron, y el total activo.

#### Scenario: Primera sincronización

- **WHEN** una organización sin catálogo envía dos productos válidos, `polera-negra` a 12990 y `polera-blanca` a 11990
- **THEN** la respuesta es 200 con `{"created": 2, "updated": 0, "unchanged": 0, "archived": 0, "total": 2}`

#### Scenario: Cambio de precio y producto retirado

- **WHEN** después se envía solo `polera-negra` a 13990
- **THEN** la respuesta es 200 con `{"created": 0, "updated": 1, "unchanged": 0, "archived": 1, "total": 1}`
- **THEN** `polera-blanca` queda archivado y no se puede vender

#### Scenario: Idempotencia

- **WHEN** se envía dos veces seguidas exactamente el mismo catálogo
- **THEN** la segunda respuesta trae `created`, `updated` y `archived` en 0

#### Scenario: Producto que vuelve

- **WHEN** se envía de nuevo un producto que estaba archivado
- **THEN** queda activo otra vez y cuenta como `updated`

### Requirement: Validación todo o nada

El sistema MUST validar la lista completa antes de escribir. Si algún producto es inválido, MUST responder 422 `validation_failed` indicando cada campo con la ruta `products[i].campo`, y MUST NOT modificar el catálogo.

#### Scenario: Un producto inválido entre varios válidos

- **WHEN** se envían tres productos y el segundo tiene `"price": "12.990"`
- **THEN** la respuesta es 422 con `error.fields` que contiene la clave `products[1].price`
- **THEN** el catálogo guardado no cambia

#### Scenario: Reglas de cada campo

- **WHEN** un producto tiene un `id` vacío, de más de 100 caracteres o con caracteres fuera de `A-Z a-z 0-9 . _ : -`; o `name` vacío o de más de 200 caracteres; o `price` menor que 1, mayor que 999999999999 o no entero; o `url` o `image_url` que no son URL absolutas `http` o `https`; o `description` de más de 1000 caracteres; o `max_quantity` fuera de 1 a 999
- **THEN** la respuesta es 422 y nombra ese campo

#### Scenario: Identificadores repetidos

- **WHEN** dos productos de la lista tienen el mismo `id`
- **THEN** la respuesta es 422 y `error.fields` nombra el `id` del segundo

#### Scenario: Campo desconocido

- **WHEN** un producto trae un campo que la API no define, por ejemplo `precio`
- **THEN** la respuesta es 422 `validation_failed`

### Requirement: Límites de la sincronización

El sistema MUST rechazar una lista vacía, una lista de más de 5000 productos y un cuerpo de más de 5 MB.

#### Scenario: Lista vacía

- **WHEN** se envía `{"products": []}`
- **THEN** la respuesta es 422 `validation_failed` y el catálogo no cambia

#### Scenario: Demasiados productos

- **WHEN** se envían 5001 productos
- **THEN** la respuesta es 422 `validation_failed`

#### Scenario: Cuerpo demasiado grande

- **WHEN** el cuerpo supera 5 MB
- **THEN** la respuesta es 413 con `error.code` igual a `payload_too_large`

### Requirement: Solo claves con permiso de escritura

`PUT /api/v1/catalog` MUST exigir una API key con alcance `read_write`. `GET /api/v1/catalog` MUST aceptar cualquier API key válida.

#### Scenario: Clave de solo lectura

- **WHEN** se llama a `PUT /api/v1/catalog` con una API key de alcance `read`
- **THEN** la respuesta es 403

#### Scenario: Sin clave

- **WHEN** se llama sin cabecera `Authorization`
- **THEN** la respuesta es 401

### Requirement: Lectura del catálogo

`GET /api/v1/catalog` MUST devolver los productos activos ordenados por `id`, y con `include_archived=true` MUST incluir también los archivados indicando su fecha de archivo.

#### Scenario: Solo activos

- **WHEN** hay un producto activo y uno archivado y se pide `GET /api/v1/catalog`
- **THEN** la respuesta trae solo el activo y `total` es 1

#### Scenario: Con archivados

- **WHEN** se pide `GET /api/v1/catalog?include_archived=true`
- **THEN** la respuesta trae ambos y el archivado tiene `archived_at`

### Requirement: Sincronizaciones concurrentes

El sistema MUST ejecutar una sola sincronización a la vez por organización, de modo que el catálogo final corresponda completo a una de las listas enviadas.

#### Scenario: Dos sincronizaciones simultáneas

- **WHEN** dos peticiones `PUT /api/v1/catalog` de la misma organización, con listas distintas, llegan al mismo tiempo
- **THEN** ambas responden 200 y el conjunto de productos activos es exactamente el de una de las dos listas

### Requirement: Catálogo en el panel

El panel MUST mostrar en `/catalog`, a quien tenga el permiso `catalog.view`, los productos con su identificador, nombre, precio y estado, con búsqueda por nombre o identificador, y la fecha y el resultado de la última sincronización. La página MUST NOT permitir modificar productos.

#### Scenario: Catálogo vacío

- **WHEN** un usuario abre `/catalog` y la organización nunca sincronizó
- **THEN** la página explica que el catálogo se sincroniza desde el sitio y enlaza a Configuración → API keys

#### Scenario: Búsqueda

- **WHEN** el usuario busca `negra`
- **THEN** la lista muestra solo los productos cuyo nombre o identificador contiene `negra`, sin distinguir mayúsculas

### Requirement: Aislamiento entre organizaciones

El sistema MUST limitar toda lectura y escritura del catálogo a la organización de la API key o de la sesión.

#### Scenario: Mismo identificador en dos organizaciones

- **WHEN** las organizaciones A y B sincronizan cada una un producto `polera-negra` con precios distintos
- **THEN** cada una ve solo su producto y su precio
- **THEN** una sincronización de A no archiva ni modifica productos de B

### Requirement: Opciones de un producto

`PUT /api/v1/catalog` MUST aceptar en cada producto un campo opcional `options` con hasta 5 opciones, cada una con `name` y de 1 a 50 `values` con `name` y `price_delta` entero (0 si falta), y `GET /api/v1/catalog` MUST devolverlo, como arreglo vacío cuando no hay. Un `options` que no cumple las reglas MUST responder 422 `validation_failed` con la ruta del campo y MUST NOT modificar el catálogo.

#### Scenario: Producto con opciones

- **WHEN** se sincroniza `poleron-gris` a 24990 con la opción `Talla` y los valores `S`, `M` y `XL` con `price_delta` 2000
- **THEN** la respuesta es 200 y `GET /api/v1/catalog` devuelve el producto con esas opciones en ese orden, con `price_delta` 0 en `S` y `M`

#### Scenario: Valor repetido

- **WHEN** la opción `Talla` trae dos veces el valor `M`
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].options[0].values[1].name`

#### Scenario: Precio que quedaría en cero

- **WHEN** un producto a 1000 trae un valor con `price_delta` −1000
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].options`

#### Scenario: Precio que superaría el máximo

- **WHEN** un producto a 999999999999 trae un valor con `price_delta` 1
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].options`

#### Scenario: Nombre inválido

- **WHEN** una opción o un valor tiene `name` vacío o de más de 50 caracteres, o dos opciones del producto tienen el mismo `name`
- **THEN** la respuesta es 422 y `error.fields` nombra ese `name`

#### Scenario: Demasiadas opciones

- **WHEN** un producto trae 6 opciones
- **THEN** la respuesta es 422 y `error.fields` nombra `products[0].options`

#### Scenario: Cambiar un modificador cuenta como actualización

- **WHEN** se sincroniza el mismo catálogo cambiando solo el `price_delta` de `XL` a 2500
- **THEN** la respuesta trae `updated` 1 y `unchanged` 0 para ese producto

#### Scenario: Sin cambios

- **WHEN** se sincroniza dos veces el mismo catálogo con opciones
- **THEN** la segunda respuesta trae `created`, `updated` y `archived` en 0

#### Scenario: Opciones en el panel

- **WHEN** el comerciante abre la página Catálogo
- **THEN** bajo `Polerón gris` se lee «Talla: S, M, XL (+$2.000)»
