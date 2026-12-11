import { expect, test } from '@playwright/test'
import { addProduct, continueFromCart, fillDetails, shadow, waitForWidget } from './helpers'

const API_URL = process.env.E2E_API_URL || 'http://127.0.0.1:8080'
const CHECKOUT_FILE = 'opencarrito-checkout.js'

function watchCheckoutRequests(page: import('@playwright/test').Page): string[] {
  const urls: string[] = []
  page.on('request', (request) => {
    if (request.url().includes(CHECKOUT_FILE)) urls.push(request.url())
  })
  return urls
}

test.describe('el checkout se carga bajo demanda', () => {
  test('Una visita que no compra no descarga el checkout', async ({ page }) => {
    const requests = watchCheckoutRequests(page)
    await page.goto('/')
    await waitForWidget(page)
    await page.waitForLoadState('networkidle')
    expect(requests).toHaveLength(0)
  })

  test('Abrir el carrito con un producto lo pide una sola vez, desde el servidor de la entrada', async ({ page }) => {
    const requests = watchCheckoutRequests(page)
    await page.goto('/')
    await page.waitForLoadState('networkidle')
    expect(requests).toHaveLength(0)

    await addProduct(page, 'Cuaderno de lino')
    const dialog = shadow(page).getByRole('dialog', { name: 'Carrito de compras' })
    await expect(dialog).toBeVisible()
    await expect.poll(() => requests.length).toBe(1)
    expect(requests[0]?.startsWith(`${API_URL}/static/widget/${CHECKOUT_FILE}`)).toBe(true)

    // Abrir y cerrar varias veces no vuelve a pedirlo.
    for (let index = 0; index < 3; index++) {
      await shadow(page).getByRole('button', { name: 'Cerrar' }).click()
      await expect(dialog).toBeHidden()
      await page.locator('button.opencarrito-checkout').click()
      await expect(dialog).toBeVisible()
    }
    await page.waitForLoadState('networkidle')
    expect(requests).toHaveLength(1)

    // Y con el checkout ya cargado el comprador llega a Datos.
    await continueFromCart(page)
    await fillDetails(page, { method: 'delivery' })
    await expect(shadow(page).locator('.oc-step-title', { hasText: 'Resumen' })).toBeVisible()
    expect(requests).toHaveLength(1)
  })

  test('Sin red para el checkout: avisa, el Carrito sigue y Reintentar funciona', async ({ page }) => {
    let blocked = true
    await page.route(`**/${CHECKOUT_FILE}*`, (route) => (blocked ? route.abort() : route.continue()))
    await page.goto('/')
    await addProduct(page, 'Cuaderno de lino')
    await expect(shadow(page).getByRole('dialog', { name: 'Carrito de compras' })).toBeVisible()

    await continueFromCart(page)
    await expect(
      shadow(page).getByText('No pudimos cargar el pago. Revisa tu conexión.'),
    ).toBeVisible()
    await shadow(page)
      .getByRole('button', { name: 'Aumentar cantidad de Cuaderno de lino' })
      .click()
    await expect(shadow(page).locator('.oc-qty')).toHaveText('2')

    blocked = false
    await shadow(page).getByRole('button', { name: 'Reintentar' }).click()
    await expect(shadow(page).locator('h2.oc-step-title', { hasText: 'Datos' })).toBeVisible()
  })
})
