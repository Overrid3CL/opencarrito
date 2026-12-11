# ADR-0014: El widget se entrega en dos archivos

- **Estado:** Aceptada
- **Fecha:** 2026-12-11

## Contexto

El [ADR-0010](0010-widget.md) fijó un único archivo `opencarrito.js` con un
límite de 25 000 bytes comprimido, y dejó anotado que cargar el checkout bajo
demanda «se evaluará cuando el tamaño lo pida». El
[ADR-0013](0013-calculo-del-total-y-cotizacion.md), punto 13, previó esa salida
si las funcionalidades de F1b no cabían.

Medido con la comprobación de CI después de `f1b-05-variantes`: 23 675 bytes.
Quedan 1 325 y faltan cupones, despacho por zona, datos de factura y comunas,
que estiman entre 2 000 y 2 900. Las dos estimaciones ya cumplidas quedaron
cortas. No cabe.

Casi todo lo que falta, y buena parte de lo que ya hay, es checkout: los pasos
Datos, Resumen y Resultado, la máquina de estados, las validaciones y las
llamadas a la API. Una visita que no compra descarga todo eso sin usarlo.

## Decisión

1. **Dos archivos.** `opencarrito.js` (la entrada) tiene lo que toda página
   necesita: configuración, carrito, botones, el panel con el paso Carrito, la
   API de JavaScript y los eventos. `opencarrito-checkout.js` tiene el
   checkout: Datos, Resumen, Resultado, su máquina de estados y sus llamadas a
   la API.
2. **La entrada carga el checkout cuando hace falta**, con una etiqueta
   `<script>` cuya dirección sale de la dirección de la propia entrada (mismo
   directorio). Empieza a cargarlo en segundo plano cuando el panel se abre
   con algún producto, y lo exige al pasar del Carrito a Datos y al volver de
   la pasarela de pago.
3. **El checkout es autocontenido.** Lleva su propia copia de Preact y de lo
   que usa de `packages/core`. No comparte módulos con la entrada. Lo único
   común es un **contrato** pequeño y explícito: una función `mount` y los
   objetos que la entrada le pasa (configuración, carrito, eventos, cerrar el
   panel).
4. **El contrato tiene número de versión.** La entrada lo envía; el checkout
   lo compara con el que implementa. Si no coinciden, el checkout no intenta
   funcionar: muestra «Hay una versión nueva del carrito. Recarga la página
   para continuar.» con el botón «Recargar». El carrito sobrevive a la recarga
   porque vive en `localStorage`.
5. **Presupuestos por archivo**, comprimidos con gzip y comprobados en CI: la
   entrada **18 000 bytes**; el checkout **25 000 bytes**. El de la entrada es
   lo que paga cada visita y por eso es el más estricto.
6. **Si el checkout no carga** (sin red, bloqueado), el paso Carrito sigue
   funcionando y «Continuar» muestra «No pudimos cargar el pago. Revisa tu
   conexión.» con «Reintentar».
7. **Nada cambia para el comerciante.** El fragmento de instalación, la
   integración de Astro, `window.OpencarritoSettings` y la API de JavaScript
   son los mismos. Quien use una política de seguridad de contenido ya permite
   el origen del servidor para la entrada; el segundo archivo sale del mismo
   origen.

## Por qué el checkout no comparte Preact con la entrada

Una página puede quedar abierta horas. Si entre medio se despliega una versión
nueva, el comprador tiene en memoria la entrada antigua y al continuar descarga
el checkout nuevo. Si los dos compartieran módulos internos, cualquier cambio
interno rompería esa compra de una forma imposible de probar. Con un checkout
autocontenido solo puede romperse el contrato, que es pequeño, cambia poco y
tiene número: cuando cambia, el comprador ve un aviso claro en vez de un error.

El costo es duplicar Preact (unos 4 500 bytes comprimidos) para quien compra.
Quien solo mira descarga bastante menos que hoy.

## Consecuencias

- El punto 8 del ADR-0010 y el punto 13 del ADR-0013 quedan reemplazados por
  los presupuestos de este ADR. Los changes de F1b que faltan miden el archivo
  que tocan contra su límite.
- El requisito «archivo único» de `widget-distribucion` cambia a «dos archivos
  y ningún otro».
- Hay un paso de red más antes de pagar. La carga en segundo plano al abrir el
  panel lo esconde en el caso normal.
- El contrato entre los dos archivos pasa a ser una interfaz que hay que
  cuidar: se cambia con un número nuevo, no en silencio.

## Alternativas descartadas

- **Subir el límite.** Es lo más barato y lo descartó el ADR-0013: el límite
  existe para que el script no pese en sitios ajenos, y el checkout va a
  seguir creciendo.
- **Compartir Preact por un objeto global.** Ahorra los bytes duplicados y
  deja la compra expuesta a cualquier diferencia de versión entre archivos.
- **Nombre del segundo archivo con hash e inmutable.** Resuelve la caché pero
  no la página que quedó abierta: la entrada antigua pediría un archivo que el
  servidor nuevo ya no tiene.
- **Módulos ES con `import()`.** Obliga a instalar el widget con
  `type="module"` y cambia el fragmento de todos los comerciantes.
