# ADR-0004: Dinero en enteros e IVA incluido

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

El peso chileno no tiene decimales. La base trae `internal/platform/money`, que
trabaja con `float64`. Un peso de diferencia entre el pedido y lo cobrado es un
problema contable.

## Decisión

1. Todo monto se representa con `amount.Minor`, un `int64` en la unidad mínima
   de la moneda. Para CLP, un peso. El paquete es `internal/platform/amount`.
2. En base de datos: `BIGINT` con `CHECK (… >= 0)`. En JSON: número entero.
3. `float64` está prohibido para dinero en código de comercio. El paquete
   `money` de la base no se usa en features de comercio.
4. La única moneda de F1a es `CLP`. Las tablas llevan la columna `currency`
   con `CHECK (currency = 'CLP')` para que agregar otra sea un cambio visible.
5. **Los precios incluyen IVA.** El comerciante publica el precio final.
6. El IVA incluido se calcula **una vez, sobre el total del pedido**, no por
   línea:

```
neto = redondear(total × 100 / 119)     redondeo al entero más cercano, .5 hacia arriba
iva  = total − neto
```

   En enteros: `neto = (total*200 + 119) / 238`.

7. El total se calcula una sola vez en el servidor y ese mismo número se guarda
   en el pedido, se envía a la pasarela y se compara con lo que la pasarela dice
   haber cobrado.

| Total | Neto | IVA |
|---:|---:|---:|
| 1.190 | 1.000 | 190 |
| 1.000 | 840 | 160 |
| 19.990 | 16.798 | 3.192 |
| 1 | 1 | 0 |
| 0 | 0 | 0 |

## Consecuencias

- Los errores de redondeo no existen por construcción.
- En F1a todo producto está afecto a IVA. Los productos exentos entran con una
  columna nueva y un ADR que actualice la fórmula.
- La tasa del 19 % es una constante con nombre en `amount`, no un número
  repetido.

## Alternativas descartadas

- **`decimal` o `NUMERIC`:** innecesario para una moneda sin decimales.
- **IVA por línea:** la suma de los redondeos no cuadra con el total.
