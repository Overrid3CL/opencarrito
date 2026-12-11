# Decisiones de arquitectura (ADR)

Un ADR registra una decisión que afecta a más de un change y la razón por la
que se tomó. Son cortos. Un ADR aceptado no se edita: se reemplaza con uno
nuevo que lo declara «sustituido».

| # | Decisión | Estado |
|---|---|---|
| [0001](0001-base-y-estructura.md) | Base importada y estructura del repositorio | Aceptada |
| [0002](0002-autenticacion-del-panel.md) | Autenticación del panel con WorkOS e inicio de sesión local para desarrollo | Aceptada |
| [0003](0003-tienda-es-organizacion.md) | Una tienda es una organización; modo de prueba por clave | Aceptada |
| [0004](0004-dinero-en-enteros.md) | Dinero en enteros e IVA incluido | Aceptada |
| [0005](0005-validacion-por-catalogo.md) | Precios validados contra un catálogo sincronizado | Aceptada |
| [0006](0006-carrito-local-pedido-en-servidor.md) | Carrito en el navegador, pedido en el servidor | Aceptada |
| [0007](0007-nucleo-de-pagos.md) | Núcleo de pagos: consulta autoritativa y transiciones bajo bloqueo | Aceptada |
| [0008](0008-trabajo-asincrono.md) | Trabajo asíncrono con el outbox y el planificador de la base | Aceptada |
| [0009](0009-api-publica.md) | API pública bajo `/api/public/v1` con clave publicable | Aceptada |
| [0010](0010-widget.md) | Widget en TypeScript y Preact dentro de Shadow DOM | Aceptada |
| [0011](0011-procedencia-del-codigo.md) | Procedencia del código y de los datos | Aceptada |
| [0012](0012-webhooks-salientes.md) | Webhooks salientes | Aceptada |
| [0013](0013-calculo-del-total-y-cotizacion.md) | Cálculo del total y cotización | Aceptada |
| [0014](0014-widget-en-dos-archivos.md) | El widget se entrega en dos archivos | Aceptada |

## Plantilla

```markdown
# ADR-NNNN: Título

- **Estado:** Propuesta | Aceptada | Sustituida por ADR-XXXX
- **Fecha:** AAAA-MM-DD

## Contexto
## Decisión
## Consecuencias
## Alternativas descartadas
```
