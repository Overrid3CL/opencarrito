/** Textos de la entrada (`opencarrito.js`): panel, Carrito y carga del checkout. Los del checkout están en `texts.ts`. */
export const es = {
  cartTitle: 'Carrito de compras',
  resultTitle: 'Resultado',
  close: 'Cerrar',
  empty: 'Tu carrito está vacío',
  subtotal: 'Subtotal',
  continue: 'Continuar',
  testMode: 'Modo de prueba',
  cartFull: 'No caben más productos en el carrito',
  maxUnits: (count: number) => `Máximo ${count} unidades`,
  increase: (name: string) => `Aumentar cantidad de ${name}`,
  decrease: (name: string) => `Disminuir cantidad de ${name}`,
  remove: (name: string) => `Quitar ${name}`,
  choose: (option: string) => `Elige ${option}`,
  chooseOptions: 'Elige las opciones de cada producto',

  stepsCart: 'Carrito',
  stepsDetails: 'Datos',
  stepsReview: 'Resumen',

  loading: 'Cargando…',
  checkoutFailed: 'No pudimos cargar el pago. Revisa tu conexión.',
  retry: 'Reintentar',
  versionChanged: 'Hay una versión nueva del carrito. Recarga la página para continuar.',
  reload: 'Recargar',
}
