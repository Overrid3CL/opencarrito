#!/usr/bin/env bun
/**
 * Arranca la tienda de ejemplo para Playwright.
 *
 * Playwright levanta webServer antes de globalSetup, así que seed y build
 * no pueden vivir solo ahí: sin .env, `astro preview` falla al validar
 * publicKey. Este script espera la API, prepara la demo, compila y sirve.
 */
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import path from 'node:path'

const exampleDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const rootDir = path.resolve(exampleDir, '../..')
const API_URL = process.env.E2E_API_URL || 'http://127.0.0.1:8080'

function run(command, args, cwd = rootDir) {
  const result = spawnSync(command, args, {
    cwd,
    env: process.env,
    encoding: 'utf8',
    stdio: 'inherit',
  })
  if (result.status !== 0) {
    process.exit(result.status ?? 1)
  }
}

async function waitForApi(url, attempts = 90) {
  for (let i = 0; i < attempts; i++) {
    try {
      const res = await fetch(url)
      if (res.ok || res.status === 302 || res.status === 200) return
    } catch {
      // API aún no lista
    }
    await new Promise((r) => setTimeout(r, 1000))
  }
  console.error(`[e2e-shop] la API no respondió en ${url}`)
  process.exit(1)
}

await waitForApi(`${API_URL}/login`)
run('go', ['run', './cmd/migrate'])
run('go', [
  'run',
  './cmd/seed-shop-demo',
  `--env-file=${path.join(exampleDir, '.env')}`,
  `--api-url=${API_URL}`,
])
// Bun carga el .env al arrancar este script; si reutilizamos una clave ya
// revocada por el seed, el sync del catálogo responde 401. Forzamos la nueva.
delete process.env.OPENCARRITO_SECRET_KEY
delete process.env.PUBLIC_OPENCARRITO_KEY
run('bun', ['run', 'build'], exampleDir)
run('bun', ['run', 'preview'], exampleDir)
