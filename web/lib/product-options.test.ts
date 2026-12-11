import { describe, expect, it } from 'vitest'
import { chosenOptionsText, describeOptions, formatPriceDelta } from './product-options'

describe('formatPriceDelta', () => {
  it('muestra el signo y el monto, y nada si es 0', () => {
    expect(formatPriceDelta(2000)).toBe('+$2.000')
    expect(formatPriceDelta(-1000)).toBe('−$1.000')
    expect(formatPriceDelta(0)).toBe('')
  })
})

describe('describeOptions', () => {
  it('escribe una línea por opción con el modificador solo donde no es 0', () => {
    expect(
      describeOptions([
        {
          name: 'Talla',
          values: [
            { name: 'S', priceDelta: 0 },
            { name: 'M', priceDelta: 0 },
            { name: 'XL', priceDelta: 2000 },
          ],
        },
        {
          name: 'Color',
          values: [
            { name: 'Gris', priceDelta: 0 },
            { name: 'Claro', priceDelta: -500 },
          ],
        },
      ]),
    ).toEqual(['Talla: S, M, XL (+$2.000)', 'Color: Gris, Claro (−$500)'])
  })

  it('sin opciones no devuelve líneas', () => {
    expect(describeOptions([])).toEqual([])
    expect(describeOptions(undefined)).toEqual([])
  })
})

describe('chosenOptionsText', () => {
  it('une las opciones elegidas con un punto medio', () => {
    expect(
      chosenOptionsText([
        { name: 'Talla', value: 'XL', priceDelta: 2000 },
        { name: 'Estampado', value: 'Con estampado', priceDelta: 3000 },
      ]),
    ).toBe('Talla: XL · Estampado: Con estampado')
  })

  it('no interpreta HTML', () => {
    expect(chosenOptionsText([{ name: 'Talla', value: '<b>XL</b>', priceDelta: 0 }])).toBe('Talla: <b>XL</b>')
  })

  it('sin opciones queda vacío', () => {
    expect(chosenOptionsText([])).toBe('')
    expect(chosenOptionsText(undefined)).toBe('')
  })
})
