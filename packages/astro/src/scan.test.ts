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

  const declared = JSON.stringify([{ name: 'Talla', values: ['S', { name: 'XL', price_delta: 2000 }] }])

  function button(attrs: Record<string, string>): string {
    const all = {
      'data-item-id': 'poleron-gris',
      'data-item-name': 'Polerón gris',
      'data-item-price': '24990',
      ...attrs,
    }
    const text = Object.entries(all)
      .map(([name, value]) => `${name}='${value.replace(/'/g, '&#39;')}'`)
      .join(' ')
    return `<button class="opencarrito-add-item" ${text}>Agregar</button>`
  }

  it('Opciones: se leen y se normalizan', () => {
    const { found, problems } = scanHtml(button({ 'data-item-options': declared }), 'index.html', undefined)
    expect(problems).toEqual([])
    expect(found[0]?.item.options).toEqual([
      {
        name: 'Talla',
        values: [
          { name: 'S', price_delta: 0 },
          { name: 'XL', price_delta: 2000 },
        ],
      },
    ])
  })

  it('Opciones: JSON ilegible nombra archivo, producto y atributo', () => {
    const { found, problems } = scanHtml(
      button({ 'data-item-options': 'Talla: S, M' }),
      'productos/poleron-gris/index.html',
      undefined,
    )
    expect(found).toEqual([])
    expect(problems).toHaveLength(1)
    expect(problems[0]?.file).toBe('productos/poleron-gris/index.html')
    expect(problems[0]?.id).toBe('poleron-gris')
    expect(problems[0]?.problems[0]?.attribute).toBe('data-item-options')
  })

  it('Opciones: valor repetido es un botón inválido', () => {
    const { problems } = scanHtml(
      button({ 'data-item-options': '[{"name":"Talla","values":["S","S"]}]' }),
      'index.html',
      undefined,
    )
    expect(problems[0]?.problems[0]?.attribute).toBe('data-item-options')
  })

  it('Opciones: selección inexistente nombra data-item-selected', () => {
    const { problems } = scanHtml(
      button({ 'data-item-options': declared, 'data-item-selected': '{"Talla":"XXL"}' }),
      'index.html',
      undefined,
    )
    expect(problems[0]?.problems[0]?.attribute).toBe('data-item-selected')
  })

  it('Peso: lee data-item-weight', () => {
    const html =
      '<button class="opencarrito-add-item" data-item-id="polera-negra" data-item-name="Polera negra" data-item-price="12990" data-item-weight="250">x</button>'
    const { found, problems } = scanHtml(html, 'index.html', undefined)
    expect(problems).toEqual([])
    expect(found[0]?.item.weight).toBe(250)
  })

  it('Peso mal escrito: reporta data-item-weight', () => {
    const html =
      '<button class="opencarrito-add-item" data-item-id="a" data-item-name="A" data-item-price="1000" data-item-weight="2,5 kg">x</button>'
    const { found, problems } = scanHtml(html, 'index.html', undefined)
    expect(found).toEqual([])
    expect(problems[0]?.problems[0]?.attribute).toBe('data-item-weight')
  })
})
