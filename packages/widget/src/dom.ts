import { count, formatCLP, parseItemAttributes, subtotal, type Cart, type Item } from '@opencarrito/core'
import type { Store } from './store'

const ATTRIBUTES = [
  'data-item-id',
  'data-item-name',
  'data-item-price',
  'data-item-url',
  'data-item-image',
  'data-item-description',
  'data-item-quantity',
  'data-item-max-quantity',
  'data-item-options',
  'data-item-selected',
] as const

function readAttributes(element: Element): Record<string, string | undefined> {
  const attrs: Record<string, string | undefined> = {}
  for (const name of ATTRIBUTES) {
    const value = element.getAttribute(name)
    if (value !== null) attrs[name] = value
  }
  return attrs
}

function resolveURL(value: string | undefined): string | undefined {
  if (!value) return value
  try {
    return new URL(value, window.location.href).href
  } catch {
    return value
  }
}

function withAbsoluteURLs(item: Item): Item {
  const next: Item = { ...item }
  const url = resolveURL(item.url)
  const image = resolveURL(item.image)
  if (url !== undefined) next.url = url
  if (image !== undefined) next.image = image
  return next
}

function targetElement(target: EventTarget | null): Element | null {
  if (target instanceof Element) return target
  if (target instanceof Node) return target.parentElement
  return null
}

export function writeCounters(cart: Cart) {
  const units = String(count(cart))
  const total = formatCLP(subtotal(cart))
  for (const element of document.querySelectorAll('.opencarrito-items-count')) {
    if (element.textContent !== units) element.textContent = units
  }
  for (const element of document.querySelectorAll('.opencarrito-total-price')) {
    if (element.textContent !== total) element.textContent = total
  }
}

export function activateDOM(store: Store): { destroy(): void } {
  const onClick = (event: Event) => {
    if (!(event instanceof MouseEvent)) return
    const element = targetElement(event.target)
    if (!element) return

    const addButton = element.closest('.opencarrito-add-item')
    if (addButton) {
      if (addButton.tagName === 'A' || addButton.closest('form')) event.preventDefault()
      const parsed = parseItemAttributes(readAttributes(addButton))
      if (!parsed.ok) {
        const detail = parsed.problems.map((problem) => problem.attribute).join(', ')
        console.error(`[opencarrito] ${detail}`)
        return
      }
      store.add(withAbsoluteURLs(parsed.item), parsed.quantity, { open: true })
      return
    }

    if (element.closest('.opencarrito-checkout')) store.open()
  }

  document.addEventListener('click', onClick)
  const refresh = () => writeCounters(store.getState().cart)
  refresh()
  const unsubscribe = store.subscribe(refresh)

  let pending: { kind: 'frame' | 'timeout'; id: number } | null = null
  const cancelPending = () => {
    if (!pending) return
    if (pending.kind === 'frame' && typeof globalThis.cancelAnimationFrame === 'function') {
      globalThis.cancelAnimationFrame(pending.id)
    } else {
      globalThis.clearTimeout(pending.id)
    }
    pending = null
  }
  const observer = new MutationObserver(() => {
    if (pending) return
    const run = () => {
      pending = null
      if (typeof document === 'undefined') return
      refresh()
    }
    const raf = globalThis.requestAnimationFrame
    if (typeof raf === 'function') pending = { kind: 'frame', id: raf(run) }
    else pending = { kind: 'timeout', id: globalThis.setTimeout(run, 0) }
  })
  observer.observe(document.body, { childList: true, subtree: true })

  return {
    destroy() {
      document.removeEventListener('click', onClick)
      unsubscribe()
      observer.disconnect()
      cancelPending()
    },
  }
}
