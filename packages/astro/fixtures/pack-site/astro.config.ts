import { defineConfig } from 'astro/config'
import opencarrito from '@opencarrito/astro'

export default defineConfig({
  site: 'https://pack-site.example',
  integrations: [
    opencarrito({
      publicKey: 'pk_test_abc',
      apiUrl: 'http://127.0.0.1:9',
      sync: 'off',
    }),
  ],
})
