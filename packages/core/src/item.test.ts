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
