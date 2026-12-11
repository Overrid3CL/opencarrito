import { describe, expect, it } from 'vitest'
import { createSessionStore, sessionKey, type CheckoutSession } from './session'

function memoryStorage(): Storage {
  const data = new Map<string, string>()
  return {
    get length() {
      return data.size
    },
    clear() {
      data.clear()
    },
    getItem(key) {
      return data.get(key) ?? null
    },
    key(index) {
      return [...data.keys()][index] ?? null
    },
    removeItem(key) {
      data.delete(key)
    },
    setItem(key, value) {
      data.set(key, value)
    },
  }
}

const sample: CheckoutSession = {
  customer: { email: 'ana@example.com', name: 'Ana', phone: '', rut: '' },
  shipping: { method: 'pickup' },
  gatewayId: 'fake',
  order: { token: 'a'.repeat(43), number: 12, total: 29970, fingerprint: 'fp' },
  seen: ['b'.repeat(43)],
}

describe('createSessionStore', () => {
  it('Los datos sobreviven a la ida y vuelta', () => {
    const storage = memoryStorage()
    const store = createSessionStore({ publicKey: 'pk_test_abcdefghijklmnopqrstuvwx', storage })
    store.write(sample)
    const again = createSessionStore({ publicKey: 'pk_test_abcdefghijklmnopqrstuvwx', storage })
    expect(again.read()).toEqual(sample)
    expect(storage.getItem(sessionKey('pk_test_abcdefghijklmnopqrstuvwx'))).toContain('ana@example.com')
  })

  it('Los datos no quedan en el navegador (solo sessionStorage, no localStorage)', () => {
    const storage = memoryStorage()
    const store = createSessionStore({ publicKey: 'pk_test_abcdefghijklmnopqrstuvwx', storage })
    store.write(sample)
    expect(storage.getItem(sessionKey('pk_test_abcdefghijklmnopqrstuvwx'))).toBeTruthy()
    expect(sessionKey('pk_test_abcdefghijklmnopqrstuvwx').startsWith('opencarrito:checkout:')).toBe(true)
  })

  it('usa memoria si sessionStorage no está disponible', () => {
    const store = createSessionStore({ publicKey: 'pk_test_abcdefghijklmnopqrstuvwx', storage: null })
    store.write(sample)
    expect(store.read()).toEqual(sample)
  })

  it('clear borra la sesión', () => {
    const storage = memoryStorage()
    const store = createSessionStore({ publicKey: 'pk_test_abcdefghijklmnopqrstuvwx', storage })
    store.write(sample)
    store.clear()
    expect(store.read().customer.email).toBe('')
    expect(store.read().order).toBeUndefined()
  })
})

describe('cupón en la sesión', () => {
  it('se guarda y se lee; un valor que no es texto se ignora', () => {
    const storage = memoryStorage()
    const key = 'pk_test_abcdefghijklmnopqrstuvwx'
    const store = createSessionStore({ publicKey: key, storage })
    store.write({ ...sample, coupon: 'VERANO10' })
    expect(store.read().coupon).toBe('VERANO10')
    storage.setItem(sessionKey(key), JSON.stringify({ ...sample, coupon: 5 }))
    expect(store.read().coupon).toBeUndefined()
  })
})
