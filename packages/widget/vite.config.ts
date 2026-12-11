import { defineConfig } from 'vite'
import preact from '@preact/preset-vite'

// Dos compilaciones independientes, cada una autocontenida (ADR-0014):
//   vite build                  -> opencarrito.js          (la entrada)
//   vite build --mode checkout  -> opencarrito-checkout.js (el checkout)
// La primera vacía `static/widget/`; la segunda solo agrega su archivo.
const buildId = Date.now().toString(36)

export default defineConfig(({ mode }) => {
  const checkout = mode === 'checkout'
  return {
    plugins: [preact()],
    define: { __BUILD_ID__: JSON.stringify(buildId) },
    build: {
      lib: {
        entry: checkout ? 'src/checkout-entry.ts' : 'src/main.ts',
        formats: ['iife'],
        name: checkout ? 'OpencarritoCheckout' : 'OpencarritoWidget',
        fileName: () => (checkout ? 'opencarrito-checkout.js' : 'opencarrito.js'),
      },
      outDir: '../../static/widget',
      emptyOutDir: !checkout,
      cssCodeSplit: false,
    },
  }
})
