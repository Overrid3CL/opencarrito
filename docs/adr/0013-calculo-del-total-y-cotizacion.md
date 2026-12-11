# ADR-0013: Cálculo del total y cotización

- **Estado:** Aceptada
- **Fecha:** 2026-12-10

## Contexto

Hasta F1a el total de un pedido es `subtotal + costo fijo de despacho`. El
widget lo calcula por su cuenta con los precios de los botones y el costo que
trae `GET /config`, lo envía como `expected_total` y el servidor lo compara con
el suyo (ADR-0005).

F1b agrega cuatro cosas que cambian ese cálculo o lo que lo rodea: opciones con
modificador de precio (talla, color), cupones, despacho por región y comuna con
tramos de peso, y datos de factura. Con ellas el widget ya no puede calcular el
total solo: no conoce los cupones ni las tarifas, y no debe conocerlos.

Si cada funcionalidad decide por separado en qué orden se aplica, cómo redondea
y qué guarda el pedido, el resultado son cuatro reglas que no calzan. Este ADR
las fija una vez.

## Decisión

1. **Una sola calculadora, en el servidor.** El paquete
   `internal/feature/order/pricing` es el único lugar que calcula líneas y
   totales. Es puro: recibe el carrito, los productos, el destino, el cupón y
   las tarifas ya leídos, y devuelve el resultado. No toca la base ni HTTP.
2. **Cotización: `POST /api/public/v1/quotes`.** Recibe lo mismo que un pedido
   sin los datos del comprador y devuelve las líneas y los totales. No guarda
   nada ni reserva nada. Usa exactamente el mismo camino de código que la
   creación del pedido, de modo que un pedido enviado con `expected_total`
   igual al `total` de una cotización hecha con los mismos datos se crea, salvo
   que algo haya cambiado entre las dos peticiones.
3. **El widget muestra en el Resumen solo números del servidor.** Deja de
   calcular el total. `expected_total` y `409 total_changed` se mantienen como
   la confirmación final: cubren el tiempo entre la cotización y el pedido.
   El subtotal del panel del carrito sigue siendo local y es solo informativo.
4. **Fórmula, en este orden:**
   1. precio unitario = precio del catálogo + suma de los modificadores de las
      opciones elegidas;
   2. total de la línea = precio unitario × cantidad;
   3. `subtotal` = suma de las líneas;
   4. `discount_total` = descuento del cupón sobre el `subtotal`, nunca mayor
      que el `subtotal`. El cupón no descuenta el despacho;
   5. `shipping_total` = 0 con retiro; con despacho, el costo fijo o la tarifa
      de la zona según el peso del carrito;
   6. `total` = `subtotal` − `discount_total` + `shipping_total`;
   7. `tax_included` = IVA contenido en el `total` (misma regla que hoy).
5. **Solo enteros.** Un cupón porcentual usa un porcentaje entero de 1 a 100 y
   su descuento es `subtotal × porcentaje / 100` con división entera, es
   decir, redondeado hacia abajo. Como todo monto está acotado por
   `amount.Max` (999 999 999 999), el producto cabe en 64 bits.
6. **Los totales siempre tienen la misma forma:** `subtotal`,
   `discount_total`, `shipping_total`, `total` y `tax_included`.
   `discount_total` es 0 cuando no hay cupón.
7. **No hay pedidos de total 0.** Opencarrito no tiene un flujo de pedido
   gratuito: un cupón que dejaría el total en 0 no se aplica.
8. **Un cupón por pedido.** No se acumulan.
9. **Una línea es un producto más las opciones elegidas.** El mismo producto
   puede ir en varias líneas si las opciones difieren. La cantidad máxima de
   un producto se cuenta sumando todas sus líneas.
10. **El catálogo sincronizado sigue siendo la única fuente** (ADR-0005). Las
    opciones, sus modificadores y el peso de un producto llegan por la
    sincronización. Los atributos del botón sirven para mostrar y para que la
    integración de Astro los extraiga; el servidor nunca los recibe del
    navegador como precios.
11. **El pedido guarda todo lo que explica su total:** opciones elegidas con
    su modificador, código de cupón y descuento, zona y peso del despacho.
    Cambiar después el catálogo, un cupón o una tarifa no altera un pedido ya
    creado.
12. **El contrato público crece agregando campos.** Los cambios que no son
    aditivos están contados y cada uno lo declara su change:
    - `duplicated` pasa a significar «mismo producto y mismas opciones dos
      veces» (variantes);
    - `shipping.address.comuna` deja de ser texto libre y debe ser una comuna
      de la región indicada (despacho por zona);
    - `shipping.delivery.cost` de `GET /config` puede ser `null` cuando el
      despacho se calcula por zona (despacho por zona).
    No hay tiendas en producción todavía, así que no se mantiene
    compatibilidad con la forma anterior.
13. **Presupuesto del widget.** El límite de 25 000 bytes con gzip se
    mantiene. Cada change de F1b que toque el widget informa en su PR el
    tamaño antes y después. Si no cabe, el change **se detiene y lo dice**; no
    sube el límite ni quita funciones de otro change. La salida prevista en
    ese caso es separar el checkout en un segundo archivo que se carga al
    pasar del carrito a los datos, en un change propio.
    **Ocurrió después de `f1b-05-variantes`: ver el
    [ADR-0014](0014-widget-en-dos-archivos.md), que fija los límites
    vigentes.**

## Consecuencias

- El Resumen necesita una petición más. Si la cotización falla por red, el
  comprador ve un aviso y un botón para reintentar; no puede pagar con un
  total que el servidor no confirmó.
- Hay un solo lugar donde corregir una regla de precio y un solo conjunto de
  pruebas que la cubre.
- La cotización permite probar códigos de cupón. Los cupones no son secretos:
  se protegen con el límite de peticiones y con el tope de usos.
- Los cinco changes de esta tanda tocan los mismos archivos (calculadora,
  creación del pedido, contrato, Resumen del widget, correos, cuerpo del
  webhook). Van en cadena, de a uno.
- El presupuesto del widget queda justo. Hoy pesa cerca de 21 100 bytes y la
  estimación para las cuatro funcionalidades es de 3 000 a 4 000 bytes. Es una
  estimación, no una medición.

## Alternativas descartadas

- **Repetir las reglas en el widget.** Dos implementaciones del mismo cálculo
  terminan discrepando, y los cupones y las tarifas tendrían que viajar al
  navegador.
- **Usar `409 total_changed` como cotización.** Todo pedido con cupón o con
  despacho por zona fallaría una vez antes de crearse, y consumiría el límite
  de creación de pedidos.
- **Guardar el carrito en el servidor.** Resuelve lo mismo y permite más cosas
  (carritos abandonados), pero agrega estado, limpieza y datos personales
  antes de que alguien compre. Queda fuera de F1.
- **Porcentajes con decimales o redondeo al más cercano.** No aportan nada en
  pesos chilenos y obligan a definir más casos.
- **Cupones acumulables o que descuentan el despacho.** Se pueden agregar
  después sin cambiar la fórmula; hoy solo multiplican los casos de prueba.
