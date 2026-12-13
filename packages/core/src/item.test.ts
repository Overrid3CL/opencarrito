import { describe, expect, it } from 'vitest'
import { parseItemAttributes, validateItem, type Item } from './item'

const validAttrs = {
  'data-item-id': 'polera-negra',
  'data-item-name': 'Polera negra',
  'data-item-price': '12990',
}

function attributes(problems: { attribute: string }[]): string[] {
  return problems.map((problem) => problem.attribute)
}

function fields(problems: { field: string }[]): string[] {
  return problems.map((problem) => problem.field)
}

describe('parseItemAttributes', () => {
  it('acepta un producto completo y aplica los límites de la tabla', () => {
    const result = parseItemAttributes({
      ...validAttrs,
      'data-item-url': 'https://ejemplo.cl/polera',
      'data-item-image': 'https://ejemplo.cl/polera.jpg',
      'data-item-description': '  Algodón  ',
      'data-item-quantity': '3',
      'data-item-max-quantity': '5',
    })
    expect(result).toEqual({
      ok: true,
      quantity: 3,
      item: {
        id: 'polera-negra',
        name: 'Polera negra',
        price: 12990,
        url: 'https://ejemplo.cl/polera',
        image: 'https://ejemplo.cl/polera.jpg',
        description: 'Algodón',
        maxQuantity: 5,
      },
    })
  })

  it('usa cantidad 1 cuando data-item-quantity falta', () => {
    const result = parseItemAttributes(validAttrs)
    expect(result.ok).toBe(true)
    if (result.ok) expect(result.quantity).toBe(1)
  })

  it('Precio con formato de persona', () => {
    for (const price of ['12.990', '$12990']) {
      const result = parseItemAttributes({ ...validAttrs, 'data-item-price': price })
      expect(result.ok).toBe(false)
      if (!result.ok) expect(attributes(result.problems)).toContain('data-item-price')
    }
  })

  it('Falta el identificador', () => {
    const result = parseItemAttributes({
      'data-item-name': 'Polera negra',
      'data-item-price': '12990',
    })
    expect(result.ok).toBe(false)
    if (!result.ok) expect(attributes(result.problems)).toContain('data-item-id')
  })

  it('Varios problemas', () => {
    const result = parseItemAttributes({
      'data-item-id': 'polera-negra',
      'data-item-price': '12990',
      'data-item-quantity': '0',
    })
    expect(result.ok).toBe(false)
    if (!result.ok) {
      const names = attributes(result.problems)
      expect(names).toContain('data-item-name')
      expect(names).toContain('data-item-quantity')
    }
  })

  it.each([
    ['id de un carácter', { 'data-item-id': 'a' }, true],
    ['id de 100 caracteres', { 'data-item-id': 'a'.repeat(100) }, true],
    ['id de 101 caracteres', { 'data-item-id': 'a'.repeat(101) }, false],
    ['id con espacio', { 'data-item-id': 'polera negra' }, false],
    ['nombre recortado de 200', { 'data-item-name': ` ${'n'.repeat(200)} ` }, true],
    ['nombre de 201', { 'data-item-name': 'n'.repeat(201) }, false],
    ['nombre en blanco', { 'data-item-name': '   ' }, false],
    ['precio 1', { 'data-item-price': '1' }, true],
    ['precio máximo', { 'data-item-price': '999999999999' }, true],
    ['precio 0', { 'data-item-price': '0' }, false],
    ['precio de 13 dígitos', { 'data-item-price': '1000000000000' }, false],
    ['cantidad 999', { 'data-item-quantity': '999' }, true],
    ['cantidad 1000', { 'data-item-quantity': '1000' }, false],
    ['máximo 1', { 'data-item-max-quantity': '1' }, true],
    ['máximo 0', { 'data-item-max-quantity': '0' }, false],
    ['url de 2000', { 'data-item-url': 'u'.repeat(2000) }, true],
    ['url de 2001', { 'data-item-url': 'u'.repeat(2001) }, false],
    ['imagen de 2001', { 'data-item-image': 'i'.repeat(2001) }, false],
    ['descripción de 1000', { 'data-item-description': 'd'.repeat(1000) }, true],
    ['descripción de 1001', { 'data-item-description': 'd'.repeat(1001) }, false],
  ])('%s', (_name, patch, ok) => {
    const result = parseItemAttributes({ ...validAttrs, ...patch })
    expect(result.ok).toBe(ok)
  })
})

describe('validateItem', () => {
  const item: Item = { id: 'polera-negra', name: 'Polera negra', price: 12990 }

  it('acepta un objeto y cantidad por defecto 1', () => {
    expect(validateItem(item)).toEqual({ ok: true, item, quantity: 1 })
  })

  it('Producto inválido', () => {
    const result = validateItem({ id: 'x', name: '', price: 12.5 })
    expect(result.ok).toBe(false)
    if (!result.ok) {
      const names = fields(result.problems)
      expect(names).toContain('name')
      expect(names).toContain('price')
    }
  })

  it('rechaza una cantidad fuera de 1 a 999', () => {
    const result = validateItem(item, 0)
    expect(result.ok).toBe(false)
    if (!result.ok) expect(fields(result.problems)).toContain('quantity')
  })

  it('rechaza un valor que no es un objeto', () => {
    const result = validateItem('polera')
    expect(result.ok).toBe(false)
    if (!result.ok) {
      expect(fields(result.problems)).toEqual(expect.arrayContaining(['id', 'name', 'price']))
    }
  })
})

describe('opciones (data-item-options y data-item-selected)', () => {
  const polAttrs = {
    'data-item-id': 'poleron-gris',
    'data-item-name': 'Polerón gris',
    'data-item-price': '24990',
  }
  const optionsAttr = JSON.stringify([
    { name: 'Talla', values: ['S', 'M', { name: 'XL', price_delta: 2000 }] },
  ])

  function problemsOf(attrs: Record<string, string>): string[] {
    const result = parseItemAttributes({ ...polAttrs, ...attrs })
    if (result.ok) return []
    return result.problems.map((problem) => problem.attribute)
  }

  it('Botón con opciones: normaliza los valores escritos como cadena', () => {
    const result = parseItemAttributes({ ...polAttrs, 'data-item-options': optionsAttr })
    expect(result.ok).toBe(true)
    if (!result.ok) return
    expect(result.item.options).toEqual([
      {
        name: 'Talla',
        values: [
          { name: 'S', price_delta: 0 },
          { name: 'M', price_delta: 0 },
          { name: 'XL', price_delta: 2000 },
        ],
      },
    ])
    expect(result.item.selected).toBeUndefined()
  })

  it('Opción ya elegida en la página', () => {
    const result = parseItemAttributes({
      ...polAttrs,
      'data-item-options': optionsAttr,
      'data-item-selected': '{"Talla":"XL"}',
    })
    expect(result.ok && result.item.selected).toEqual({ Talla: 'XL' })
  })

  it('Una selección parcial es válida', () => {
    const two = JSON.stringify([
      { name: 'Talla', values: ['S'] },
      { name: 'Color', values: ['Gris'] },
    ])
    const result = parseItemAttributes({ ...polAttrs, 'data-item-options': two, 'data-item-selected': '{"Color":"Gris"}' })
    expect(result.ok && result.item.selected).toEqual({ Color: 'Gris' })
  })

  it('JSON ilegible nombra data-item-options', () => {
    expect(problemsOf({ 'data-item-options': 'Talla: S, M' })).toEqual(['data-item-options'])
    expect(problemsOf({ 'data-item-options': '' })).toEqual(['data-item-options'])
    expect(problemsOf({ 'data-item-options': 'null' })).toEqual(['data-item-options'])
    expect(problemsOf({ 'data-item-options': '{"name":"Talla"}' })).toEqual(['data-item-options'])
  })

  it('Valor repetido o nombre demasiado largo nombra data-item-options', () => {
    const repeated = JSON.stringify([{ name: 'Talla', values: ['M', 'M'] }])
    const long = JSON.stringify([{ name: 'x'.repeat(51), values: ['M'] }])
    const longValue = JSON.stringify([{ name: 'Talla', values: ['y'.repeat(51)] }])
    expect(problemsOf({ 'data-item-options': repeated })).toEqual(['data-item-options'])
    expect(problemsOf({ 'data-item-options': long })).toEqual(['data-item-options'])
    expect(problemsOf({ 'data-item-options': longValue })).toEqual(['data-item-options'])
  })

  it('Selección que no existe nombra data-item-selected', () => {
    expect(
      problemsOf({ 'data-item-options': optionsAttr, 'data-item-selected': '{"Talla":"XXL"}' }),
    ).toEqual(['data-item-selected'])
    expect(
      problemsOf({ 'data-item-options': optionsAttr, 'data-item-selected': '{"Color":"Rojo"}' }),
    ).toEqual(['data-item-selected'])
    expect(problemsOf({ 'data-item-options': optionsAttr, 'data-item-selected': 'XL' })).toEqual([
      'data-item-selected',
    ])
    expect(problemsOf({ 'data-item-options': optionsAttr, 'data-item-selected': '["XL"]' })).toEqual([
      'data-item-selected',
    ])
    // sin opciones declaradas no hay nada que elegir
    expect(problemsOf({ 'data-item-selected': '{"Talla":"M"}' })).toEqual(['data-item-selected'])
  })

  it('reglas de tamaño: hasta 5 opciones y de 1 a 50 valores', () => {
    const five = Array.from({ length: 5 }, (_, i) => ({ name: `O${i}`, values: ['a'] }))
    expect(problemsOf({ 'data-item-options': JSON.stringify(five) })).toEqual([])
    expect(problemsOf({ 'data-item-options': JSON.stringify([...five, { name: 'O5', values: ['a'] }]) })).toEqual([
      'data-item-options',
    ])
    const values = (n: number) => JSON.stringify([{ name: 'T', values: Array.from({ length: n }, (_, i) => `v${i}`) }])
    expect(problemsOf({ 'data-item-options': values(50) })).toEqual([])
    expect(problemsOf({ 'data-item-options': values(51) })).toEqual(['data-item-options'])
    expect(problemsOf({ 'data-item-options': values(0) })).toEqual(['data-item-options'])
  })

  it('nombres: se recortan, cuentan caracteres y no admiten control ni repetidos entre opciones', () => {
    const trimmed = parseItemAttributes({
      ...polAttrs,
      'data-item-options': JSON.stringify([{ name: '  Talla ', values: [' M '] }]),
    })
    expect(trimmed.ok && trimmed.item.options?.[0]).toEqual({ name: 'Talla', values: [{ name: 'M', price_delta: 0 }] })
    const fifty = JSON.stringify([{ name: 'ñ'.repeat(50), values: ['😀'.repeat(50)] }])
    expect(problemsOf({ 'data-item-options': fifty })).toEqual([])
    expect(problemsOf({ 'data-item-options': JSON.stringify([{ name: 'Ta\u0007lla', values: ['M'] }]) })).toEqual([
      'data-item-options',
    ])
    expect(problemsOf({ 'data-item-options': JSON.stringify([{ name: '  ', values: ['M'] }]) })).toEqual([
      'data-item-options',
    ])
    const dup = JSON.stringify([{ name: 'Talla', values: ['M'] }, { name: 'Talla', values: ['L'] }])
    expect(problemsOf({ 'data-item-options': dup })).toEqual(['data-item-options'])
    // mayúsculas y tildes cuentan
    const cased = JSON.stringify([{ name: 'Talla', values: ['M', 'm'] }])
    expect(problemsOf({ 'data-item-options': cased })).toEqual([])
  })

  it('price_delta: entero con signo, hasta el máximo, y sin campos desconocidos', () => {
    const delta = (value: unknown) =>
      problemsOf({ 'data-item-options': JSON.stringify([{ name: 'T', values: [{ name: 'a', price_delta: value }] }]) })
    expect(delta(-1000)).toEqual([])
    expect(delta(1.5)).toEqual(['data-item-options'])
    expect(delta('2000')).toEqual(['data-item-options'])
    expect(delta(null)).toEqual(['data-item-options'])
    expect(delta(1_000_000_000_000)).toEqual(['data-item-options'])
    const typo = JSON.stringify([{ name: 'T', values: [{ name: 'a', priceDelta: 5 }] }])
    expect(problemsOf({ 'data-item-options': typo })).toEqual(['data-item-options'])
    const extra = JSON.stringify([{ name: 'T', values: ['a'], extra: 1 }])
    expect(problemsOf({ 'data-item-options': extra })).toEqual(['data-item-options'])
  })

  it('el precio mínimo debe ser al menos 1 y el máximo no pasar de 999999999999', () => {
    const cheap = { ...polAttrs, 'data-item-price': '1000' }
    const minus = (n: number) => JSON.stringify([{ name: 'T', values: [{ name: 'a', price_delta: n }] }])
    expect(parseItemAttributes({ ...cheap, 'data-item-options': minus(-999) }).ok).toBe(true)
    expect(parseItemAttributes({ ...cheap, 'data-item-options': minus(-1000) }).ok).toBe(false)
    const top = { ...polAttrs, 'data-item-price': '999999999999' }
    expect(parseItemAttributes({ ...top, 'data-item-options': minus(1) }).ok).toBe(false)
    expect(parseItemAttributes({ ...top, 'data-item-options': minus(0) }).ok).toBe(true)
  })

  it('el precio mínimo suma el más barato de cada opción', () => {
    const two = JSON.stringify([
      { name: 'T', values: [{ name: 'a', price_delta: -600 }] },
      { name: 'C', values: [{ name: 'b', price_delta: -500 }] },
    ])
    expect(parseItemAttributes({ ...polAttrs, 'data-item-price': '1100', 'data-item-options': two }).ok).toBe(false)
    expect(parseItemAttributes({ ...polAttrs, 'data-item-price': '1101', 'data-item-options': two }).ok).toBe(true)
  })
})

describe('validateItem con opciones (API de JavaScript)', () => {
  it('Agregar con opciones: acepta options y selected como objetos', () => {
    const result = validateItem({
      id: 'poleron-gris',
      name: 'Polerón gris',
      price: 24990,
      options: [{ name: 'Talla', values: ['M', { name: 'XL', price_delta: 2000 }] }],
      selected: { Talla: 'XL' },
    })
    expect(result.ok && result.item.options?.[0]?.values).toEqual([
      { name: 'M', price_delta: 0 },
      { name: 'XL', price_delta: 2000 },
    ])
    expect(result.ok && result.item.selected).toEqual({ Talla: 'XL' })
  })

  it('las mismas reglas que los atributos: field options y selected', () => {
    const bad = validateItem({ id: 'a', name: 'A', price: 1000, options: 'Talla', selected: {} })
    expect(!bad.ok && fields(bad.problems)).toEqual(['options'])
    const worse = validateItem({
      id: 'a',
      name: 'A',
      price: 1000,
      options: [{ name: 'Talla', values: ['M'] }],
      selected: { Talla: 'XL' },
    })
    expect(!worse.ok && fields(worse.problems)).toEqual(['selected'])
  })

  it('un producto sin opciones queda como antes: sin options ni selected', () => {
    const result = validateItem({ id: 'a', name: 'A', price: 1000, options: [], selected: {} })
    expect(result).toEqual({ ok: true, quantity: 1, item: { id: 'a', name: 'A', price: 1000 } })
  })
})

describe('peso del producto (data-item-weight)', () => {
  const base = { 'data-item-id': 'polera-negra', 'data-item-name': 'Polera negra', 'data-item-price': '12990' }

  it('lee los gramos como entero', () => {
    for (const [text, grams] of [['250', 250], ['0', 0], ['1000000', 1_000_000]] as const) {
      const result = parseItemAttributes({ ...base, 'data-item-weight': text })
      expect(result.ok).toBe(true)
      if (result.ok) expect(result.item.weight).toBe(grams)
    }
  })

  it('sin atributo no hay peso', () => {
    const result = parseItemAttributes(base)
    expect(result.ok).toBe(true)
    if (result.ok) expect('weight' in result.item).toBe(false)
  })

  it('rechaza lo que no son gramos enteros', () => {
    for (const text of ['-1', '1000001', '2.5', '1.000', '250 g', '', ' 250', '1e3']) {
      const result = parseItemAttributes({ ...base, 'data-item-weight': text })
      expect(result.ok, text).toBe(false)
      if (!result.ok) expect(result.problems.map((p) => p.attribute)).toContain('data-item-weight')
    }
  })

  it('la API JavaScript valida igual', () => {
    expect(validateItem({ id: 'a', name: 'A', price: 1, weight: 300 }).ok).toBe(true)
    expect(validateItem({ id: 'a', name: 'A', price: 1, weight: 'tres' }).ok).toBe(false)
    expect(validateItem({ id: 'a', name: 'A', price: 1, weight: -5 }).ok).toBe(false)
    expect(validateItem({ id: 'a', name: 'A', price: 1, weight: 2.5 }).ok).toBe(false)
  })
})
