# tienda-de-ejemplo Specification

## Purpose

Define la tienda de demostración y la prueba de punta a punta que comprueba el recorrido completo de F1a: del botón en un sitio Astro al pedido pagado en el panel.

## Requirements

### Requirement: Datos de demostración

`cmd/seed-shop-demo` MUST dejar, de forma repetible, un usuario y una organización de demostración con tienda configurada (despacho a 3990 y retiro habilitado), sus claves publicables y una API key de escritura, y MUST escribir esos valores en `examples/astro-basic/.env`. MUST negarse a correr en producción.

#### Scenario: Primera ejecución

- **WHEN** se ejecuta `go run ./cmd/seed-shop-demo` sobre una base migrada
- **THEN** existe el usuario `demo@opencarrito.test` con una organización `Tienda Demo`
- **THEN** `examples/astro-basic/.env` contiene `PUBLIC_OPENCARRITO_KEY`, `OPENCARRITO_API_URL` y `OPENCARRITO_SECRET_KEY`

#### Scenario: Segunda ejecución

- **WHEN** se ejecuta de nuevo
- **THEN** no se duplican el usuario, la organización ni la tienda, y el archivo `.env` queda con una API key válida

#### Scenario: Producción

- **WHEN** se ejecuta con `APP_ENV=production`
- **THEN** termina con error sin modificar la base

### Requirement: Sitio de ejemplo

`examples/astro-basic` MUST ser un sitio Astro estático con al menos tres productos, una portada que los lista, una página por producto, un elemento que abre el carrito con el contador de unidades, y la integración configurada desde variables de entorno.

#### Scenario: Compilación del ejemplo

- **WHEN** se ejecuta `bun run build` en `examples/astro-basic` con el `.env` de demostración y el servidor local arriba
- **THEN** la compilación termina bien y el catálogo del servidor tiene los productos del sitio

### Requirement: Compra aprobada de punta a punta

El sistema MUST completar, en un navegador real y sin intervención, una compra con la pasarela simulada desde el sitio de ejemplo.

#### Scenario: Compra aprobada

- **WHEN** un comprador agrega 2 unidades de un producto, completa sus datos con despacho, pulsa «Pagar» y elige «Aprobar» en la pasarela simulada
- **THEN** vuelve al sitio y ve «¡Gracias por tu compra!» con el número de pedido
- **THEN** el contador del carrito muestra `0`
- **THEN** en el panel, con el usuario de demostración, `/orders?mode=test` muestra ese pedido como «Pagado»

### Requirement: Compra rechazada y reintento

El sistema MUST permitir reintentar el pago de un pedido cuyo primer intento fue rechazado.

#### Scenario: Rechazo y reintento

- **WHEN** el comprador elige «Rechazar» en la pasarela simulada
- **THEN** vuelve al sitio y ve «El pago no se completó» con su carrito intacto
- **WHEN** pulsa «Intentar de nuevo», paga y elige «Aprobar»
- **THEN** ve «¡Gracias por tu compra!» y en el panel existe un solo pedido con dos intentos de pago

### Requirement: El precio del navegador no manda

El sistema MUST cobrar el precio del catálogo aunque el HTML de la página se modifique en el navegador.

#### Scenario: Precio manipulado

- **WHEN** antes de agregar el producto se cambia en la página su `data-item-price` a `1`, y el comprador avanza hasta pagar
- **THEN** el panel del widget muestra «Los precios cambiaron» con el precio real
- **WHEN** el comprador confirma y paga
- **THEN** el pedido del panel tiene el total calculado con el precio del catálogo

### Requirement: Producto fuera del catálogo

El sistema MUST rechazar la compra de un producto que el catálogo no tiene.

#### Scenario: Botón inventado

- **WHEN** se inserta en la página un botón con un `data-item-id` que no existe en el catálogo y se intenta comprar
- **THEN** el widget muestra «Ya no está disponible» en esa línea y no se crea ningún pedido

### Requirement: Estilos aislados en un navegador real

El panel del widget MUST verse igual en una página con estilos agresivos, y MUST respetar las variables `--oc-*` del sitio.

#### Scenario: Página hostil

- **WHEN** la página de prueba declara `button { display: none !important }` y `* { font-size: 40px !important }`
- **THEN** el botón «Continuar» del panel es visible y su tamaño de letra calculado es el del widget

#### Scenario: Color de marca

- **WHEN** la página declara `:root { --oc-color-primary: rgb(176, 0, 32) }`
- **THEN** el color de fondo calculado del botón «Continuar» es `rgb(176, 0, 32)`

### Requirement: La prueba corre en la integración continua

La prueba de punta a punta MUST ejecutarse en CI contra un servidor con `AUTH_DRIVER=dev`, la pasarela simulada y `MAIL_DRIVER=log`, sin acceso a servicios externos.

#### Scenario: Job de CI

- **WHEN** se abre un pull request hacia `main`
- **THEN** el job `e2e-shop` siembra los datos, compila el ejemplo, ejecuta los escenarios y falla si alguno falla
