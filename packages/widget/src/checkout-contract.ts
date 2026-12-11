/**
 * Contrato entre `opencarrito.js` (la entrada) y `opencarrito-checkout.js`.
 *
 * Los dos archivos son autocontenidos: cada uno lleva su propia copia de
 * Preact y de `@opencarrito/core`. Este módulo lo importan los dos solo por
 * sus tipos y por el número de versión; nada más cruza de un lado al otro.
 * Por el contrato pasan únicamente datos, funciones y elementos del DOM:
 * ningún componente, hook ni nodo virtual de Preact.
 *
 * Si cambia la forma de `CheckoutDeps`, de `CheckoutHandle` o de
 * `CheckoutView`, o si el checkout empieza a usar un método de `store`,
 * `session` o `events` que antes no usaba, SUBE `CHECKOUT_CONTRACT`.
 * Hoy el checkout usa de `store`: getState, subscribe, add, setQuantity,
 * remove, clear, open, close; de `session`: read, write; de `events`: emit.
 */
import type { EventBus } from './events'
import type { SessionStore } from './session'
import type { Store } from './store'

export const CHECKOUT_CONTRACT = 1

/** Lo que la entrada necesita saber del checkout para dibujar el panel. */
export type CheckoutView = {
  /** Paso de la máquina del checkout (`cart`, `details`, `review`, `result-paid`…). Cambia cuando hay que devolver el foco al título. */
  step: string
  /** `true` mientras el paso es el Carrito, que dibuja la entrada. */
  cart: boolean
  /** Título del diálogo; `null` deja el del Carrito. */
  title: string | null
  /** Paso resaltado del indicador de pasos; `null` lo oculta. */
  progress: 'cart' | 'details' | 'review' | null
  /** Aviso para mostrar sobre el Carrito. */
  notice: string | null
}

export type CheckoutDeps = {
  /** Número de contrato de la entrada. */
  contract: number
  apiUrl: string
  publicKey: string
  store: Store
  session: SessionStore
  events: EventBus
  /** Dirección a la que la pasarela devuelve al comprador. */
  returnUrl(): string
  /** El checkout avisa cada vez que cambia lo que la entrada dibuja. */
  onChange(view: CheckoutView): void
}

export type CheckoutHandle = {
  /** Pasa del Carrito a Datos. */
  start(): void
  /** Muestra el Resultado del pedido con ese token. */
  loadResult(token: string): void
  /** Enfoca el título del paso actual. */
  focusTitle(): void
  /** Desmonta el árbol del checkout y detiene sus temporizadores. */
  unmount(): void
}

export type CheckoutModule = {
  contract: number
  mount(container: HTMLElement, deps: CheckoutDeps): CheckoutHandle
}

declare global {
  interface Window {
    /** Lo registra `opencarrito-checkout.js` al ejecutarse. No es parte de la API pública. */
    __opencarritoCheckout?: CheckoutModule
  }
}
