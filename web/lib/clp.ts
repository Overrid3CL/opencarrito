/** Formatea un entero en pesos chilenos: 12990 → "$12.990". */
export function formatCLP(n: number): string {
  const negative = n < 0
  const digits = Math.trunc(Math.abs(n)).toString()
  const grouped = digits.replace(/\B(?=(\d{3})+(?!\d))/g, '.')
  return `${negative ? '-' : ''}$${grouped}`
}
