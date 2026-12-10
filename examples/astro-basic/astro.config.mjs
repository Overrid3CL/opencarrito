import { defineConfig } from 'astro/config'
import { loadEnv } from 'vite'
import opencarrito from '@opencarrito/astro'

const env = loadEnv(process.env.NODE_ENV ?? 'development', process.cwd(), '')

const publicKey = env.PUBLIC_OPENCARRITO_KEY || process.env.PUBLIC_OPENCARRITO_KEY || ''
const apiUrl = env.OPENCARRITO_API_URL || process.env.OPENCARRITO_API_URL || 'http://localhost:8080'

export default defineConfig({
  site: 'http://localhost:4321',
  integrations: [
    opencarrito({
      publicKey,
      apiUrl,
      sync: 'auto',
    }),
  ],
})
