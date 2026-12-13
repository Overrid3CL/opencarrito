/** Arma el fragmento HTML que el comercio pega en su sitio. */
export function installSnippet(publicKey: string, apiUrl: string): string {
  const widgetUrl = `${apiUrl.replace(/\/$/, '')}/static/widget/opencarrito.js`
  return `<script>
  window.OpencarritoSettings = { publicKey: ${JSON.stringify(publicKey)}, apiUrl: ${JSON.stringify(apiUrl)} };
</script>
<script async src=${JSON.stringify(widgetUrl)}></script>`
}

export const INVOICE_OPTION_LABEL = 'Ofrecer factura en el checkout'
export const INVOICE_OPTION_NOTE =
  'Opencarrito no emite documentos tributarios. Guarda los datos para que emitas la factura en tu sistema.'
