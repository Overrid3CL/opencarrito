import { describe, it, expect } from 'vitest'
import { execSync } from 'node:child_process'
import { mkdtempSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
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
})
