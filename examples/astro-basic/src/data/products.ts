export type Product = {
  id: string
  name: string
  price: number
  description: string
  color: string
}

/** Tres productos inventados solo para el ejemplo (sin imágenes de terceros). */
export const products: Product[] = [
  {
    id: 'cuaderno-lino',
    name: 'Cuaderno de lino',
    price: 8990,
    description: 'Tapa dura, 120 hojas punteadas. Ideal para notas de viaje.',
    color: '#3d5a46',
  },
  {
    id: 'lapiz-carbon',
    name: 'Lápiz de carbón',
    price: 2490,
    description: 'Mina suave 4B. Viene en estuche de cartón reciclado.',
    color: '#2b2b2b',
  },
  {
    id: 'regla-aluminio',
    name: 'Regla de aluminio',
    price: 3990,
    description: '30 cm, bordes biselados. Grabado en milímetros y pulgadas.',
    color: '#6b7c8a',
  },
]

export function productById(id: string): Product | undefined {
  return products.find((p) => p.id === id)
}
