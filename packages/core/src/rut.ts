export function normalizeRut(input: string): string | null {
  const cleaned = removeFormatting(input)
  if (cleaned.length < 2) return null

  let body = cleaned.slice(0, -1)
  let dv = cleaned.slice(-1).toUpperCase()
  if (dv !== 'K' && !isDigit(dv)) return null

  for (const char of body) {
    if (!isDigit(char)) return null
  }

  body = body.replace(/^0+/, '')
  if (body === '' || body.length > 8) return null

  const expected = calculateDV(body)
  if (dv !== expected) return null
  return `${body}-${dv}`
}

function removeFormatting(value: string): string {
  let result = ''
  for (const char of value) {
    if (char !== '.' && char !== ' ' && char !== '-') result += char
  }
  return result
}

function isDigit(char: string): boolean {
  return char >= '0' && char <= '9'
}

function calculateDV(body: string): string {
  const multipliers = [2, 3, 4, 5, 6, 7]
  let sum = 0
  let multiplierIdx = 0
  for (let i = body.length - 1; i >= 0; i--) {
    sum += Number(body[i]) * multipliers[multiplierIdx]
    multiplierIdx = (multiplierIdx + 1) % multipliers.length
  }
  const remainder = 11 - (sum % 11)
  if (remainder === 11) return '0'
  if (remainder === 10) return 'K'
  return String(remainder)
}
