import { describe, expect, it, vi } from 'vitest'
import { buildReturnUrl, resolveResultToken, takeOrderTokenFromUrl } from './return-url'

const token = 'a'.repeat(43)

describe('return-url', () => {
  it('Token desconocido o mal formado', () => {
    const replaceState = vi.fn()
    const raw = takeOrderTokenFromUrl(
      'https://shop.example/page?opencarrito_order=abc&x=1',
      replaceState,
    )
    expect(raw).toBe('abc')
    expect(replaceState).toHaveBeenCalledWith('/page?x=1')
    expect(resolveResultToken(raw)).toBeNull()
    expect(resolveResultToken(token)).toBe(token)
  })

  it('quita el parámetro antes de cualquier otra cosa', () => {
    const replaceState = vi.fn()
    takeOrderTokenFromUrl(`https://shop.example/?opencarrito_order=${token}#frag`, replaceState)
    expect(replaceState).toHaveBeenCalledWith('/#frag')
  })

  it('buildReturnUrl sin opencarrito_order ni fragmento', () => {
    expect(buildReturnUrl(`https://shop.example/cart?opencarrito_order=${token}&utm=1#x`)).toBe(
      'https://shop.example/cart?utm=1',
    )
  })
})
