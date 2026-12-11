import { h, render } from 'preact'
import { CHECKOUT_CONTRACT, type CheckoutDeps, type CheckoutHandle } from './checkout-contract'
import { createCheckoutRunner, type CheckoutRunner } from './checkout-runner'
import { createClient } from './http'
import { es } from './texts'
import { CheckoutApp } from './ui/CheckoutApp'
import { VersionNotice } from './ui/VersionNotice'

/**
 * Monta el checkout en `container`. Si el contrato de la entrada no es el que este archivo
 * implementa, dibuja solo el aviso de recarga y no toca nada más.
 * `runner` existe para las pruebas, que arman el suyo con un cliente falso.
 */
export function mountCheckout(
  container: HTMLElement,
  deps: CheckoutDeps,
  runner?: CheckoutRunner,
): CheckoutHandle {
  if (deps.contract !== CHECKOUT_CONTRACT) {
    render(h(VersionNotice, { message: es.versionChanged, reload: es.reload }), container)
    return {
      start() {},
      loadResult() {},
      focusTitle() {},
      unmount() {
        render(null, container)
      },
    }
  }

  const active =
    runner ??
    createCheckoutRunner({
      store: deps.store,
      session: deps.session,
      client: createClient(deps.apiUrl, deps.publicKey),
      events: deps.events,
      returnUrl: deps.returnUrl,
    })
  render(h(CheckoutApp, { runner: active, onChange: deps.onChange }), container)
  return {
    start() {
      active.dispatch({ type: 'START_CHECKOUT' })
    },
    loadResult(token) {
      active.dispatch({ type: 'LOAD_RESULT', token })
    },
    focusTitle() {
      container.querySelector<HTMLElement>('.oc-step-title')?.focus()
    },
    unmount() {
      render(null, container)
      active.destroy()
    },
  }
}
