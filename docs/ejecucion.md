# Plan de ejecución — F0, F1a y F1b

Cómo se reparte el trabajo. Cada fila es un change en `openspec/changes/<id>/`
y se entrega en un pull request.

## Orden y dependencias

| # | Change | Depende de | Qué deja funcionando | Migraciones |
|---|---|---|---|---|
| 1 | `f0-01-importar-base` | — | Repositorio con la base, compilando y con CI en verde | — |
| 2 | `f0-02-login-dev` | 1 | Entrar al panel sin WorkOS en desarrollo; pruebas E2E en verde | — |
| 3 | `f0-03-workspace-js` | 1 | `packages/core` y `packages/widget` compilando; el servidor sirve el widget | — |
| 4 | `f0-04-primitivas-comercio` | 1 | Montos, IVA, RUT, regiones y cifrado, con tests | — |
| 5 | `f1a-01-tienda` | 2, 4 | Configuración de tienda, dominios, claves publicables, `GET /config` | 300–304 |
| 6 | `f1a-02-catalogo` | 5 | `PUT /api/v1/catalog` y listado en el panel | 310–314 |
| 7 | `f1a-03-pedidos` | 6 | Crear y consultar pedidos por la API pública | 320–324 |
| 8 | `f1a-04-pagos` | 7 | Pagar con la pasarela simulada; reconciliación | 330–334 |
| 9 | `f1a-05-flow` | 8 | Credenciales de pasarela y adaptador de Flow probado contra un servidor de prueba; modo real bloqueado | 335–339 |
| 10 | `f1a-06-correos` | 8 | Correos al comprador y al comerciante | — |
| 11 | `f1a-07-panel-pedidos` | 8 | Listado y detalle de pedidos en el panel | — |
| 12 | `f1a-08-widget-carrito` | 3 | Botones, carrito y API JavaScript | — |
| 13 | `f1a-09-widget-checkout` | 12, 8 | Checkout completo contra el servidor | — |
| 14 | `f1a-10-astro` | 6, 11, 13 | Integración Astro, tienda de ejemplo y prueba de punta a punta | — |
| 15 | `f1a-11-retirar-ejemplos` | 11, 14 | Fuera las features de ejemplo de la base | — |
| 16 | `f1a-12-verificar-flow` | 9, 14 | Compra hecha contra el ambiente de pruebas de Flow; se desbloquea el modo real (necesita una cuenta de Flow) | — |

**Antes de empezar 1:** debe estar mezclado en la base
[Overrid3CL/boilerplate-saas-workos#13](https://github.com/Overrid3CL/boilerplate-saas-workos/pull/13)
(quita nombres de proyectos anteriores). `f0-01` lo comprueba y se detiene si falta.

## Qué se puede hacer en paralelo

```
Ola 0   1
Ola 1   2 · 3 · 4                 (tres agentes)
Ola 2   5 → 6 → 7 → 8             (un agente, en cadena)   ‖   12   (otro agente)
Ola 3   9 · 10 · 11               (hasta tres agentes)      ‖   13
Ola 4   14
Ola 5   15
Aparte  16                        (cuando haya cuenta de Flow; no bloquea a nadie)
```

- La cadena 5 → 8 es secuencial a propósito: cada change usa lo que dejó el
  anterior y todos tocan los archivos compartidos.
- 12 (`f1a-08-widget-carrito`) no depende del servidor: puede avanzar durante
  toda la ola 2.
- 13 (`f1a-09-widget-checkout`) necesita 12 y el servidor con pagos (8).
- 16 (`f1a-12-verificar-flow`) lo empieza el autor del proyecto cuando tenga
  credenciales del ambiente de pruebas de Flow. Ningún otro change lo espera,
  pero F1a no está lista sin él: hasta entonces Flow solo funciona en modo de prueba.
- Un change no empieza hasta que **todas** sus dependencias están mezcladas en `main`.

## F1b

Primera tanda, ya especificada:

| # | Change | Depende de | Qué deja funcionando | Migraciones |
|---|---|---|---|---|
| 17 | `f1b-01-acciones-pedido` | 10, 11 | Cancelar un pedido y marcarlo como despachado, con correo al comprador | 340–344 |
| 18 | `f1b-02-webhook-pedido-pagado` | 8 | Webhook firmado `order.paid` hacia el sistema del comerciante | 345–349 |
| 19 | `f1b-03-publicar-astro` | 14 | `@opencarrito/astro` instalable desde npm (la primera publicación necesita al dueño del repositorio) | — |

Segunda tanda. Las seis siguen el
[ADR-0013](adr/0013-calculo-del-total-y-cotizacion.md), que fija cómo se
calcula el total:

| # | Change | Depende de | Qué deja funcionando | Migraciones |
|---|---|---|---|---|
| 20 | `f1b-04-cotizacion` | 17, 18 | Una sola calculadora y `POST /quotes`; el Resumen del widget muestra números del servidor | 350–354 |
| 21 | `f1b-05-variantes` | 20 | Opciones con modificador de precio (talla, color) | 355–359 |
| 22 | `f1b-06-cupones` | 21 | Cupones de código, porcentuales o de monto fijo | 360–364 |
| 23 | `f1b-07-despacho-por-zona` | 22, 25 | Costo de despacho por región y comuna, con tramos de peso | 365–369 |
| 24 | `f1b-08-datos-factura` | 25 | Datos de factura en el checkout | 370–374 |
| 25 | `f1b-09-comunas` | 20 | Lista de comunas; la comuna se elige de la lista y el servidor la valida | 375–379 (no usa ninguna) |
| 26 | `f1b-10-widget-en-dos-archivos` | 21 | El checkout del widget se carga bajo demanda desde un segundo archivo ([ADR-0014](adr/0014-widget-en-dos-archivos.md)) | — |
| 27 | `f1b-11-boleta-o-factura` | 24 | El paso Datos ofrece «Boleta» o «Factura» en lugar de la casilla «Necesito factura» | — |

La tanda tenía cuatro changes reservados (20 a 23). Al escribir el ADR quedó
claro que las cuatro funcionalidades necesitan primero la cotización, así que
se agregó `f1b-04-cotizacion` al principio y los demás se corrieron un número.

Las comunas vivían dentro de 23. Se sacaron a un change propio (25) para que
la tanda se pueda hacer en dos carriles:

```
17 · 18 · 19                (hasta tres agentes; 19 no comparte archivos con los otros dos)
20 ─┬─ 21 → 22 ─┬─ 23       (carril del cálculo)
    └─ 25 ──────┴─ 24       (carril de los datos; 24 solo necesita 25)
```

- 26 nació al medir: después de 21 el widget pesa 23 675 bytes de un límite
  de 25 000 y lo que falta no cabe. 26 separa el checkout en un segundo
  archivo con su propio límite. **23, 24 y 25 entran después de 26.** 22
  puede entrar antes si cabe; si no, también espera.
- 20 espera a 17 y 18 porque agrega `discount_total` al pedido que muestran el
  panel, los correos y el cuerpo del webhook.
- 21, 22 y 23 no dependen entre sí por lo que hacen, pero los tres cambian la
  calculadora, la creación del pedido, el contrato público, el Resumen del
  widget, los correos y el cuerpo del webhook. Por eso van en cadena y no en
  paralelo.
- 25 no toca la calculadora: agrega la lista de comunas, valida la comuna del
  pedido y cambia el campo de comuna del widget por un selector. Por eso
  puede avanzar a la vez que 21 y 22.
- 23 necesita 22 (calculadora con cupón) y 25 (comunas). 24 solo necesita 25.
- Los dos carriles comparten el contrato público, la validación del pedido,
  el paso Datos del widget y el presupuesto de tamaño del widget. Sus PR se
  mezclan de a uno y el segundo se actualiza contra `main` antes de mezclarse.
- Las migraciones se aplican por número de versión pendiente, no por orden de
  llegada: que 24 (370–374) entre antes que 22 (360–364) no rompe nada.
- 17 y 18 tocan los mismos archivos compartidos entre sí y con 15
  (`f1a-11-retirar-ejemplos`). Se mezclan de a uno. Si 15 todavía no está en
  `main`, va primero: es el que más líneas mueve en esos archivos.
- 17, 18 y 19 no dependen de 16 (`f1a-12-verificar-flow`): se prueban con la
  pasarela simulada.

## Archivos compartidos

Varios changes agregan líneas a los mismos archivos. Regla: los PR que tocan un
archivo compartido **se mezclan de a uno**. Quien viene después actualiza su
rama con `main` (`git fetch origin main && git merge origin/main`), resuelve el
conflicto conservando **ambas** adiciones, vuelve a correr las verificaciones y
recién entonces pide revisión. Nunca se resuelve un conflicto borrando las
líneas del otro change.

| Archivo | Por qué se toca |
|---|---|
| `cmd/api/main.go` | Crear la feature, conectar sus rutas y registrar sus tareas periódicas |
| `internal/platform/server/router.go` | Montar rutas del panel |
| `internal/platform/migrateall/catalog.go` y `testdata/catalog.golden` | Registrar migraciones |
| `internal/platform/permission/legacy.go` | Repartir permisos nuevos entre roles |
| `web/lib/permissions.ts`, `web/lib/settings-nav.ts` y el menú lateral | Permisos y navegación |
| `docs/openapi.yaml` | Rutas nuevas de `/api/v1` |
| `Dockerfile`, `.github/workflows/ci.yml`, `Makefile` | Compilación y CI |

`internal/feature/publicapi/routes.go` **no** es un archivo compartido: las
rutas de la API pública quedan todas escritas en `f1a-01`; los changes
siguientes solo entregan handlers desde `cmd/api/main.go`.

## Migraciones

La numeración es global: un número repetido rompe el arranque. Cada change usa
**solo** su rango de la tabla de arriba, empezando por el primero. Los números
que no use quedan libres para correcciones de ese mismo dominio.

## Definición de «listo» para cualquier change

1. Todas las casillas de `tasks.md` marcadas.
2. Cada escenario de `specs/` tiene un test que lo cita por nombre.
3. Pasan, sin tests saltados:

   ```bash
   make lint
   cd web && bun run lint && bunx tsc -b && bun run test && bun run build
   make test
   openspec validate <id-del-change> --strict
   ```

   `openspec` es el CLI de OpenSpec. Sin instalarlo:
   `bunx @fission-ai/openspec@2.3.0 validate <id-del-change> --strict`.

   Los changes que tocan `packages/` agregan además `bun run --filter '*' test`
   y `bun run --filter '*' build` desde la raíz.
4. CI en verde en el pull request.
5. El PR sigue la plantilla y no toca archivos fuera del alcance del change.
6. La descripción del PR cierra su issue con una palabra que GitHub reconoce:
   `Closes #<número>`. «Cierra #<número>» no lo cierra.

### Pull requests en cadena

Cuando un agente hace varios changes seguidos (5 → 6 → 7 → 8), cada PR puede
tener como base la rama del anterior. Dos consecuencias:

- El job `e2e` solo corre en PR cuya base es `main`. En un PR apilado queda
  omitido, así que el agente lo corre localmente (`cd web && bunx playwright test`)
  y pega la salida en el PR.
- Los PR de una cadena se mezclan con **commit de mezcla**, no con squash: con
  squash, el PR siguiente entra en conflicto con su propia base. Después de
  mezclar uno, el arquitecto cambia la base del siguiente a `main`.

## Cómo se despacha un change a un agente

1. Se abre un issue con la plantilla «Change de OpenSpec». El issue **no copia**
   el contenido del change: solo lo nombra.
2. Se lanza el agente con esta instrucción, cambiando el id:

   ```
   Implementa el change openspec/changes/<id>/ de este repositorio.
   Antes de escribir código lee AGENTS.md completo y los archivos del change en
   este orden: proposal.md, design.md, specs/, tasks.md.
   Sigue las tareas en orden, marca cada casilla al terminarla y abre un pull
   request con la plantilla del repositorio cuando pasen las verificaciones de
   la sección «Listo». Si algo no está definido, detente y pregunta en el issue.
   ```

3. El arquitecto revisa el PR contra los specs. Después del merge archiva el
   change con `openspec archive <id>`, lo que mueve sus requisitos a
   `openspec/specs/`.

## Quién hace qué

| Rol | Hace |
|---|---|
| Arquitecto | ADR, contratos, changes, revisión de cada PR, archivado |
| Agente implementador | Un change por vez, siguiendo `tasks.md` |
| Autor del proyecto | Decide alcance, crea cuentas externas (WorkOS, Flow), mezcla los PR |
