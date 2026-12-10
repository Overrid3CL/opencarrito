import { describe, expect, it } from 'vitest'
import { mergeFound } from './merge'
import type { Found } from './scan'

function item(
  file: string,
  partial: {
    id: string
    name: string
    price: number
    description?: string
    maxQuantity?: number
    url?: string
  },
): Found {
  return { file, item: partial }
}

describe('mergeFound', () => {
  it('Productos en varias páginas: un producto por id', () => {
    const { products, conflicts } = mergeFound([
      item('index.html', { id: 'polera-negra', name: 'Polera negra', price: 12990 }),
      item('productos/polera-negra/index.html', {
        id: 'polera-negra',
        name: 'Polera negra',
        price: 12990,
      }),
      item('productos/polera-blanca/index.html', {
        id: 'polera-blanca',
        name: 'Polera blanca',
        price: 11990,
      }),
    ])
    expect(conflicts).toEqual([])
    expect(products.map((p) => p.id)).toEqual(['polera-blanca', 'polera-negra'])
  })

  it('Formato del catálogo: productos ordenados por id', () => {
    const { products } = mergeFound([
      item('z.html', { id: 'zeta', name: 'Z', price: 1 }),
      item('a.html', { id: 'alfa', name: 'A', price: 2 }),
    ])
    expect(products.map((p) => p.id)).toEqual(['alfa', 'zeta'])
  })

  it('Mismo producto con dos precios: conflicto con ambos archivos y precios', () => {
    const { products, conflicts } = mergeFound([
      item('index.html', { id: 'polera-negra', name: 'Polera negra', price: 12990 }),
      item('oferta.html', { id: 'polera-negra', name: 'Polera negra', price: 13990 }),
    ])
    expect(products).toEqual([])
    expect(conflicts).toHaveLength(1)
    expect(conflicts[0]?.field).toBe('price')
    expect(conflicts[0]?.values).toEqual([
      { file: 'index.html', value: '12990' },
      { file: 'oferta.html', value: '13990' },
    ])
  })

  it('Diferencias que no importan: quantity/description no conflictúan; gana el primer archivo', () => {
    const { products, conflicts } = mergeFound([
      item('b.html', {
        id: 'polera-negra',
        name: 'Polera negra',
        price: 12990,
        description: 'segunda',
      }),
      item('a.html', {
        id: 'polera-negra',
        name: 'Polera negra',
        price: 12990,
        description: 'primera',
      }),
    ])
    expect(conflicts).toEqual([])
    expect(products).toHaveLength(1)
    expect(products[0]?.description).toBe('primera')
  })
})
