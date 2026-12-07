import { defineConfig } from 'vite'
import preact from '@preact/preset-vite'

export default defineConfig({
  plugins: [preact()],
  build: {
    lib: {
      entry: 'src/main.ts',
      formats: ['iife'],
      name: 'OpencarritoWidget',
      fileName: () => 'opencarrito.js',
    },
    outDir: '../../static/widget',
    emptyOutDir: true,
    cssCodeSplit: false,
  },
})
