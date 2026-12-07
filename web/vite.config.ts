import fs from 'node:fs'
import path from 'node:path'
import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { sentryVitePlugin } from '@sentry/vite-plugin'
import compression from 'vite-plugin-compression2'

/** Signals Go/gonertia to load assets from the Vite dev server instead of static/build. */
function opencarritoHotFile(): Plugin {
  const hotDir = path.resolve(__dirname, 'public')
  const hotPath = path.join(hotDir, 'hot')
  return {
    name: 'opencarrito-hot-file',
    apply: 'serve',
    configureServer(server) {
      fs.mkdirSync(hotDir, { recursive: true })
      const url =
        process.env.VITE_DEV_ORIGIN?.replace(/\/$/, '') ??
        server.resolvedUrls?.local?.[0] ??
        'http://localhost:5173'
      fs.writeFileSync(hotPath, url)
      // Solo borra el archivo si sigue apuntando a esta instancia: con dos Vite
      // corriendo, el que se apaga borraba el hot del que quedaba vivo y Go
      // caía al bundle compilado sin avisar.
      const removeHot = () => {
        try {
          if (fs.readFileSync(hotPath, 'utf8') === url) fs.unlinkSync(hotPath)
        } catch {
          /* already gone */
        }
      }
      // No colgar esto de httpServer 'close': también dispara cuando Vite se
      // reinicia solo al cambiar vite.config.ts y borraría el hot que la
      // instancia nueva acaba de escribir. Solo se limpia al terminar el proceso.
      process.on('exit', removeHot)
      process.on('SIGINT', () => {
        removeHot()
        process.exit(0)
      })
    },
  }
}

export default defineConfig(({ command }) => ({
  base: command === 'build' ? '/static/build/' : '/',
  plugins: [
    react(),
    tailwindcss(),
    opencarritoHotFile(),
    process.env.SENTRY_AUTH_TOKEN
      ? sentryVitePlugin({
          org: process.env.SENTRY_ORG,
          project: process.env.SENTRY_PROJECT,
          authToken: process.env.SENTRY_AUTH_TOKEN,
          // Borra los .map del bundle tras subirlos a Sentry para que no queden
          // servibles públicamente desde /static/build (SEC-01 / PERF-01).
          sourcemaps: {
            filesToDeleteAfterUpload: ['../static/build/**/*.map'],
          },
        })
      : null,
    compression({ algorithms: ['brotliCompress'], exclude: [/\.(br|gz)$/] }),
    compression({ algorithms: ['gzip'], exclude: [/\.(br|gz)$/] }),
  ].filter(Boolean),
  resolve: {
    alias: {
      '@': path.resolve(__dirname, '.'),
    },
  },
  build: {
    outDir: '../static/build',
    emptyOutDir: true,
    manifest: true,
    sourcemap: !!process.env.SENTRY_AUTH_TOKEN,
    rollupOptions: {
      input: {
        'web/app.tsx': path.resolve(__dirname, 'app.tsx'),
      },
      output: {
        manualChunks: {
          'vendor-react':    ['react', 'react-dom', '@inertiajs/react'],
          'vendor-calendar': [
            '@fullcalendar/core',
            '@fullcalendar/react',
            '@fullcalendar/daygrid',
            '@fullcalendar/timegrid',
            '@fullcalendar/interaction',
          ],
          'vendor-ui': [
            '@radix-ui/react-dialog',
            '@radix-ui/react-select',
            '@radix-ui/react-dropdown-menu',
            'cmdk',
            'vaul',
          ],
        },
      },
    },
  },
  server: {
    host: true,
    port: 5173,
    strictPort: true,
    cors: true,
    // Asset URLs in dev CSS (@font-face, etc.) must target Vite (:5173). Go (:8080) only serves HTML.
    origin: process.env.VITE_DEV_ORIGIN ?? 'http://localhost:5173',
    hmr: {
      host: 'localhost',
      protocol: 'ws',
      // Sin `port`: HMR sigue al puerto real del servidor. Fijarlo en 5173
      // haría que un `vite --port X` levante un WebSocket suelto en 5173 que
      // responde 426 a todo HTTP y rompe la carga desde Go.
    },
  },
}))
