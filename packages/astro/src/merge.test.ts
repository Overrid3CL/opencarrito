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
    weight?: number
    url?: string
    options?: import('@opencarrito/core').ItemOption[]
    selected?: Record<string, string>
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

  const talla = (delta: number) => [
    {
      name: 'Talla',
      values: [
        { name: 'S', price_delta: 0 },
        { name: 'XL', price_delta: delta },
      ],
    },
  ]

  it('Producto con opciones: el catálogo las trae', () => {
    const { products, conflicts } = mergeFound([
      item('index.html', { id: 'poleron-gris', name: 'Polerón', price: 24990, options: talla(2000) }),
    ])
    expect(conflicts).toEqual([])
    expect(products[0]?.options).toEqual(talla(2000))
  })

  it('Opciones contradictorias: conflicto con ambos archivos', () => {
    const { products, conflicts } = mergeFound([
      item('index.html', { id: 'poleron-gris', name: 'Polerón', price: 24990, options: talla(2000) }),
      item('productos/poleron-gris/index.html', {
        id: 'poleron-gris',
        name: 'Polerón',
        price: 24990,
        options: talla(2500),
      }),
    ])
    expect(products).toEqual([])
    expect(conflicts).toHaveLength(1)
    expect(conflicts[0]?.id).toBe('poleron-gris')
    expect(conflicts[0]?.field).toBe('options')
    expect(conflicts[0]?.values.map((value) => value.file).sort()).toEqual([
      'index.html',
      'productos/poleron-gris/index.html',
    ])
  })

  it('Opciones declaradas en un botón y no en otro también contradicen', () => {
    const { conflicts } = mergeFound([
      item('a.html', { id: 'x', name: 'X', price: 1000, options: talla(0) }),
      item('b.html', { id: 'x', name: 'X', price: 1000 }),
    ])
    expect(conflicts.map((conflict) => conflict.field)).toEqual(['options'])
  })

  it('Distinta selección en cada página: un solo producto y sin selected', () => {
    const { products, conflicts } = mergeFound([
      item('a.html', { id: 'x', name: 'X', price: 1000, options: talla(2000), selected: { Talla: 'S' } }),
      item('b.html', { id: 'x', name: 'X', price: 1000, options: talla(2000), selected: { Talla: 'XL' } }),
    ])
    expect(conflicts).toEqual([])
    expect(products).toHaveLength(1)
    expect(products[0]).not.toHaveProperty('selected')
  })

  it('Producto sin opciones: sin el campo options', () => {
    const { products } = mergeFound([item('a.html', { id: 'x', name: 'X', price: 1000 })])
    expect(products[0]).not.toHaveProperty('options')
  })

  it('Peso: el catálogo trae weight_grams', () => {
    const { products, conflicts } = mergeFound([
      item('index.html', { id: 'polera-negra', name: 'Polera negra', price: 12990, weight: 250 }),
      item('b.html', { id: 'polera-negra', name: 'Polera negra', price: 12990, weight: 250 }),
      item('c.html', { id: 'gorro', name: 'Gorro', price: 5000 }),
    ])
    expect(conflicts).toEqual([])
    expect(products.find((p) => p.id === 'polera-negra')?.weight_grams).toBe(250)
    expect(products.find((p) => p.id === 'gorro')).not.toHaveProperty('weight_grams')
  })

  it('Pesos contradictorios: el conflicto nombra producto, weight y los dos archivos', () => {
    const { products, conflicts } = mergeFound([
      item('a.html', { id: 'polera-negra', name: 'Polera negra', price: 12990, weight: 250 }),
      item('b.html', { id: 'polera-negra', name: 'Polera negra', price: 12990, weight: 300 }),
    ])
    expect(products).toEqual([])
    expect(conflicts).toEqual([
      {
        id: 'polera-negra',
        field: 'weight',
        values: [
          { file: 'a.html', value: '250' },
          { file: 'b.html', value: '300' },
        ],
      },
    ])
  })

  it('Un botón con peso y otro sin peso también se contradicen', () => {
    const { conflicts } = mergeFound([
      item('a.html', { id: 'polera-negra', name: 'Polera negra', price: 12990, weight: 250 }),
      item('b.html', { id: 'polera-negra', name: 'Polera negra', price: 12990 }),
    ])
    expect(conflicts.map((c) => c.field)).toEqual(['weight'])
  })
})
