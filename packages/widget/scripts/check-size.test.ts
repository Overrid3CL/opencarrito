import { describe, it, expect } from 'vitest'
import { execSync } from 'node:child_process'
import { mkdtempSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { randomBytes } from 'node:crypto'
import { gzipSync } from 'node:zlib'

describe('check-size.mjs', () => {
  it('Dentro del presupuesto', () => {
    const tmpDir = mkdtempSync(join(tmpdir(), 'opencarrito-'))
    const testFile = join(tmpDir, 'test.js')
    
    const content = Buffer.alloc(10000, 'x')
    writeFileSync(testFile, content)
    
    const compressed = gzipSync(content)
    expect(compressed.length).toBeLessThan(25000)

    expect(() => {
      execSync(`node scripts/check-size.mjs ${testFile} 25000`, {
        cwd: join(import.meta.dirname, '..'),
        encoding: 'utf-8',
      })
    }).not.toThrow()
  })

  it('Fuera del presupuesto', () => {
    const tmpDir = mkdtempSync(join(tmpdir(), 'opencarrito-'))
    const testFile = join(tmpDir, 'test.js')
    
    const randomContent = Buffer.from(
      Array.from({ length: 50000 }, () => 
        String.fromCharCode(Math.floor(Math.random() * 26) + 97)
      ).join('')
    )
    writeFileSync(testFile, randomContent)
    
    const compressed = gzipSync(randomContent)
    expect(compressed.length).toBeGreaterThan(25000)

    try {
      execSync(`node scripts/check-size.mjs ${testFile} 25000`, {
        cwd: join(import.meta.dirname, '..'),
        encoding: 'utf-8',
      })
      expect.fail('Debió salir con código distinto de 0')
    } catch (error: any) {
      expect(error.status).not.toBe(0)
      expect(error.stdout).toContain('bytes gzip')
      expect(error.stdout).toContain('límite')
    }
  })

  describe('sin argumentos', () => {
    const cwd = join(import.meta.dirname, '..')

    function widgetDir(entryBytes: number, checkoutBytes: number): string {
      const dir = mkdtempSync(join(tmpdir(), 'opencarrito-widget-'))
      // Bytes aleatorios casi no se comprimen: el tamaño gzip queda cerca del original.
      writeFileSync(join(dir, 'opencarrito.js'), randomBytes(entryBytes))
      writeFileSync(join(dir, 'opencarrito-checkout.js'), randomBytes(checkoutBytes))
      return dir
    }

    function run(dir: string) {
      try {
        const stdout = execSync('node scripts/check-size.mjs', {
          cwd,
          encoding: 'utf-8',
          env: { ...process.env, OPENCARRITO_WIDGET_DIR: dir },
        })
        return { status: 0, stdout }
      } catch (error: any) {
        return { status: error.status as number, stdout: error.stdout as string }
      }
    }

    it('Los dos archivos dentro de su límite', () => {
      const result = run(widgetDir(17000, 24000))
      expect(result.status).toBe(0)
      expect(result.stdout).toContain('opencarrito.js:')
      expect(result.stdout).toContain('límite 18000')
      expect(result.stdout).toContain('opencarrito-checkout.js:')
      expect(result.stdout).toContain('límite 25000')
    })

    it('La entrada tiene su propio límite', () => {
      // 19 000 bytes de entrada pasarían el límite de 25 000 del checkout, pero no el de 18 000.
      const result = run(widgetDir(19000, 5000))
      expect(result.status).not.toBe(0)
      expect(result.stdout).toContain('límite 18000')
    })

    it('El checkout tiene su propio límite', () => {
      const result = run(widgetDir(5000, 26000))
      expect(result.status).not.toBe(0)
      expect(result.stdout).toContain('límite 25000')
    })

    it('Falta un archivo', () => {
      const dir = mkdtempSync(join(tmpdir(), 'opencarrito-widget-'))
      writeFileSync(join(dir, 'opencarrito.js'), 'x')
      expect(run(dir).status).not.toBe(0)
    })
  })
})
