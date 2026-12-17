# Design

## Context

- `f1b-08-datos-factura` dejó en el paso Datos la casilla «Necesito factura»
  (`packages/widget/src/ui/InvoiceFields.tsx`, `input[name="invoice-requested"]`)
  y, marcada, el grupo «Datos de factura» con seis campos.
- El estado es `InvoiceForm` de `@opencarrito/core`: `requested` más los seis
  campos. `invoiceRequest` devuelve el objeto `invoice` solo con
  `requested` en `true`; el widget lo guarda en `sessionStorage`.
- En el pedido, `invoice` es nulo cuando el comprador no pidió factura. La
  palabra «boleta» no aparece en el widget, en el panel ni en
  `docs/webhooks.md`.
- El paso Datos ya tiene un grupo de dos opciones excluyentes: «Método de
  entrega» (`fieldset.oc-fieldset` con `legend.oc-label` y dos
  `label.oc-radio` con `input[type="radio"]`).
- Presupuesto del widget
  ([ADR-0014](../../../docs/adr/0014-widget-en-dos-archivos.md)): entrada
  18 000 bytes gzip, checkout 25 000. En `main`: 16 216 y 17 685.

## Goals / Non-Goals

**Goals**

- Que el comprador vea las dos alternativas y sepa cuál tiene elegida.
- Que quien integra el webhook sepa qué significa `invoice: null`.

**Non-Goals**

- Cambiar qué datos viajan o se guardan.
- Mostrar el tipo de documento fuera del paso Datos.

## Decisions

### El selector

`InvoiceFields` deja de pintar la casilla y pinta un grupo con el mismo
marcado que «Método de entrega»:

```html
<fieldset class="oc-fieldset">
  <legend class="oc-label">Tipo de documento</legend>
  <label class="oc-radio">
    <input type="radio" name="document-type" value="receipt" /> Boleta
  </label>
  <label class="oc-radio">
    <input type="radio" name="document-type" value="invoice" /> Factura
  </label>
</fieldset>
```

- «Boleta» está elegida cuando `invoice.requested` es `false`; «Factura»
  cuando es `true`. Elegir una opción solo cambia `requested`: los seis
  campos escritos se conservan al volver a «Boleta» y reaparecen al volver a
  «Factura», como hoy al desmarcar y marcar la casilla.
- Debajo del grupo, con «Factura» elegida, va el grupo «Datos de factura»
  sin cambios (mismos campos, mismos `id`, mismas claves de error).
- El grupo se muestra con la misma condición que hoy la casilla:
  `config.invoice.enabled`. Sin ella no hay grupo ni se menciona la boleta.
- Sin estilos nuevos: se usan `oc-fieldset`, `oc-label` y `oc-radio`.

### Textos

En `packages/widget/src/texts.ts`:

| Clave | Texto |
|---|---|
| `documentType` | `Tipo de documento` |
| `receiptOption` | `Boleta` |
| `invoiceOption` | `Factura` |

Se quita `needInvoice`. `invoiceTitle`, `invoiceUnavailable` y los demás no
cambian.

### Lo que no cambia

- `InvoiceForm`, `validateInvoice`, `invoiceRequest`, `buildOrderRequest` y
  la huella del pedido en `@opencarrito/core`. `requested` sigue siendo el
  nombre del campo: `true` es «Factura».
- El formato de lo guardado en `sessionStorage`: una visita empezada con la
  versión anterior sigue leyéndose igual.
- `CHECKOUT_CONTRACT`: la entrada y el checkout intercambian lo mismo.
- La carga de comunas: se piden al elegir «Factura» cuando no hay dirección
  de despacho, igual que al marcar la casilla.
- El aviso «La tienda ya no ofrece factura.» y la vuelta a Datos cuando el
  servidor rechaza `invoice`.
- La API, el contrato público, el panel y los correos.

### Documentación

- `docs/webhooks.md`, fila `invoice`: `null` significa que el pedido va con
  boleta, porque el comprador la eligió o porque la tienda no ofrece
  factura; Opencarrito tampoco emite la boleta.
- `docs/pedidos.md`, sección «Datos de factura»: lo mismo, y que el
  comprador elige entre «Boleta» y «Factura» en el paso Datos.
- En esas dos páginas, «nombre oficial de la comuna» pasa a «nombre de la
  comuna en la lista de Opencarrito»: la lista no viene de una fuente
  oficial ([ADR-0011](../../../docs/adr/0011-procedencia-del-codigo.md)).
- Los comentarios del código que nombran «Necesito factura» se actualizan.

## Risks / Trade-offs

- **Un comprador con la casilla marcada en una visita abierta durante el
  despliegue** ve «Factura» elegida con sus datos: el estado es el mismo.
- **Tamaño**: un grupo de dos radios en lugar de una casilla suma pocos
  bytes al archivo del checkout, que tiene más de 7 000 de holgura. Se anota
  antes y después.
- **`document_type` descartado**: con dos documentos posibles, `invoice`
  nulo o presente ya lo dice. Si algún día hay un tercero (guía, nota de
  venta), se agrega entonces el campo con un change propio.

## Migration Plan

Sin migraciones ni datos que convertir. Se despliega con el widget.
