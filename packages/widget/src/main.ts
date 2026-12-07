import { VERSION } from '@opencarrito/core'

declare global {
  interface Window {
    Opencarrito?: { version: string }
  }
}

if (!window.Opencarrito) {
  window.Opencarrito = { version: VERSION }
  document.dispatchEvent(new CustomEvent('opencarrito:ready'))
}
