import { VERSION } from '@opencarrito/core'
import { createAPI } from './api'
import { createCheckoutRunner } from './checkout-runner'
import { activateDOM } from './dom'
import { createEventBus } from './events'
import { createClient } from './http'
import { buildReturnUrl, resolveResultToken, takeOrderTokenFromUrl } from './return-url'
import { readSettings } from './settings'
import { createSessionStore } from './session'
import { createStore } from './store'
import { mountWidget } from './ui/mount'

const scriptSource = document.currentScript instanceof HTMLScriptElement ? document.currentScript.src : null

const HANDLE = Symbol.for('opencarrito.handle')

type Handle = { destroy(): void }

type MarkedDocument = Document & { [HANDLE]?: Handle }

function currentHandle(): Handle | undefined {
  return (document as MarkedDocument)[HANDLE]
}

function setHandle(handle: Handle | undefined) {
  const marked = document as MarkedDocument
  if (handle) marked[HANDLE] = handle
  else delete marked[HANDLE]
}

function boot(rawOrderToken: string | null) {
  // La guarda se evalúa otra vez al arrancar de verdad (puede haber cargado otro script mientras).
  const current = window.Opencarrito
  if (current && ('cart' in current || current.ready === false)) return

  currentHandle()?.destroy()
  setHandle(undefined)

  const settings = readSettings({
    configured: window.OpencarritoSettings,
    scriptSrc: scriptSource || null,
    pageOrigin: window.location.origin,
  })

  if (!settings.ok) {
    console.error(settings.error)
    window.Opencarrito = { version: VERSION, ready: false }
    document.dispatchEvent(new CustomEvent('opencarrito:ready'))
    return
  }

  const events = createEventBus()
  const session = createSessionStore({ publicKey: settings.settings.publicKey })
  const client = createClient(settings.settings.apiUrl, settings.settings.publicKey)

  let runner: ReturnType<typeof createCheckoutRunner> | null = null

  const store = createStore({
    publicKey: settings.settings.publicKey,
    events,
    onStartCheckout() {
      runner?.dispatch({ type: 'START_CHECKOUT' })
    },
  })

  runner = createCheckoutRunner({
    store,
    session,
    client,
    events,
    returnUrl: () => buildReturnUrl(),
  })

  const resultToken = resolveResultToken(rawOrderToken)
  if (resultToken) runner.dispatch({ type: 'LOAD_RESULT', token: resultToken })

  const api = createAPI({ version: VERSION, store, events })
  const unmount = mountWidget(store, { testMode: settings.settings.testMode, runner })
  const dom = activateDOM(store)
  window.Opencarrito = api
  document.dispatchEvent(new CustomEvent('opencarrito:ready'))
  setHandle({
    destroy() {
      dom.destroy()
      runner?.destroy()
      unmount()
      store.destroy()
      document.getElementById('opencarrito-root')?.remove()
    },
  })
}

function start() {
  // Quitar el token de la URL antes de cualquier otra cosa.
  const rawOrderToken = takeOrderTokenFromUrl()

  if (document.body) {
    boot(rawOrderToken)
    return
  }

  const onReady = () => {
    document.removeEventListener('DOMContentLoaded', onReady)
    boot(rawOrderToken)
  }
  document.addEventListener('DOMContentLoaded', onReady)
}

start()
