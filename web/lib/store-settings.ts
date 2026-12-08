/** Arma el fragmento HTML que el comercio pega en su sitio. */
export function installSnippet(publicKey: string, apiUrl: string): string {
  const widgetUrl = `${apiUrl.replace(/\/$/, '')}/static/widget/opencarrito.js`
  return `<script>
  window.OpencarritoSettings = { publicKey: ${JSON.stringify(publicKey)}, apiUrl: ${JSON.stringify(apiUrl)} };
</script>
<script async src=${JSON.stringify(widgetUrl)}></script>`
}
