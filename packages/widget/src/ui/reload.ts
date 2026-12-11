/** Recarga la página. Está aparte para poder sustituirla en las pruebas (jsdom no implementa `reload`). */
export function reloadPage(): void {
  window.location.reload()
}
