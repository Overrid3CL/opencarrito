import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { scanHtml } from './scan'

const fixtures = join(dirname(fileURLToPath(import.meta.url)), '../fixtures')

function load(name: string): string {
  return readFileSync(join(fixtures, name), 'utf8')
}

describe('scanHtml', () => {
  it('URL relativas: resuelve con site', () => {
    const { found, problems } = scanHtml(
      load('url-relativa.html'),
      'productos/polera-negra/index.html',
      'https://polerasnunoa.cl',
    )
    expect(problems).toEqual([])
    expect(found).toHaveLength(1)
    expect(found[0]?.item.url).toBe('https://polerasnunoa.cl/productos/polera-negra')
  })

  it('URL relativa sin site: falla pidiendo configurar site', () => {
    const { found, problems } = scanHtml(
      load('url-relativa.html'),
      'productos/polera-negra/index.html',
      undefined,
    )
    expect(found).toEqual([])
    expect(problems).toHaveLength(1)
    expect(problems[0]?.problems[0]?.message).toMatch(/site/)
    expect(problems[0]?.problems[0]?.attribute).toBe('data-item-url')
  })

  it('Precio mal escrito: reporta archivo, id y data-item-price', () => {
    const file = 'index.html'
    const { found, problems } = scanHtml(load('precio-malo.html'), file, 'https://ejemplo.cl')
    expect(found).toEqual([])
    expect(problems).toHaveLength(1)
    expect(problems[0]?.file).toBe(file)
    expect(problems[0]?.id).toBe('polera-negra')
    expect(problems[0]?.problems.some((p) => p.attribute === 'data-item-price')).toBe(true)
  })
})
