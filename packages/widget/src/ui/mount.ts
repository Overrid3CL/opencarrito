import { h, render } from 'preact'
import type { CheckoutRunner } from '../checkout-runner'
import type { Store } from '../store'
import { App } from './App'
import styles from './styles.css?inline'

/** Monta el panel en `#opencarrito-root`. Devuelve cómo desmontar el árbol de Preact. */
export function mountWidget(
  store: Store,
  options: { testMode: boolean; runner?: CheckoutRunner },
): () => void {
  let host = document.getElementById('opencarrito-root')
  if (!host) {
    host = document.createElement('div')
    host.id = 'opencarrito-root'
    document.body.appendChild(host)
  }
  host.style.setProperty('all', 'initial', 'important')
  if (host.shadowRoot) return () => {}

  const shadow = host.attachShadow({ mode: 'open' })
  const style = document.createElement('style')
  style.textContent = styles
  shadow.appendChild(style)
  const container = document.createElement('div')
  container.className = 'oc-root'
  shadow.appendChild(container)
  render(h(App, { store, testMode: options.testMode, runner: options.runner }), container)
  return () => {
    render(null, container)
  }
}
