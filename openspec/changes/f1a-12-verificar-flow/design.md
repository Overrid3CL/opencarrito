# Design

## Context

`f1a-05-flow` dejó `flow.Gateway.LiveReady()` devolviendo `false`. Con eso
`payment.LiveAvailable` es falso para Flow y el panel no deja habilitarlo en
modo real. El procedimiento de la compra de prueba quedó escrito en
`docs/pasarelas/flow.md`, sección «Datos de prueba».

## Goals / Non-Goals

**Goals:**
- Comprobar contra Flow, no contra un servidor de prueba, que un cobro se crea,
  se paga y deja el pedido `paid`.
- Dejar constancia en el repositorio, sin credenciales.

**Non-Goals:**
- Automatizar la compra contra Flow en CI.
- Cambiar `payment.Gateway` u otro contrato. Si la compra muestra que hace
  falta, **detente y pregunta en el issue**.

## Decisions

### Quién hace qué

| Paso | Quién |
|---|---|
| Crear la cuenta de pruebas de Flow y guardar sus credenciales en Configuración → Pagos | Autor del proyecto |
| Hacer la compra y juntar la evidencia | Autor del proyecto |
| Corregir documento, adaptador y tests; quitar el bloqueo | Agente o autor |

El agente **no** inventa el resultado de la compra. Si no hay evidencia en el
issue, las tareas de la sección 2 en adelante no empiezan.

### Cómo se hace la compra

1. Servidor en marcha con `OPENCARRITO_SECRETS_KEY` configurada.
2. En Configuración → Pagos: guardar las credenciales de prueba de Flow y
   habilitar Flow en modo de prueba.
3. En `examples/astro-basic`, con la clave publicable de prueba: agregar un
   producto, completar los datos y pagar eligiendo Flow, con los datos de
   prueba de `docs/pasarelas/flow.md`.
4. Volver al sitio y esperar el resultado.

Flow no puede notificar a `localhost`. Sin un servidor alcanzable desde
internet, el pago se completa por el retorno del navegador o por la tarea
`payment.reconcile`. Las dos vías son válidas; se anota cuál ocurrió.

### Evidencia

En el pull request (no en el repositorio): captura del pedido pagado en el
sitio, captura del cobro en el panel de Flow, y las filas de `payment_events`
de ese pago:

```sql
SELECT source, kind, from_status, to_status, created_at
FROM payment_events WHERE payment_id = '<id>' ORDER BY created_at;
```

Antes de pegar nada, revisar que no aparezcan credenciales, la firma ni el
correo de una persona real.

### Registro en `docs/pasarelas/flow.md`

La sección «Estado de verificación» queda así:

```markdown
## Estado de verificación
- Documentación revisada: <fecha>.
- Compra en el ambiente de pruebas: hecha el <fecha>. Monto: <monto> CLP.
  Estado final del pedido: `paid`. Vía: <notificación | retorno | tarea periódica>.
- Diferencias encontradas: <lista, o «ninguna»>.
- Modo real: disponible.
```

### Si algo difiere

Cada diferencia entre Flow y `docs/pasarelas/flow.md` se corrige en este orden:
el documento (con su fuente), el servidor de prueba de `flow_test.go`, un test
que falle por esa diferencia, y recién entonces el adaptador.

### Quitar el bloqueo

Borrar el método `LiveReady` de `flow.Gateway`. No se toca `payment.LiveGate`,
`payment.LiveAvailable` ni el handler: siguen sirviendo para pasarelas futuras.
Los tests de «Flow sin modo real hasta la compra de prueba» se reemplazan por
los de «Flow disponible en modo real».

### Archivos

- **Modifica:** `internal/feature/payment/gateway/flow/flow.go`,
  `internal/feature/payment/handler_settings_test.go`, `docs/pasarelas/flow.md`
  y, solo si hubo diferencias, los demás archivos de `gateway/flow/`.

## Risks / Trade-offs

- **El ambiente de pruebas no es producción.** Una compra de prueba no
  garantiza que las credenciales reales de una tienda funcionen. Queda
  aceptado: es el máximo que se puede comprobar sin dinero real.
- **Evidencia fuera del repositorio.** Las capturas viven en el PR; en el
  repositorio solo queda el resumen. Se acepta para no versionar imágenes con
  datos de una cuenta.
