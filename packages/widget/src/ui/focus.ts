const FOCUSABLE = 'button, a[href], input, select, textarea, [tabindex]'

function focusable(dialog: HTMLElement): HTMLElement[] {
  return [...dialog.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((element) => {
    if (element.hasAttribute('disabled')) return false
    if (element.getAttribute('aria-hidden') === 'true') return false
    return element.tabIndex >= 0
  })
}

function activeElement(dialog: HTMLElement): HTMLElement | null {
  const root = dialog.getRootNode()
  const active = root instanceof ShadowRoot ? root.activeElement : document.activeElement
  return active instanceof HTMLElement ? active : null
}

/** Atrapa el foco en el diálogo, lo cierra con Escape y lo devuelve al cerrar. */
export function bindDialogFocus(
  dialog: HTMLElement,
  returnTo: Element | null,
  onEscape: () => void,
): () => void {
  const previousOverflow = document.documentElement.style.overflow
  document.documentElement.style.overflow = 'hidden'

  const closeButton = dialog.querySelector<HTMLElement>('[data-oc-close]')
  if (closeButton) closeButton.focus()
  else dialog.focus()

  const onKey = (event: Event) => {
    if (!(event instanceof KeyboardEvent)) return
    if (event.key === 'Escape') {
      event.preventDefault()
      onEscape()
      return
    }
    if (event.key !== 'Tab') return
    const items = focusable(dialog)
    if (items.length === 0) return
    const first = items[0]
    const last = items[items.length - 1]
    if (!first || !last) return
    const active = activeElement(dialog)
    const inside = active !== null && dialog.contains(active)
    if (!event.shiftKey && (active === last || !inside)) {
      event.preventDefault()
      first.focus()
      return
    }
    if (event.shiftKey && (active === first || !inside)) {
      event.preventDefault()
      last.focus()
    }
  }

  document.addEventListener('keydown', onKey, true)

  return () => {
    document.removeEventListener('keydown', onKey, true)
    document.documentElement.style.overflow = previousOverflow
    if (returnTo instanceof HTMLElement) returnTo.focus()
  }
}
