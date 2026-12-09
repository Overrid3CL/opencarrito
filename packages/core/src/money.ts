/** Formatea un monto entero en pesos chilenos: 12990 → "$12.990". */
export function formatCLP(amount: number): string {
  const negative = amount < 0
  const digits = Math.trunc(Math.abs(amount)).toString()
  let withDots = ''
  for (let index = 0; index < digits.length; index++) {
    if (index > 0 && (digits.length - index) % 3 === 0) {
      withDots += '.'
    }
    withDots += digits[index]
  }
  return `${negative ? '-' : ''}$${withDots}`
}
