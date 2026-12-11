import type { Item } from '@opencarrito/core'
import { cleanup, fireEvent, render, screen } from '@testing-library/preact'
import { options } from 'preact'
import { afterEach, describe, expect, it } from 'vitest'
import { createEventBus } from '../events'
import { createStore, type Store } from '../store'
import { App } from './App'

const TEST_KEY = 'pk_test_abcdefghijklmnopqrstuvwx'
const polera: Item = { id: 'polera-negra', name: 'Polera negra', price: 12990 }

options.debounceRendering = (callback) => callback()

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

async function flushEffects() {
  await new Promise((resolve) => setTimeout(resolve, 50))
}

describe('Panel del carrito', () => {
  const stores: Store[] = []

  afterEach(() => {
    cleanup()
    for (const store of stores) store.destroy()
    stores.length = 0
    document.body.innerHTML = ''
  })

  function boot(testMode = false) {
    const events = createEventBus()
    const store = createStore({ publicKey: TEST_KEY, events, storage: memoryStorage() })
    stores.push(store)
    render(<App store={store} testMode={testMode} />)
    return { store, events }
  }

  it('Cambiar cantidad desde el panel', () => {
    const { store } = boot()
    store.add(polera, 1, { open: true })
    fireEvent.click(screen.getByRole('button', { name: 'Aumentar cantidad de Polera negra' }))
    const line = document.querySelector('.oc-line')
    expect(line?.textContent).toContain('2')
    expect(line?.querySelector('[data-oc-line-total]')?.textContent).toBe('$25.980')
    expect(document.querySelector('[data-oc-subtotal]')?.textContent).toBe('$25.980')
  })

  it('Carrito vacío', () => {
    const { store } = boot()
    store.add(polera, 1, { open: true })
    fireEvent.click(screen.getByRole('button', { name: 'Quitar Polera negra' }))
    expect(screen.getByText('Tu carrito está vacío')).toBeTruthy()
    expect((screen.getByRole('button', { name: 'Continuar' }) as HTMLButtonElement).disabled).toBe(true)
  })

  it('Modo de prueba', () => {
    const { store } = boot(true)
    store.open()
    expect(screen.getByText('Modo de prueba')).toBeTruthy()
  })

  it('Tope por producto', () => {
    const { store } = boot()
    store.add({ ...polera, maxQuantity: 5 }, 4, { open: true })
    store.add({ ...polera, maxQuantity: 5 }, 3)
    expect(screen.getByText('Máximo 5 unidades')).toBeTruthy()
    expect(store.getState().cart.lines[0]?.quantity).toBe(5)
  })

  it('Carrito lleno', () => {
    const { store } = boot()
    for (let index = 0; index < 100; index++) {
      store.add({ id: `p${index}`, name: `Producto ${index}`, price: 1000 }, 1)
    }
    store.add({ id: 'extra', name: 'Extra', price: 1000 }, 1, { open: true })
    expect(screen.getByText('No caben más productos en el carrito')).toBeTruthy()
    expect(store.getState().cart.lines.some((line) => line.id === 'extra')).toBe(false)
  })

  it('Continuar al checkout', () => {
    const { store, events } = boot()
    const received: unknown[] = []
    events.on('checkout.started', (payload) => received.push(payload))
    store.add(polera, 2, { open: true })
    fireEvent.click(screen.getByRole('button', { name: 'Continuar' }))
    expect(received).toEqual([
      {
        items: [{ ...polera, key: 'polera-negra', selected: {}, quantity: 2 }],
        count: 2,
        subtotal: 25980,
      },
    ])
  })

  it('Abrir por código', () => {
    const { store } = boot()
    store.open()
    expect(screen.getByRole('dialog', { name: 'Carrito de compras' })).toBeTruthy()
    store.close()
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('Nombres accesibles', () => {
    const { store } = boot()
    store.add({ ...polera, name: 'Polera negra' }, 1, { open: true })
    expect(screen.getByRole('button', { name: 'Aumentar cantidad de Polera negra' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Disminuir cantidad de Polera negra' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Quitar Polera negra' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Cerrar' })).toBeTruthy()
  })

  it('Abrir y cerrar con teclado', async () => {
    const { store } = boot()
    const trigger = document.createElement('button')
    trigger.textContent = 'Comprar'
    document.body.append(trigger)
    trigger.addEventListener('click', () => store.add(polera, 1, { open: true }))
    trigger.focus()
    trigger.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    trigger.click()
    await flushEffects()
    expect(screen.getByRole('dialog', { name: 'Carrito de compras' })).toBeTruthy()
    expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Cerrar' }))
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await flushEffects()
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(document.activeElement).toBe(trigger)
  })

  it('Foco atrapado', async () => {
    const { store } = boot()
    store.add(polera, 1, { open: true })
    await flushEffects()
    const dialog = screen.getByRole('dialog')
    const buttons = [...dialog.querySelectorAll('button')]
    const first = buttons[0]
    const last = buttons[buttons.length - 1]
    expect(first).toBeTruthy()
    expect(last).toBeTruthy()
    last?.focus()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }))
    expect(document.activeElement).toBe(first)
  })
})
