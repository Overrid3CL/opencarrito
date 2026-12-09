import { VERSION } from '@opencarrito/core'
import { createAPI } from './api'
import { activateDOM } from './dom'
import { createEventBus } from './events'
import { readSettings } from './settings'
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

function boot() {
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
  const store = createStore({ publicKey: settings.settings.publicKey, events })
  const api = createAPI({ version: VERSION, store, events })
  mountWidget(store, { testMode: settings.settings.testMode })
  const dom = activateDOM(store)
  window.Opencarrito = api
  document.dispatchEvent(new CustomEvent('opencarrito:ready'))
  setHandle({
    destroy() {
      dom.destroy()
      store.destroy()
      document.getElementById('opencarrito-root')?.remove()
    },
  })
}

boot()
