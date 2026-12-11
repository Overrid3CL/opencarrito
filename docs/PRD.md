# PRD — Opencarrito

| | |
|---|---|
| **Estado** | Vigente para F0 y F1a |
| **Última revisión** | 2026-12-06 |

## 1. Problema

Un comerciante chileno con un sitio estático (Astro, Hugo, HTML plano) que
quiere vender tiene dos caminos: migrar a una plataforma de tienda completa, o
integrar a mano una pasarela de pago y construir carrito, checkout y gestión de
pedidos. Los carritos «pegables» que existen no cobran con pasarelas chilenas
ni manejan pesos sin decimales, IVA incluido o despacho por comuna.

## 2. Para quién

| Persona | Qué necesita |
|---|---|
| **Desarrollador que integra** | Agregar venta a un sitio que ya existe en una tarde, sin backend propio. |
| **Comerciante** | Ver pedidos pagados, saber qué despachar y a quién. No sabe programar. |
| **Comprador** | Pagar con los medios que ya usa, desde el teléfono, sin crear cuenta. |

El primer usuario real es un sitio Astro del propio autor. Mientras no exista
un segundo comerciante, ese sitio decide las prioridades.

## 3. Propuesta

Un servidor autoalojable y un widget. El desarrollador marca sus botones con
atributos `data-item-*`, carga un script y conecta una pasarela. El catálogo se
publica solo al compilar el sitio. El comerciante recibe un correo por cada
venta y ve los pedidos en un panel.

## 4. Principios de producto

1. **El sitio es del comerciante.** No imponemos plantilla, CMS ni catálogo propio.
2. **Chile primero.** Pesos enteros, IVA incluido en el precio, RUT, regiones y comunas, pasarelas locales.
3. **Autoalojable de verdad.** Un servidor y una base de datos. Ver la excepción de WorkOS en §9.
4. **Nunca tocamos datos de tarjeta.** Todas las pasarelas son por redirección.
5. **Poco y terminado.** Una función entra cuando un comerciante real la necesita.

## 5. Alcance por fase

Solo F0 y F1a están especificadas en detalle (`openspec/changes/`). Las demás
son intención y se especifican cuando la fase anterior esté en uso.

### F0 — Fundaciones

Base importada y en verde, inicio de sesión local para desarrollo, espacio de
trabajo JavaScript y primitivas de comercio (montos, IVA, RUT, cifrado).

### F1a — Primera venta ⭐

Un solo camino, completo y probado de punta a punta:

1. El comerciante configura su tienda: dominios, costo de envío fijo, retiro en tienda, credenciales de Flow.
2. El sitio publica su catálogo al compilar.
3. El comprador agrega productos, completa sus datos, revisa el total calculado por el servidor y paga en Flow.
4. El pedido queda pagado. Comprador y comerciante reciben un correo.
5. El comerciante ve el pedido en el panel.

**Fuera de F1a, a propósito:** variantes y campos personalizados, descuentos,
despacho por comuna o por peso, boleta o factura electrónica, reembolsos desde
el panel, cuentas de comprador, inventario, webhooks salientes, segunda
pasarela, más idiomas, personalización de plantillas.

**F1a está lista cuando**, en un sitio Astro de ejemplo y con Flow en ambiente
de pruebas:

- Se compra un producto y el pedido queda `paid`.
- Repetir diez veces la notificación de la pasarela no duplica nada.
- Cambiar el precio en el navegador no cambia lo que se cobra.
- Llegan el correo al comprador y el correo al comerciante.
- La prueba de punta a punta con la pasarela simulada corre en CI.

### F1b — Tienda usable

Campos personalizados con modificadores de precio (talla, color), cupones de
código, despacho por región y comuna con tramos de peso, datos de factura,
cancelar pedido, marcar como despachado con número de seguimiento, webhook
saliente `order.paid`.

### F2 en adelante (sin especificar)

| Fase | Intención |
|---|---|
| F2 | Mercado Pago, reembolsos, inventario, transferencia manual, validación por rastreo del sitio (para quien no puede publicar catálogo), documentos tributarios electrónicos mediante un proveedor por definir |
| F3 | Cuentas de comprador, carritos abandonados, productos digitales, editor de correos |
| F4 | Webpay Plus, suscripciones, tarifas de couriers |
| F5 | Versión alojada multi-tienda con cobro, más pasarelas |

## 6. No-objetivos

- **Compatibilidad con Snipcart.** Tomamos la idea de los atributos `data-item-*` porque es buena. No ofrecemos alias, API espejo ni migrador.
- Marketplace de varios vendedores, punto de venta físico, CMS o gestor de productos.
- Pasarelas internacionales.
- Formularios de tarjeta embebidos.

## 7. Requisitos no funcionales

| Tema | Requisito |
|---|---|
| Integridad del cobro | El monto cobrado es siempre el calculado por el servidor desde el catálogo. |
| Idempotencia | Notificaciones, retornos y reintentos repetidos no cambian el resultado. |
| Aislamiento | Ninguna consulta cruza datos entre tiendas. Hay test por feature. |
| Privacidad | Solo se piden los datos necesarios para vender y despachar. Los tokens no se registran en logs. |
| Widget | Dos archivos: la entrada pesa menos de 18 kB comprimida y el checkout, que se carga bajo demanda, menos de 25 kB ([ADR-0014](adr/0014-widget-en-dos-archivos.md)). No rompe los estilos del sitio, usable con teclado. |
| Operación | Un contenedor y un PostgreSQL. Migraciones al arrancar. |
| Calidad | Cada change entra con tests y CI en verde. |

## 8. Métricas de éxito de F1a

- Una venta real cobrada en producción en el sitio del autor.
- Tiempo de integración en un sitio Astro nuevo: menos de una hora siguiendo la guía.
- Cero diferencias entre monto cobrado y total del pedido.

## 9. Dependencias y riesgos

| Riesgo | Efecto | Qué hacemos |
|---|---|---|
| **El panel depende de WorkOS** para iniciar sesión | Quien autoaloja necesita una cuenta de WorkOS. No es «un solo comando» | Se documenta en la guía de instalación. Para desarrollo y CI hay un inicio de sesión local (ADR-0002) |
| API de Flow sin verificar por nosotros | El adaptador puede partir de supuestos falsos | `f1a-05-flow` empieza verificando la documentación oficial y deja el modo real bloqueado; `f1a-12-verificar-flow` lo desbloquea después de una compra en el ambiente de pruebas |
| Quien implementa es un modelo simple | Decisiones incoherentes entre changes | Contratos congelados, tareas pequeñas, tests de aceptación, revisión de cada PR |
| Obligaciones legales (boleta, retracto, datos personales) | Un comerciante puede incumplir usando solo F1a | F1a no emite documentos tributarios: el comerciante los emite por su cuenta y la guía lo dice. Las obligaciones se revisan con un abogado antes de ofrecer una versión alojada |
| Un solo comerciante real | Se construye para un caso | Aceptado hasta F1b |

## 10. Decisiones abiertas

| # | Pregunta | Cuándo se decide |
|---|---|---|
| 1 | Proveedor de documentos tributarios electrónicos | Antes de F2 |
| 2 | Proveedor de correo para producción (hoy la base trae Resend) | Antes de la primera venta real |
| 3 | Dominio donde vive el servidor respecto del sitio | Al desplegar el primer sitio |

## 11. Decisiones resueltas

| # | Pregunta | Decisión |
|---|---|---|
| 4 | Distribución del widget por npm además del servidor | Por npm se publica **solo** la integración de Astro (`@opencarrito/astro`). El widget se sigue sirviendo desde el servidor de Opencarrito; `@opencarrito/core` no se publica (va incluido dentro del paquete de Astro). |
