import type { Comunas } from '@opencarrito/core'
import { fireEvent, screen, waitFor } from '@testing-library/preact'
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

/** Lista de comunas de prueba: lo justo para elegir región y comuna. */
export const COMUNAS_FIXTURE: Comunas = {
  regions: [
    { code: 'AP', comunas: [{ code: '15101', name: 'Arica' }] },
    {
      code: 'VS',
      comunas: [
        { code: '05101', name: 'Valparaíso' },
        { code: '05109', name: 'Viña del Mar' },
      ],
    },
    {
      code: 'RM',
      comunas: [
        { code: '13120', name: 'Ñuñoa' },
        { code: '13123', name: 'Providencia' },
        { code: '13101', name: 'Santiago' },
      ],
    },
  ],
}

/**
 * Envuelve un `fetch` falso: responde `GET /comunas` con la lista de prueba y deja pasar
 * todo lo demás. `calls` cuenta cuántas veces se pidió la lista.
 */
export function withComunas(
  inner: typeof fetch,
  options: { fail?: () => boolean } = {},
): { fetch: typeof fetch; calls: () => number } {
  let calls = 0
  const wrapped = (async (input: RequestInfo | URL, init?: RequestInit) => {
    if (String(input).endsWith('/api/public/v1/comunas')) {
      calls += 1
      if (options.fail?.()) throw new TypeError('Failed to fetch')
      const text = JSON.stringify(COMUNAS_FIXTURE)
      return { ok: true, status: 200, text: async () => text }
    }
    return inner(input, init)
  }) as unknown as typeof fetch
  return { fetch: wrapped, calls: () => calls }
}

/** Elige la región y, cuando la lista de comunas ya cargó, la comuna. */
export async function chooseAddress(region: string, comuna: string): Promise<void> {
  fireEvent.change(screen.getByLabelText('Región'), { target: { value: region } })
  await waitFor(() => {
    const select = screen.getByLabelText('Comuna') as HTMLSelectElement
    if (select.disabled || ![...select.options].some((option) => option.value === comuna)) {
      throw new Error(`la comuna ${comuna} aún no se ofrece`)
    }
  })
  fireEvent.change(screen.getByLabelText('Comuna'), { target: { value: comuna } })
}
