import { createHmac } from 'node:crypto'
import { createServer, type IncomingMessage, type Server } from 'node:http'
import { expect, test } from '@playwright/test'
import { setupOrg } from './helpers/auth'

type Captured = {
  id: string
  timestamp: string
  signature: string
  body: string
}

function verifySignature(secretDisplay: string, id: string, ts: string, body: string, sig: string): boolean {
  const b64 = secretDisplay.replace(/^whsec_/, '')
  const secret = Buffer.from(b64, 'base64')
  const want =
    'v1,' +
    createHmac('sha256', secret)
      .update(`${id}.${ts}.${body}`)
      .digest('base64')
  return want === sig
}

async function startReceiver(statusFor: () => number): Promise<{
  server: Server
  url: string
  wait: () => Promise<Captured>
}> {
  const queue: Captured[] = []
  const waiters: Array<(c: Captured) => void> = []
  const server = createServer((req: IncomingMessage, res) => {
    const chunks: Buffer[] = []
    req.on('data', (c) => chunks.push(c))
    req.on('end', () => {
      const body = Buffer.concat(chunks).toString('utf8')
      const captured: Captured = {
        id: String(req.headers['webhook-id'] ?? ''),
        timestamp: String(req.headers['webhook-timestamp'] ?? ''),
        signature: String(req.headers['webhook-signature'] ?? ''),
        body,
      }
      const waiter = waiters.shift()
      if (waiter) {
        waiter(captured)
      } else {
        queue.push(captured)
      }
      res.statusCode = statusFor()
      res.end()
    })
  })
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', () => resolve()))
  const addr = server.address()
  if (!addr || typeof addr === 'string') {
    throw new Error('no address')
  }
  return {
    server,
    url: `http://127.0.0.1:${addr.port}/hook`,
    wait: () =>
      new Promise<Captured>((resolve, reject) => {
        const timed = setTimeout(() => reject(new Error('timeout waiting webhook')), 8000)
        const done = (c: Captured) => {
          clearTimeout(timed)
          resolve(c)
        }
        const next = queue.shift()
        if (next) {
          done(next)
          return
        }
        waiters.push(done)
      }),
  }
}

test.describe('Webhooks', () => {
  test('guarda destino, muestra secreto una vez y envía evento de prueba firmado', async ({
    page,
  }) => {
    let httpStatus = 200
    const receiver = await startReceiver(() => httpStatus)
    try {
      await setupOrg(page)
      await page.goto('/settings/webhooks')
      await expect(page.getByRole('heading', { name: 'Webhooks', exact: true })).toBeVisible()

      const testSection = page.locator('form').filter({ has: page.getByLabel('Dirección') }).first()
      await testSection.getByLabel('Dirección').fill(receiver.url)
      await testSection.getByRole('checkbox', { name: 'Habilitado' }).check()
      await testSection.getByRole('button', { name: 'Guardar' }).click()

      const secretCode = page.locator('code').filter({ hasText: /^whsec_/ })
      await expect(secretCode).toBeVisible()
      const secret = (await secretCode.textContent())?.trim() ?? ''
      expect(secret.startsWith('whsec_')).toBeTruthy()
      await expect(page.getByText(/No lo volveremos a mostrar/)).toBeVisible()

      await page.reload()
      await expect(page.locator('code').filter({ hasText: /^whsec_/ })).toHaveCount(0)

      const pending = receiver.wait()
      await page.getByRole('button', { name: 'Enviar evento de prueba' }).first().click()
      await expect(page.getByText(/respondió 200/)).toBeVisible()
      const got = await pending
      expect(got.id).toBeTruthy()
      expect(got.timestamp).toBeTruthy()
      expect(got.signature.startsWith('v1,')).toBeTruthy()
      expect(verifySignature(secret, got.id, got.timestamp, got.body, got.signature)).toBeTruthy()

      httpStatus = 500
      const pending500 = receiver.wait()
      await page.getByRole('button', { name: 'Enviar evento de prueba' }).first().click()
      await expect(page.getByText(/respondió 500/)).toBeVisible()
      await pending500
    } finally {
      await new Promise<void>((resolve, reject) =>
        receiver.server.close((err) => (err ? reject(err) : resolve())),
      )
    }
  })
})
