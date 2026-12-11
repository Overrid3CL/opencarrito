import { mkdtemp, mkdir, readFile, readdir, rm, writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { afterEach, describe, expect, it } from 'vitest'
import { build } from 'astro'

const secret = 'sk_test_integration_secret_value'
const packageRoot = join(fileURLToPath(new URL('.', import.meta.url)), '..')
const tmpRoot = join(packageRoot, '.tmp-sites')

let tempDirs: string[] = []

afterEach(async () => {
  await Promise.all(tempDirs.map((dir) => rm(dir, { recursive: true, force: true })))
  tempDirs = []
})

async function makeSite(opts: {
  publicKey?: string
  apiUrl: string
  sync?: 'auto' | 'required' | 'off'
  site?: string
  pages: Record<string, string>
}): Promise<string> {
  await mkdir(tmpRoot, { recursive: true })
  const root = await mkdtemp(join(tmpRoot, 'site-'))
  tempDirs.push(root)
  await mkdir(join(root, 'src', 'pages'), { recursive: true })

  for (const [rel, body] of Object.entries(opts.pages)) {
    const full = join(root, 'src', 'pages', rel)
    await mkdir(join(full, '..'), { recursive: true })
    await writeFile(full, body, 'utf8')
  }

  const siteLine = opts.site ? `site: ${JSON.stringify(opts.site)},` : ''
  const syncLine = opts.sync ? `sync: ${JSON.stringify(opts.sync)},` : ''
  const config = `
import { defineConfig } from 'astro/config';
import opencarrito from ${JSON.stringify(join(packageRoot, 'src/index.ts'))};

export default defineConfig({
  ${siteLine}
  integrations: [
    opencarrito({
      publicKey: ${JSON.stringify(opts.publicKey ?? 'pk_test_demo123')},
      apiUrl: ${JSON.stringify(opts.apiUrl)},
      ${syncLine}
    }),
  ],
});
`
  await writeFile(join(root, 'astro.config.mjs'), config, 'utf8')
  await writeFile(
    join(root, 'package.json'),
    JSON.stringify({ name: 'tmp-astro-site', private: true, type: 'module' }),
    'utf8',
  )
  return root
}

async function collectHtml(dir: string): Promise<string[]> {
  const out: string[] = []
  const entries = await readdir(dir, { withFileTypes: true })
  for (const entry of entries) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) out.push(...(await collectHtml(full)))
    else if (entry.name.endsWith('.html')) out.push(full)
  }
  return out
}

describe('integración Astro', () => {
  it('Sitio compilado: OpencarritoSettings y carga del widget en cada página', async () => {
    let hits = 0
    const server = createServer((_req, res) => {
      hits += 1
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(
        JSON.stringify({
          data: { created: 1, updated: 0, unchanged: 0, archived: 0, total: 1 },
        }),
      )
    })
    await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
    const addr = server.address()
    if (!addr || typeof addr === 'string') throw new Error('sin puerto')
    const apiUrl = `http://127.0.0.1:${addr.port}`

    const root = await makeSite({
      apiUrl,
      site: 'https://ejemplo.cl',
      sync: 'auto',
      pages: {
        'index.astro': `---
---
<html><body>
  <button class="opencarrito-add-item" data-item-id="polera-negra" data-item-name="Polera negra" data-item-price="12990" data-item-url="/productos/polera-negra">Agregar</button>
</body></html>`,
        'otra.astro': `---
---
<html><body><p>sin botones</p></body></html>`,
      },
    })

    const prev = process.env.OPENCARRITO_SECRET_KEY
    process.env.OPENCARRITO_SECRET_KEY = secret
    const cwd = process.cwd()
    try {
      process.chdir(root)
      await build({ root, logLevel: 'error' })
    } finally {
      process.chdir(cwd)
      if (prev === undefined) delete process.env.OPENCARRITO_SECRET_KEY
      else process.env.OPENCARRITO_SECRET_KEY = prev
      await new Promise<void>((resolve, reject) =>
        server.close((err) => (err ? reject(err) : resolve())),
      )
    }

    expect(hits).toBe(1)

    const htmlFiles = await collectHtml(join(root, 'dist'))
    expect(htmlFiles.length).toBeGreaterThanOrEqual(2)
    for (const file of htmlFiles) {
      const html = await readFile(file, 'utf8')
      expect(html).toContain('window.OpencarritoSettings')
      expect(html).toContain('"publicKey":"pk_test_demo123"')
      expect(html).toContain(`"apiUrl":"${apiUrl}"`)
      expect(html).toContain(`${apiUrl}/static/widget/opencarrito.js`)
    }

    // Formato del catálogo
    const catalogRaw = await readFile(join(root, '.opencarrito/catalog.json'), 'utf8')
    const catalog = JSON.parse(catalogRaw) as {
      products: { id: string; name: string; price: number; url?: string }[]
    }
    expect(catalog.products).toEqual([
      {
        id: 'polera-negra',
        name: 'Polera negra',
        price: 12990,
        url: 'https://ejemplo.cl/productos/polera-negra',
      },
    ])

    // Búsqueda en el resultado: la clave secreta no aparece
    expect(catalogRaw).not.toContain(secret)
    for (const file of htmlFiles) {
      const html = await readFile(file, 'utf8')
      expect(html).not.toContain(secret)
    }
  }, 120_000)

  it('catálogo en la raíz del sitio aunque el cwd sea otro', async () => {
    const server = createServer((_req, res) => {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(
        JSON.stringify({
          data: { created: 1, updated: 0, unchanged: 0, archived: 0, total: 1 },
        }),
      )
    })
    await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
    const addr = server.address()
    if (!addr || typeof addr === 'string') throw new Error('sin puerto')
    const apiUrl = `http://127.0.0.1:${addr.port}`

    const root = await makeSite({
      apiUrl,
      sync: 'off',
      pages: {
        'index.astro': `---
---
<html><body>
  <button class="opencarrito-add-item" data-item-id="taza" data-item-name="Taza" data-item-price="4990">Agregar</button>
</body></html>`,
      },
    })

    const otherCwd = await mkdtemp(join(tmpRoot, 'cwd-'))
    tempDirs.push(otherCwd)
    const cwd = process.cwd()
    try {
      process.chdir(otherCwd)
      await build({ root, logLevel: 'error' })
    } finally {
      process.chdir(cwd)
      await new Promise<void>((resolve, reject) =>
        server.close((err) => (err ? reject(err) : resolve())),
      )
    }

    const catalogPath = join(root, '.opencarrito/catalog.json')
    const catalogRaw = await readFile(catalogPath, 'utf8')
    const catalog = JSON.parse(catalogRaw) as { products: { id: string }[] }
    expect(catalog.products).toEqual([{ id: 'taza', name: 'Taza', price: 4990 }])

    await expect(readFile(join(otherCwd, '.opencarrito/catalog.json'), 'utf8')).rejects.toThrow()
  }, 120_000)

  const poleron = (attrs: string) =>
    `<button class="opencarrito-add-item" data-item-id="poleron-gris" data-item-name="Polerón gris" data-item-price="24990" ${attrs}>Agregar</button>`
  const declared = JSON.stringify([{ name: 'Talla', values: ['S', { name: 'XL', price_delta: 2000 }] }])
  const page = (body: string) => `---
---
<html><body>${body}</body></html>`

  async function buildSite(
    pages: Record<string, string>,
    onBody?: (body: string) => void,
  ): Promise<{ root: string; logs: string }> {
    const server = createServer((req, res) => {
      const chunks: Buffer[] = []
      req.on('data', (chunk: Buffer) => chunks.push(chunk))
      req.on('end', () => {
        onBody?.(Buffer.concat(chunks).toString('utf8'))
        res.writeHead(200, { 'Content-Type': 'application/json' })
        res.end(JSON.stringify({ data: { created: 1, updated: 0, unchanged: 0, archived: 0, total: 1 } }))
      })
    })
    await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
    const addr = server.address()
    if (!addr || typeof addr === 'string') throw new Error('sin puerto')
    const root = await makeSite({ apiUrl: `http://127.0.0.1:${addr.port}`, sync: 'auto', pages })
    const prev = process.env.OPENCARRITO_SECRET_KEY
    process.env.OPENCARRITO_SECRET_KEY = secret
    const cwd = process.cwd()
    let logs = ''
    const realWrite = process.stderr.write.bind(process.stderr)
    const realOut = process.stdout.write.bind(process.stdout)
    const capture = (chunk: unknown) => {
      logs += String(chunk)
      return true
    }
    process.stderr.write = capture as typeof process.stderr.write
    process.stdout.write = capture as typeof process.stdout.write
    try {
      process.chdir(root)
      await build({ root, logLevel: 'error' })
    } catch (error) {
      logs += `\n${String(error)}`
      throw Object.assign(new Error(logs), { logs })
    } finally {
      process.stderr.write = realWrite
      process.stdout.write = realOut
      process.chdir(cwd)
      if (prev === undefined) delete process.env.OPENCARRITO_SECRET_KEY
      else process.env.OPENCARRITO_SECRET_KEY = prev
      await new Promise<void>((resolve, reject) => server.close((err) => (err ? reject(err) : resolve())))
    }
    return { root, logs }
  }

  it('Producto con opciones: el catálogo y la sincronización las traen, sin selected', async () => {
    let sent = ''
    const { root } = await buildSite(
      {
        'index.astro': page(poleron(`data-item-options='${declared}' data-item-selected='{"Talla":"XL"}'`)),
        'otra.astro': page(poleron(`data-item-options='${declared}'`)),
      },
      (body) => {
        sent = body
      },
    )
    const expected = [
      {
        name: 'Talla',
        values: [
          { name: 'S', price_delta: 0 },
          { name: 'XL', price_delta: 2000 },
        ],
      },
    ]
    const catalog = JSON.parse(await readFile(join(root, '.opencarrito/catalog.json'), 'utf8'))
    expect(catalog.products).toEqual([
      { id: 'poleron-gris', name: 'Polerón gris', price: 24990, options: expected },
    ])
    expect(JSON.parse(sent).products).toEqual(catalog.products)
    expect(sent).not.toContain('selected')
  }, 120_000)

  it('Producto sin opciones: sin el campo options', async () => {
    const { root } = await buildSite({ 'index.astro': page(poleron('')) })
    const catalog = JSON.parse(await readFile(join(root, '.opencarrito/catalog.json'), 'utf8'))
    expect(catalog.products[0]).not.toHaveProperty('options')
  }, 120_000)

  it('Opciones contradictorias: la compilación falla y nombra producto, campo y archivos', async () => {
    const other = JSON.stringify([{ name: 'Talla', values: ['S', { name: 'XL', price_delta: 2500 }] }])
    const failure = await buildSite({
      'index.astro': page(poleron(`data-item-options='${declared}'`)),
      'producto.astro': page(poleron(`data-item-options='${other}'`)),
    }).catch((error: Error) => error)
    expect(failure).toBeInstanceOf(Error)
    const message = (failure as Error).message
    expect(message).toContain('poleron-gris.options')
    expect(message).toContain('index.html')
    expect(message).toContain('producto/index.html')
  }, 120_000)

  it('JSON ilegible: la compilación falla y nombra archivo, producto y atributo', async () => {
    const failure = await buildSite({
      'index.astro': page(poleron(`data-item-options='Talla: S, M'`)),
    }).catch((error: Error) => error)
    expect(failure).toBeInstanceOf(Error)
    const message = (failure as Error).message
    expect(message).toContain('index.html')
    expect(message).toContain('poleron-gris')
    expect(message).toContain('data-item-options')
  }, 120_000)
})

