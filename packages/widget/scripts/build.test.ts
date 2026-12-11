// @vitest-environment node
import { beforeAll, describe, expect, it } from 'vitest'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readdirSync, readFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { gzipSync } from 'node:zlib'
import { build } from 'vite'

const root = resolve(import.meta.dirname, '..')

async function compile(out: string) {
  const common = { root, configFile: resolve(root, 'vite.config.ts'), logLevel: 'silent' as const }
  await build({ ...common, build: { outDir: out, emptyOutDir: true } })
  await build({ ...common, mode: 'checkout', build: { outDir: out, emptyOutDir: false } })
}

describe('compilación del widget', () => {
  const out = mkdtempSync(join(tmpdir(), 'opencarrito-build-'))

  beforeAll(async () => {
    await compile(out)
  }, 60_000)

  it('Dos archivos', () => {
    expect(readdirSync(out).sort()).toEqual(['opencarrito-checkout.js', 'opencarrito.js'])
  })

  it('La entrada no lleva el checkout', () => {
    const entry = readFileSync(join(out, 'opencarrito.js'), 'utf-8')
    const checkout = readFileSync(join(out, 'opencarrito-checkout.js'), 'utf-8')
    for (const text of ['Calculando el total…', 'No pudimos calcular el total']) {
      expect(entry).not.toContain(text)
      expect(checkout).toContain(text)
    }
    // El aviso de versión y la carga bajo demanda sí están en la entrada.
    expect(entry).toContain('Hay una versión nueva del carrito')
    expect(entry).toContain('opencarrito-checkout.js')
  })

  it('Cada archivo es autocontenido', () => {
    for (const file of ['opencarrito.js', 'opencarrito-checkout.js']) {
      const code = readFileSync(join(out, file), 'utf-8')
      // Un IIFE sin importaciones: ni `import` estáticos ni dinámicos, ni `require`.
      expect(code).not.toMatch(/^\s*import\s/m)
      expect(code).not.toMatch(/\bimport\(/)
      expect(code).not.toMatch(/\brequire\(/)
      // Cada uno lleva su propio Preact.
      expect(code).toContain('__k')
    }
  })

  it('Cada archivo cumple su límite', () => {
    const size = (file: string) => gzipSync(readFileSync(join(out, file))).length
    expect(size('opencarrito.js')).toBeLessThanOrEqual(18000)
    expect(size('opencarrito-checkout.js')).toBeLessThanOrEqual(25000)
    const stdout = execFileSync('node', ['scripts/check-size.mjs'], {
      cwd: root,
      encoding: 'utf-8',
      env: { ...process.env, OPENCARRITO_WIDGET_DIR: out },
    })
    expect(stdout).toContain('opencarrito.js:')
    expect(stdout).toContain('opencarrito-checkout.js:')
  })
})
