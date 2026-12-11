# widget-carrito Specification

## Purpose

Define cómo el sitio del comerciante declara productos con HTML, cómo el widget mantiene el carrito en el navegador del comprador y cómo lo muestra.

## Requirements

### Requirement: Configuración del widget

El widget MUST leer `window.OpencarritoSettings.publicKey` y `window.OpencarritoSettings.apiUrl`. Si la clave falta o no tiene la forma de una clave publicable, MUST escribir un error en la consola con el prefijo `[opencarrito]` y MUST NOT activar ninguna función. Si `apiUrl` falta, MUST usar el origen desde el que se cargó el script.

#### Scenario: Configuración válida

- **WHEN** la página define `publicKey` `pk_test_` seguido de 24 caracteres alfanuméricos y carga el script
- **THEN** `window.Opencarrito.ready` es `true`

#### Scenario: Sin clave

- **WHEN** la página carga el script sin definir `OpencarritoSettings`
- **THEN** la consola recibe un error que empieza con `[opencarrito]`, `window.Opencarrito.ready` es `false` y un clic en un botón de compra no hace nada

#### Scenario: apiUrl por defecto

- **WHEN** el script se carga desde `https://carrito.ejemplo.cl/static/widget/opencarrito.js` y no se define `apiUrl`
- **THEN** el widget usa `https://carrito.ejemplo.cl` como URL del servidor

### Requirement: Botón de compra declarado con atributos

Todo elemento con la clase `opencarrito-add-item` MUST agregar un producto al carrito al recibir un clic, leyendo en ese momento sus atributos `data-item-id`, `data-item-name` y `data-item-price` (obligatorios) y `data-item-url`, `data-item-image`, `data-item-description`, `data-item-quantity` y `data-item-max-quantity` (opcionales).

#### Scenario: Agregar un producto

- **WHEN** se hace clic en un elemento con `data-item-id="polera-negra"`, `data-item-name="Polera negra"` y `data-item-price="12990"`
- **THEN** el carrito contiene 1 unidad de `polera-negra` a 12990 y el panel del carrito se abre

#### Scenario: Botón agregado después de cargar la página

- **WHEN** el sitio inserta un botón nuevo en el documento después de que el widget cargó y se hace clic en él
- **THEN** el producto se agrega igual que con un botón presente desde el inicio

#### Scenario: Clic en un elemento dentro del botón

- **WHEN** el botón contiene un `<span>` y el clic cae sobre el `<span>`
- **THEN** el producto se agrega una vez

#### Scenario: Cantidad inicial

- **WHEN** el botón tiene `data-item-quantity="3"`
- **THEN** se agregan 3 unidades

### Requirement: Validación de los atributos

La interpretación de atributos MUST aceptar un `id` de 1 a 100 caracteres de `A-Z a-z 0-9 . _ : -`, un `name` de 1 a 200 caracteres después de recortar espacios, un `price` formado solo por dígitos y con valor entre 1 y 999999999999, y cantidades enteras entre 1 y 999. Un botón inválido MUST NOT modificar el carrito y MUST escribir en la consola un error que nombre cada atributo con problema.

#### Scenario: Precio con formato de persona

- **WHEN** el botón tiene `data-item-price="12.990"` o `data-item-price="$12990"`
- **THEN** el carrito no cambia y la consola recibe un error que nombra `data-item-price`

#### Scenario: Falta el identificador

- **WHEN** el botón no tiene `data-item-id`
- **THEN** el carrito no cambia y la consola recibe un error que nombra `data-item-id`

#### Scenario: Varios problemas

- **WHEN** el botón no tiene nombre y tiene `data-item-quantity="0"`
- **THEN** el error nombra `data-item-name` y `data-item-quantity`

### Requirement: Operaciones del carrito

Agregar un producto que ya está en el carrito con las mismas opciones elegidas MUST sumar las cantidades en una sola línea y actualizar nombre, precio, URL, imagen y opciones con los valores más recientes; con opciones distintas MUST crear otra línea. La cantidad de una línea MUST quedar entre 1 y el menor entre 999 y lo que queda de la cantidad máxima del producto descontando sus otras líneas. Fijar la cantidad en 0 MUST quitar la línea. El carrito MUST aceptar como máximo 100 líneas.

#### Scenario: Mismo producto dos veces

- **WHEN** se agrega dos veces `polera-negra`
- **THEN** el carrito tiene una línea con cantidad 2

#### Scenario: Tope por producto

- **WHEN** un producto con `data-item-max-quantity="5"` ya tiene 4 unidades y se agregan 3 más
- **THEN** la línea queda con 5 unidades y el panel muestra «Máximo 5 unidades»

#### Scenario: Cantidad en cero

- **WHEN** se fija en 0 la cantidad de una línea
- **THEN** la línea desaparece del carrito

#### Scenario: Carrito lleno

- **WHEN** el carrito tiene 100 líneas y se intenta agregar otra
- **THEN** el carrito no cambia y el panel muestra que no caben más productos

#### Scenario: Subtotal

- **WHEN** el carrito tiene 2 unidades a 12990 y 1 unidad a 11990
- **THEN** el subtotal es 37970 y la cantidad total es 3

#### Scenario: Subtotal con modificadores

- **WHEN** el carrito tiene 1 `poleron-gris` a 24990 con «XL» (+2000) elegido
- **THEN** el subtotal es 26990

#### Scenario: Carrito guardado antes de las opciones

- **WHEN** `localStorage` tiene un carrito guardado por una versión anterior del widget, con líneas sin opciones
- **THEN** el carrito se restaura con las mismas líneas y cantidades

### Requirement: Persistencia en el navegador

El carrito MUST guardarse en `localStorage` con la clave `opencarrito:cart:v1:` seguida de la clave publicable, MUST restaurarse al cargar la página y MUST mantenerse igual entre pestañas del mismo sitio. Un contenido guardado ilegible MUST tratarse como un carrito vacío. Si `localStorage` no está disponible, el carrito MUST funcionar en memoria.

#### Scenario: Recarga

- **WHEN** se agrega un producto y se recarga la página
- **THEN** el carrito conserva el producto

#### Scenario: Otra pestaña

- **WHEN** en una pestaña se agrega un producto y otra pestaña del mismo sitio está abierta
- **THEN** la otra pestaña muestra el producto sin recargar

#### Scenario: Contenido corrupto

- **WHEN** la clave de `localStorage` contiene `{no es json`
- **THEN** el widget carga con el carrito vacío y sin lanzar excepciones

#### Scenario: Carritos separados por clave

- **WHEN** el sitio cambia de la clave de prueba a la clave real
- **THEN** el carrito guardado con la clave de prueba no aparece

#### Scenario: Sin localStorage

- **WHEN** el navegador lanza una excepción al usar `localStorage`
- **THEN** agregar y quitar productos funciona durante la visita

### Requirement: Elementos del sitio que el widget actualiza

El widget MUST escribir la cantidad total de unidades en todo elemento con la clase `opencarrito-items-count` y el subtotal con formato `$12.990` en todo elemento con la clase `opencarrito-total-price`, al cargar y cada vez que el carrito cambia, incluidos los elementos insertados después. Un clic en un elemento con la clase `opencarrito-checkout` MUST abrir el panel del carrito.

#### Scenario: Contador

- **WHEN** el carrito pasa de 0 a 3 unidades
- **THEN** todo elemento `opencarrito-items-count` muestra `3`

#### Scenario: Total

- **WHEN** el subtotal es 37970
- **THEN** todo elemento `opencarrito-total-price` muestra `$37.970`

#### Scenario: Abrir el carrito

- **WHEN** se hace clic en un elemento `opencarrito-checkout`
- **THEN** el panel del carrito se abre

### Requirement: Panel del carrito

El panel MUST mostrar cada línea con nombre, precio unitario, controles para aumentar, disminuir y quitar, y el total de la línea; el subtotal; y un botón «Continuar» que se deshabilita con el carrito vacío. Con el carrito vacío MUST mostrar «Tu carrito está vacío». Con una clave de prueba MUST mostrar la etiqueta «Modo de prueba».

#### Scenario: Cambiar cantidad desde el panel

- **WHEN** se pulsa el control de aumentar en una línea con 1 unidad a 12990
- **THEN** la línea muestra 2 unidades y `$25.980`, y el subtotal se actualiza

#### Scenario: Carrito vacío

- **WHEN** se quita la última línea
- **THEN** el panel muestra «Tu carrito está vacío» y «Continuar» está deshabilitado

#### Scenario: Modo de prueba

- **WHEN** la clave empieza con `pk_test_`
- **THEN** el panel muestra «Modo de prueba»

### Requirement: Aislamiento de estilos

Toda la interfaz del widget MUST dibujarse dentro de un Shadow DOM colgado de un único elemento `#opencarrito-root` en `<body>`. Los estilos del sitio MUST NOT alterar el panel y los del widget MUST NOT alterar el sitio. El comerciante MUST poder cambiar color principal, color de texto, color de fondo, tipografía, radio de bordes y capa (`z-index`) con las variables CSS `--oc-color-primary`, `--oc-color-text`, `--oc-color-background`, `--oc-font-family`, `--oc-radius` y `--oc-z-index`.

#### Scenario: Estilos agresivos del sitio

- **WHEN** el sitio declara `button { display: none !important }` y `* { font-size: 40px }`
- **THEN** los botones del panel siguen visibles y con su tamaño

#### Scenario: Un solo contenedor

- **WHEN** el script se carga dos veces
- **THEN** existe un solo `#opencarrito-root`

#### Scenario: Color de marca

- **WHEN** el sitio declara `:root { --oc-color-primary: #b00020 }`
- **THEN** el botón «Continuar» usa ese color

### Requirement: Accesibilidad del panel

El panel MUST ser un diálogo modal con nombre accesible «Carrito de compras», MUST mover el foco a su interior al abrirse, MUST mantenerlo dentro mientras está abierto, MUST cerrarse con la tecla Escape y con un botón «Cerrar», y al cerrarse MUST devolver el foco al elemento que lo abrió. Todos los controles MUST poder usarse con teclado y tener nombre accesible.

#### Scenario: Abrir y cerrar con teclado

- **WHEN** se abre el panel desde un botón del sitio con la tecla Enter y luego se pulsa Escape
- **THEN** el panel se cierra y el foco vuelve a ese botón

#### Scenario: Foco atrapado

- **WHEN** con el panel abierto se pulsa Tab desde el último control
- **THEN** el foco pasa al primer control del panel

#### Scenario: Nombres accesibles

- **WHEN** se inspeccionan los controles de una línea de `Polera negra`
- **THEN** sus nombres accesibles son «Aumentar cantidad de Polera negra», «Disminuir cantidad de Polera negra» y «Quitar Polera negra»

### Requirement: El widget no altera el sitio

El widget MUST NOT cambiar estilos ni atributos de elementos del sitio, salvo bloquear el desplazamiento de la página mientras el panel está abierto y el contenido de texto de los elementos de las clases que este spec define. MUST NOT cargar recursos de terceros.

#### Scenario: Sin peticiones al cargar

- **WHEN** la página carga el script y el comprador agrega productos y abre el panel
- **THEN** el widget no hizo ninguna petición de red
