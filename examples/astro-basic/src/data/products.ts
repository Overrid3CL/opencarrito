/** Mismo formato que `data-item-options`: un valor es un nombre o `{ name, price_delta }`. */
export type ProductOption = { name: string; values: (string | { name: string; price_delta: number })[] }

export type Product = {
  id: string
  name: string
  price: number
  /** Peso de una unidad en gramos; el despacho por zonas lo usa para elegir la tarifa. */
  weightGrams: number
  description: string
  color: string
  options?: ProductOption[]
}

/** Cuatro productos inventados solo para el ejemplo (sin imágenes de terceros). */
export const products: Product[] = [
  {
    id: 'cuaderno-lino',
    name: 'Cuaderno de lino',
    price: 8990,
    weightGrams: 450,
    description: 'Tapa dura, 120 hojas punteadas. Ideal para notas de viaje.',
    color: '#3d5a46',
  },
  {
    id: 'lapiz-carbon',
    name: 'Lápiz de carbón',
    price: 2490,
    weightGrams: 20,
    description: 'Mina suave 4B. Viene en estuche de cartón reciclado.',
    color: '#2b2b2b',
  },
  {
    id: 'regla-aluminio',
    name: 'Regla de aluminio',
    price: 3990,
    weightGrams: 180,
    description: '30 cm, bordes biselados. Grabado en milímetros y pulgadas.',
    color: '#6b7c8a',
  },
  {
    id: 'bolso-lona',
    name: 'Bolso de lona',
    price: 14990,
    weightGrams: 900,
    description: 'Lona encerada con correa ajustable. Elige tamaño y color.',
    color: '#8a6d3b',
    options: [
      { name: 'Tamaño', values: ['Chico', { name: 'Grande', price_delta: 3000 }] },
      { name: 'Color', values: ['Natural', { name: 'Grafito', price_delta: 1000 }] },
    ],
  },
]

export function productById(id: string): Product | undefined {
  return products.find((p) => p.id === id)
}
