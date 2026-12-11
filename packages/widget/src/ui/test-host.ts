import { CHECKOUT_CONTRACT } from '../checkout-contract'
import { mountCheckout } from '../checkout-mount'
import { createCheckoutHost, type CheckoutHost } from '../checkout-host'
import type { CheckoutRunner } from '../checkout-runner'
import type { EventBus } from '../events'
import type { SessionStore } from '../session'
import type { Store } from '../store'

/**
 * Solo para pruebas: un checkout «cargado» que monta el módulo directamente, con el runner
 * (y el cliente falso) que arma cada prueba, en lugar de descargar `opencarrito-checkout.js`.
 */
export function createTestHost(input: {
  store: Store
  session: SessionStore
  events: EventBus
  runner: CheckoutRunner
}): CheckoutHost {
  return createCheckoutHost({
    load: async () => ({
      contract: CHECKOUT_CONTRACT,
      mount: (container, deps) => mountCheckout(container, deps, input.runner),
    }),
    deps: {
      apiUrl: 'https://api.example.com',
      publicKey: 'pk_test_abcdefghijklmnopqrstuvwx',
      store: input.store,
      session: input.session,
      events: input.events,
      returnUrl: () => 'https://shop.example/',
    },
  })
}
