/** Devuelve el JavaScript que se inserta en el <head> de cada página. */
export function buildSnippet(publicKey: string, apiUrl: string): string {
  const settings = JSON.stringify({ publicKey, apiUrl })
  const src = JSON.stringify(`${apiUrl}/static/widget/opencarrito.js`)
  return [
    `window.OpencarritoSettings = ${settings};`,
    '(function () {',
    '  var s = document.createElement("script");',
    '  s.async = true;',
    `  s.src = ${src};`,
    '  document.head.appendChild(s);',
    '})();',
  ].join('\n')
}
