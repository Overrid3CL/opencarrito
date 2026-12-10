import { mkdtempSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { checkTagMatchesPackage, versionFromTag } from './check-tag.mjs'

function writePkg(version: string): string {
  const dir = mkdtempSync(join(tmpdir(), 'check-tag-'))
  const path = join(dir, 'package.json')
  writeFileSync(path, JSON.stringify({ name: '@opencarrito/astro', version }), 'utf8')
  return path
}

describe('check-tag', () => {
  it('Etiqueta que no coincide', () => {
    const pkg = writePkg('0.1.0')
    const result = checkTagMatchesPackage('astro-v0.2.0', pkg)
    expect(result.ok).toBe(false)
    if (result.ok) throw new Error('esperado fallo')
    expect(result.tagVersion).toBe('0.2.0')
    expect(result.packageVersion).toBe('0.1.0')
    expect(result.reason).toMatch(/no coincide/)
  })

  it('Etiqueta que sí coincide', () => {
    const pkg = writePkg('0.1.0')
    const result = checkTagMatchesPackage('refs/tags/astro-v0.1.0', pkg)
    expect(result.ok).toBe(true)
    if (!result.ok) throw new Error('esperado ok')
    expect(result.version).toBe('0.1.0')
  })

  it('versionFromTag acepta ref completa y nombre corto', () => {
    expect(versionFromTag('astro-v1.2.3')).toBe('1.2.3')
    expect(versionFromTag('refs/tags/astro-v1.2.3')).toBe('1.2.3')
    expect(versionFromTag('v1.2.3')).toBeNull()
  })
})
