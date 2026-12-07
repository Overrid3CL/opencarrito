/** Id del `<main>` al que apunta el salto. Lo comparten layout y enlace. */
export const MAIN_CONTENT_ID = 'main-content'

/**
 * Primer elemento enfocable de la página: deja saltarse el sidebar en vez de
 * tabularlo entero en cada pantalla (WCAG 2.4.1 «Bypass Blocks»).
 *
 * Invisible hasta que toma el foco: ahí aparece sobre el navbar. El destino
 * necesita `tabIndex={-1}` para poder recibir el foco al saltar.
 */
export function SkipToContent() {
  return (
    <a
      href={`#${MAIN_CONTENT_ID}`}
      className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:rounded-lg focus:bg-primary focus:px-4 focus:py-2 focus:text-sm focus:font-medium focus:text-primary-foreground focus:outline-none focus:ring-3 focus:ring-ring/50"
    >
      Saltar al contenido
    </a>
  )
}
