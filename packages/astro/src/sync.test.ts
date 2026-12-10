import { createServer, type IncomingMessage, type ServerResponse } from 'node:http'
import { describe, expect, it } from 'vitest'
import { syncCatalog } from './sync'
import type { CatalogProduct } from './merge'

const products: CatalogProduct[] = [{ id: 'a', name: 'A', price: 1000 }]

function collectLogger() {
  const lines = { info: [] as string[], warn: [] as string[], error: [] as string[] }
  return {
    lines,
    logger: {
      info: (m: string) => lines.info.push(m),
      warn: (m: string) => lines.warn.push(m),
      error: (m: string) => lines.error.push(m),
    },
  }
}

async function withServer(
  handler: (req: IncomingMessage, res: ServerResponse) => void,
  run: (baseUrl: string) => Promise<void>,
) {
  const server = createServer(handler)
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  const addr = server.address()
  if (!addr || typeof addr === 'string') throw new Error('sin puerto')
  try {
    await run(`http://127.0.0.1:${addr.port}`)
  } finally {
    await new Promise<void>((resolve, reject) =>
      server.close((err) => (err ? reject(err) : resolve())),
    )
  }
}

describe('syncCatalog', () => {
  it('Sincronización correcta: muestra creados, actualizados y archivados', async () => {
    await withServer(
      (_req, res) => {
        res.writeHead(200, { 'Content-Type': 'application/json' })
        res.end(
          JSON.stringify({
            data: { created: 2, updated: 1, unchanged: 0, archived: 3, total: 3 },
          }),
        )
      },
      async (apiUrl) => {
        const { logger, lines } = collectLogger()
        await syncCatalog(products, {
          apiUrl,
          sync: 'auto',
          secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
          env: { OPENCARRITO_SECRET_KEY: 'sk_test_secret' },
          logger,
        })
        expect(lines.info.join('\n')).toMatch(/2 creados/)
        expect(lines.info.join('\n')).toMatch(/1 actualizados/)
        expect(lines.info.join('\n')).toMatch(/3 archivados/)
      },
    )
  })

  it('Sin clave secreta en modo automático: advierte y no falla', async () => {
    const { logger, lines } = collectLogger()
    await syncCatalog(products, {
      apiUrl: 'http://127.0.0.1:9',
      sync: 'auto',
      secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
      env: {},
      logger,
    })
    expect(lines.warn.join('\n')).toMatch(/no se sincronizó/)
  })

  it('Sin clave secreta en modo obligatorio: falla', async () => {
    const { logger } = collectLogger()
    await expect(
      syncCatalog(products, {
        apiUrl: 'http://127.0.0.1:9',
        sync: 'required',
        secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
        env: {},
        logger,
      }),
    ).rejects.toThrow(/required/)
  })

  it('El servidor rechaza el catálogo: falla con código y sin mostrar la clave', async () => {
    await withServer(
      (_req, res) => {
        res.writeHead(401, { 'Content-Type': 'application/json' })
        res.end(JSON.stringify({ error: { code: 'unauthorized', message: 'no' } }))
      },
      async (apiUrl) => {
        const secret = 'sk_super_secreta_nunca_en_mensaje'
        const { logger } = collectLogger()
        await expect(
          syncCatalog(products, {
            apiUrl,
            sync: 'auto',
            secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
            env: { OPENCARRITO_SECRET_KEY: secret },
            logger,
          }),
        ).rejects.toThrow(/unauthorized/)

        try {
          await syncCatalog(products, {
            apiUrl,
            sync: 'auto',
            secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
            env: { OPENCARRITO_SECRET_KEY: secret },
            logger,
          })
        } catch (err) {
          expect(String(err)).not.toContain(secret)
        }
      },
    )
  })

  it('Sitio sin productos: no envía nada (lo decide el caller; sync off no llama)', async () => {
    let hits = 0
    await withServer(
      (_req, res) => {
        hits += 1
        res.writeHead(200, { 'Content-Type': 'application/json' })
        res.end(JSON.stringify({ data: { created: 0, updated: 0, unchanged: 0, archived: 0, total: 0 } }))
      },
      async (apiUrl) => {
        const { logger } = collectLogger()
        await syncCatalog(products, {
          apiUrl,
          sync: 'off',
          secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
          env: { OPENCARRITO_SECRET_KEY: 'sk_test' },
          logger,
        })
        expect(hits).toBe(0)
      },
    )
  })

  it('ningún mensaje contiene la clave secreta', async () => {
    await withServer(
      (_req, res) => {
        res.writeHead(422, { 'Content-Type': 'application/json' })
        res.end(JSON.stringify({ error: { code: 'validation_error' } }))
      },
      async (apiUrl) => {
        const secret = 'sk_clave_secreta_visible_prohibida'
        const { logger, lines } = collectLogger()
        await expect(
          syncCatalog(products, {
            apiUrl,
            sync: 'required',
            secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
            env: { OPENCARRITO_SECRET_KEY: secret },
            logger,
          }),
        ).rejects.toThrow()
        const all = [...lines.info, ...lines.warn, ...lines.error].join('\n')
        expect(all).not.toContain(secret)
      },
    )
  })

  it('422 con fields: el mensaje incluye cada campo y no la clave', async () => {
    await withServer(
      (_req, res) => {
        res.writeHead(422, { 'Content-Type': 'application/json' })
        res.end(
          JSON.stringify({
            error: {
              code: 'validation_failed',
              message: 'Los datos enviados no son válidos.',
              fields: {
                'products[0].price': 'El precio debe ser un entero en pesos, entre 1 y 999999999999.',
                'products[1].id': 'Ese identificador está repetido en la lista.',
              },
            },
          }),
        )
      },
      async (apiUrl) => {
        const secret = 'sk_clave_secreta_de_fields_test'
        const { logger } = collectLogger()
        let message = ''
        try {
          await syncCatalog(products, {
            apiUrl,
            sync: 'required',
            secretKeyEnv: 'OPENCARRITO_SECRET_KEY',
            env: { OPENCARRITO_SECRET_KEY: secret },
            logger,
          })
        } catch (err) {
          message = String(err)
        }
        expect(message).toMatch(/error\.code=validation_failed/)
        expect(message).toContain(
          '  products[0].price: El precio debe ser un entero en pesos, entre 1 y 999999999999.',
        )
        expect(message).toContain(
          '  products[1].id: Ese identificador está repetido en la lista.',
        )
        expect(message).not.toContain(secret)
      },
    )
  })
})

