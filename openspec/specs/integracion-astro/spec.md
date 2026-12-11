# integracion-astro Specification

## Purpose

Define la integración `@opencarrito/astro`: cómo agrega el widget a un sitio Astro y cómo mantiene el catálogo del servidor igual a los productos que el sitio publica.

## Requirements

### Requirement: Inserción del widget

La integración MUST insertar en todas las páginas del sitio la configuración `window.OpencarritoSettings` con la clave publicable y la URL del servidor, y la carga asíncrona de `opencarrito.js` desde ese servidor. La clave y la URL MUST ser obligatorias y validarse al iniciar.

#### Scenario: Sitio compilado

- **WHEN** se compila un sitio con `opencarrito({ publicKey: 'pk_test_…', apiUrl: 'https://carrito.ejemplo.cl' })`
- **THEN** cada página HTML generada define `OpencarritoSettings` con esos valores y carga `https://carrito.ejemplo.cl/static/widget/opencarrito.js`

#### Scenario: Clave mal formada

- **WHEN** `publicKey` es `sk_algo` o está vacía
- **THEN** la compilación falla con un mensaje que nombra `publicKey`

#### Scenario: URL inválida

- **WHEN** `apiUrl` no es una URL absoluta `http` o `https`
- **THEN** la compilación falla con un mensaje que nombra `apiUrl`

### Requirement: Catálogo extraído del HTML compilado

Al terminar la compilación la integración MUST leer todos los archivos HTML generados, encontrar los elementos con la clase `opencarrito-add-item`, interpretar sus atributos con las mismas reglas que el widget y producir un catálogo con un producto por identificador. MUST escribir ese catálogo en `.opencarrito/catalog.json` en la raíz del proyecto.

#### Scenario: Productos en varias páginas

- **WHEN** el sitio tiene `polera-negra` en la portada y en su página de producto, con los mismos datos, y `polera-blanca` solo en su página
- **THEN** el catálogo tiene exactamente dos productos

#### Scenario: Formato del catálogo

- **WHEN** se genera el catálogo
- **THEN** `.opencarrito/catalog.json` tiene la forma del cuerpo de `PUT /api/v1/catalog`, con los productos ordenados por `id`

#### Scenario: URL relativas

- **WHEN** un botón tiene `data-item-url="/productos/polera-negra"` y el sitio declara `site: 'https://polerasnunoa.cl'`
- **THEN** el producto queda con `url` `https://polerasnunoa.cl/productos/polera-negra`

#### Scenario: URL relativa sin `site`

- **WHEN** un botón tiene una URL relativa y el sitio no declara `site`
- **THEN** la compilación falla con un mensaje que pide configurar `site`

### Requirement: Botones inválidos o contradictorios detienen la compilación

La integración MUST hacer fallar la compilación, nombrando el archivo y el problema, cuando un botón tiene atributos inválidos o cuando dos botones con el mismo identificador difieren en nombre, precio o cantidad máxima.

#### Scenario: Precio mal escrito

- **WHEN** una página tiene un botón con `data-item-price="12.990"`
- **THEN** la compilación falla y el mensaje nombra el archivo HTML, el identificador del producto y `data-item-price`

#### Scenario: Mismo producto con dos precios

- **WHEN** `polera-negra` aparece a 12990 en una página y a 13990 en otra
- **THEN** la compilación falla y el mensaje nombra ambos archivos y ambos precios

#### Scenario: Diferencias que no importan

- **WHEN** dos botones del mismo producto difieren solo en `data-item-quantity` o en `data-item-description`
- **THEN** la compilación no falla y el catálogo usa la descripción del primer botón en orden alfabético de archivo

### Requirement: Sincronización del catálogo

Con `sync: 'auto'` (valor por defecto) la integración MUST enviar el catálogo con `PUT /api/v1/catalog` cuando la variable de entorno `OPENCARRITO_SECRET_KEY` está definida, y MUST advertir sin fallar cuando no lo está. Con `sync: 'required'` MUST fallar si la variable falta. Con `sync: 'off'` MUST NOT enviar nada. Un error del servidor al sincronizar MUST hacer fallar la compilación.

#### Scenario: Sincronización correcta

- **WHEN** se compila con la variable definida y el servidor responde 200
- **THEN** la salida de la compilación muestra cuántos productos se crearon, actualizaron y archivaron

#### Scenario: Sin clave secreta en modo automático

- **WHEN** se compila con `sync: 'auto'` y sin `OPENCARRITO_SECRET_KEY`
- **THEN** la compilación termina bien y muestra una advertencia que dice que el catálogo no se sincronizó

#### Scenario: Sin clave secreta en modo obligatorio

- **WHEN** se compila con `sync: 'required'` y sin la variable
- **THEN** la compilación falla

#### Scenario: El servidor rechaza el catálogo

- **WHEN** el servidor responde 401, 422 o no responde
- **THEN** la compilación falla y muestra el código de error del servidor, sin mostrar la clave secreta

#### Scenario: Sitio sin productos

- **WHEN** ninguna página tiene botones de compra
- **THEN** la compilación termina bien, advierte que no se encontraron productos y no envía nada

### Requirement: La clave secreta no llega al sitio

La integración MUST leer la clave secreta solo del entorno del proceso de compilación y MUST NOT escribirla en ningún archivo generado ni en la salida de la compilación.

#### Scenario: Búsqueda en el resultado

- **WHEN** se compila con `OPENCARRITO_SECRET_KEY` definida
- **THEN** ningún archivo del directorio de salida ni `.opencarrito/catalog.json` contiene el valor de esa variable

### Requirement: Opciones extraídas del HTML compilado

La integración MUST leer `data-item-options` de cada botón de compra, validarlo con las mismas reglas que el widget e incluir `options` en el producto que sincroniza. MUST detener la compilación, nombrando el archivo y el producto, cuando el atributo es inválido o cuando dos botones del mismo producto declaran opciones distintas. MUST NOT sincronizar `data-item-selected`.

#### Scenario: Producto con opciones

- **WHEN** una página tiene el botón de `poleron-gris` con `data-item-options={JSON.stringify([{ name: 'Talla', values: ['S', { name: 'XL', price_delta: 2000 }] }])}`
- **THEN** el catálogo generado trae `poleron-gris` con `options` `[{"name":"Talla","values":[{"name":"S","price_delta":0},{"name":"XL","price_delta":2000}]}]`

#### Scenario: Opciones contradictorias

- **WHEN** el botón de `poleron-gris` en la portada declara `XL` con `price_delta` 2000 y el de su página de producto con 2500
- **THEN** la compilación falla y el mensaje nombra `poleron-gris`, `options` y los dos archivos

#### Scenario: JSON ilegible

- **WHEN** un botón tiene `data-item-options="Talla: S, M"`
- **THEN** la compilación falla y el mensaje nombra el archivo, el producto y `data-item-options`

#### Scenario: Selección distinta en cada página

- **WHEN** dos botones del mismo producto tienen las mismas opciones y distinto `data-item-selected`
- **THEN** la compilación termina bien y el producto se sincroniza una vez

#### Scenario: Producto sin opciones

- **WHEN** un botón no tiene `data-item-options`
- **THEN** el producto se sincroniza sin el campo `options`
