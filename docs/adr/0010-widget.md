# ADR-0010: Widget en TypeScript y Preact dentro de Shadow DOM

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

> **Nota (2026-12-11):** el widget ya no es un único archivo ni tiene un único
> límite de tamaño. El [ADR-0014](0014-widget-en-dos-archivos.md) lo separa en
> `opencarrito.js` y `opencarrito-checkout.js` y reemplaza el punto 8 de esta
> decisión. El resto sigue vigente.

## Contexto

El widget se carga en sitios que no controlamos, con estilos y scripts
arbitrarios. Debe pesar poco y no romper ni ser roto por el sitio.

## Decisión

1. **TypeScript + Preact**, compilado con Vite en modo biblioteca a un único
   archivo IIFE: `opencarrito.js`.
2. **Toda la interfaz se dibuja dentro de un Shadow DOM** colgado de un único
   elemento en `<body>`. Los estilos van dentro del shadow root. El tema se
   ajusta con variables CSS con prefijo `--oc-`.
3. **El servidor sirve el widget** en `/static/widget/opencarrito.js`. Quien
   autoaloja obtiene el widget con el mismo binario y la misma versión.
4. **Configuración** en `window.OpencarritoSettings = { publicKey, apiUrl }`,
   definida antes de cargar el script.
5. **Los botones del sitio se detectan por delegación de eventos** sobre
   `document`. Los atributos se leen en el momento del clic. Así funciona con
   navegación del lado del cliente sin volver a inicializar.
6. **Lógica pura en `packages/core`**, sin DOM: interpretar atributos
   `data-item-*`, operaciones del carrito, formato de montos. La usan el widget
   y la integración de Astro, y es la misma regla en ambos lados.
7. **API JavaScript propia y pequeña** en `window.Opencarrito`. No replica la
   de ningún otro producto.
8. **Presupuesto de tamaño:** 25 kB comprimido con gzip en F1a. CI falla si se
   supera.
9. **Solo español de Chile** en F1a. Los textos viven en un solo módulo para
   poder traducir después.
10. Gestor de paquetes: **bun**, con workspaces en la raíz.

## Consecuencias

- Los estilos del sitio no afectan al checkout y viceversa.
- El comerciante personaliza colores y tipografía, no la estructura. La
  sustitución de plantillas queda fuera hasta F3.
- Un solo archivo simplifica la instalación; cargar el checkout bajo demanda se
  evaluará cuando el tamaño lo pida.

## Alternativas descartadas

- **JavaScript sin biblioteca:** el checkout tiene formularios con estado y
  validación; escribirlo a mano cuesta más que los 4 kB de Preact.
- **React:** unas diez veces más pesado para el mismo resultado.
- **iframe:** aísla mejor, pero complica el tamaño adaptable, el foco y la
  comunicación con la página.
